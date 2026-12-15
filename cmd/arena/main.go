package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/jackdimarco/shicho/internal/ai"
	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

type seedableBot interface {
	ai.Bot
	SetSeed(seed uint64)
}

type botSpec struct {
	name string
	make func(seed uint64, ignoreDuration bool) (seedableBot, error)
}

type matchStats struct {
	aWins      int
	bWins      int
	draws      int
	aMoves     int
	bMoves     int
	aPlayouts  int64
	bPlayouts  int64
	aElapsedNs int64
	bElapsedNs int64
	aMaxMs     float64
	bMaxMs     float64
	totalPlies int
}

type pairSpec struct {
	a string
	b string
}

func main() {
	size := flag.Int("size", 9, "board size (5, 7, 9, 13)")
	target := flag.Int("target", 5, "capture target")
	openingStr := flag.String("opening", "empty", "opening (empty, crosscut)")
	games := flag.Int("games", 20, "games per matchup (color-swapped)")
	workers := flag.Int("workers", runtime.NumCPU(), "parallel worker goroutines")
	matchup := flag.String("matchup", "ladder", "ladder, all, or a:b (e.g. master:strong)")
	seed := flag.Uint64("seed", 42, "base RNG seed")
	ignoreDuration := flag.Bool("playouts-only", false, "disable wall-clock cap to measure pure playout budgets")
	runPuzzles := flag.Bool("puzzles", false, "run the Capture Go tactical puzzle benchmark across all bots")
	flag.Parse()

	specs := map[string]botSpec{
		"random": {
			name: "random",
			make: func(s uint64, _ bool) (seedableBot, error) {
				return ai.NewRandomBot(s), nil
			},
		},
		"greedy": {
			name: "greedy",
			make: func(s uint64, _ bool) (seedableBot, error) {
				return ai.NewGreedyBot(s), nil
			},
		},
		"novice": makeDifficultySpec(protocol.DifficultyNovice),
		"club":   makeDifficultySpec(protocol.DifficultyClub),
		"strong": makeDifficultySpec(protocol.DifficultyStrong),
		"master": makeDifficultySpec(protocol.DifficultyMaster),
	}

	if *runPuzzles {
		runPuzzleBenchmark(specs, *seed, *ignoreDuration)
		return
	}

	opening := protocol.Opening(*openingStr)
	if _, err := engine.NewBoard(*size, *target, opening); err != nil {
		fmt.Fprintf(os.Stderr, "invalid board config: %v\n", err)
		os.Exit(1)
	}
	if *games < 2 {
		fmt.Fprintf(os.Stderr, "games must be >= 2\n")
		os.Exit(1)
	}
	if *workers < 1 {
		*workers = 1
	}

	pairs, err := parseMatchups(*matchup, specs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid matchup: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Shicho Arena | %dx%d first-to-%d (%s) | %d games/pair | %d workers | playouts-only=%v\n",
		*size, *size, *target, opening, *games, *workers, *ignoreDuration)
	fmt.Println(strings.Repeat("-", 104))
	fmt.Printf("%-18s %11s %8s %10s %10s %10s %10s %9s\n",
		"Matchup (A vs B)", "W-L-D", "A Win%", "A avg ms", "A max ms", "A play/mv", "B avg ms", "Avg Plies")
	fmt.Println(strings.Repeat("-", 104))

	totalStart := time.Now()
	outcomes := make([]pairOutcome, 0, len(pairs))
	seenPlayers := make(map[string]bool)
	var players []string

	for idx, pair := range pairs {
		if !seenPlayers[pair.a] {
			seenPlayers[pair.a] = true
			players = append(players, pair.a)
		}
		if !seenPlayers[pair.b] {
			seenPlayers[pair.b] = true
			players = append(players, pair.b)
		}

		stats := runMatchup(
			specs[pair.a],
			specs[pair.b],
			*size,
			*target,
			opening,
			*games,
			*workers,
			*seed+uint64(idx)*10_000,
			*ignoreDuration,
		)

		outcomes = append(outcomes, pairOutcome{
			a:     pair.a,
			b:     pair.b,
			aWins: stats.aWins,
			bWins: stats.bWins,
			draws: stats.draws,
		})

		winPct := 100.0 * (float64(stats.aWins) + 0.5*float64(stats.draws)) / float64(*games)
		aAvgMs := avgMs(stats.aElapsedNs, stats.aMoves)
		bAvgMs := avgMs(stats.bElapsedNs, stats.bMoves)
		aPlayouts := avgFloat(stats.aPlayouts, stats.aMoves)
		avgPlies := float64(stats.totalPlies) / float64(*games)

		fmt.Printf("%-18s %3d-%3d-%3d %7.1f%% %9.1fms %9.1fms %10.0f %9.1fms %9.1f\n",
			pair.a+" vs "+pair.b,
			stats.aWins, stats.bWins, stats.draws,
			winPct, aAvgMs, stats.aMaxMs, aPlayouts, bAvgMs, avgPlies,
		)
	}

	fmt.Println(strings.Repeat("-", 104))
	if len(players) >= 3 {
		anchor := "random"
		anchorElo := 0.0
		if !seenPlayers[anchor] {
			anchor = "novice"
		}
		ratings := fitBradleyTerryElo(players, outcomes, anchor, anchorElo)
		fmt.Printf("\nRelative Bradley-Terry Elo (anchored at %s = %.0f)\n", anchor, anchorElo)
		fmt.Println(strings.Repeat("-", 54))
		fmt.Printf("%-12s %10s %14s\n", "Bot", "Rel Elo", "Total W-L-D")
		fmt.Println(strings.Repeat("-", 54))
		for _, r := range ratings {
			fmt.Printf("%-12s %+10.0f %4d-%4d-%3d\n", r.name, r.elo, r.wins, r.losses, r.draws)
		}
		fmt.Println(strings.Repeat("-", 54))
	}
	fmt.Printf("Completed in %v\n", time.Since(totalStart).Round(time.Millisecond))
}

func runPuzzleBenchmark(specs map[string]botSpec, seed uint64, ignoreDuration bool) {
	puzzles := ai.TacticalPuzzles()
	order := []string{"random", "novice", "greedy", "club", "strong", "master"}
	fmt.Printf("Shicho Tactical Puzzle Suite (%d positions)\n", len(puzzles))
	fmt.Println(strings.Repeat("-", 72))
	for _, name := range order {
		bot, err := specs[name].make(seed, ignoreDuration)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			os.Exit(1)
		}
		results, err := ai.EvaluatePuzzles(context.Background(), bot, puzzles)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			os.Exit(1)
		}
		passed := 0
		var missed []string
		for _, r := range results {
			if r.Passed {
				passed++
			} else {
				missed = append(missed, fmt.Sprintf("%s(%s)", r.Name, r.Played))
			}
		}
		missStr := "none"
		if len(missed) > 0 {
			missStr = strings.Join(missed, ", ")
		}
		fmt.Printf("%-8s %2d/%-2d  missed: %s\n", name, passed, len(puzzles), missStr)
	}
	fmt.Println(strings.Repeat("-", 72))
}

func makeDifficultySpec(d protocol.Difficulty) botSpec {
	return botSpec{
		name: string(d),
		make: func(seed uint64, ignoreDuration bool) (seedableBot, error) {
			opts, err := ai.OptionsForDifficulty(d)
			if err != nil {
				return nil, err
			}
			opts.Seed = seed
			if ignoreDuration {
				opts.MaxDuration = 0
			}
			return ai.NewMCTSBot(opts), nil
		},
	}
}

func parseMatchups(raw string, specs map[string]botSpec) ([]pairSpec, error) {
	switch raw {
	case "ladder":
		return []pairSpec{
			{a: "master", b: "strong"},
			{a: "strong", b: "club"},
			{a: "strong", b: "greedy"},
			{a: "club", b: "greedy"},
			{a: "club", b: "novice"},
			{a: "novice", b: "random"},
		}, nil
	case "all":
		order := []string{"master", "strong", "club", "greedy", "novice", "random"}
		var out []pairSpec
		for i := range order {
			for j := i + 1; j < len(order); j++ {
				out = append(out, pairSpec{a: order[i], b: order[j]})
			}
		}
		return out, nil
	default:
		parts := strings.Split(raw, ":")
		if len(parts) != 2 {
			return nil, fmt.Errorf("expected ladder, all, or a:b, got %q", raw)
		}
		if _, ok := specs[parts[0]]; !ok {
			return nil, fmt.Errorf("unknown bot %q", parts[0])
		}
		if _, ok := specs[parts[1]]; !ok {
			return nil, fmt.Errorf("unknown bot %q", parts[1])
		}
		return []pairSpec{{a: parts[0], b: parts[1]}}, nil
	}
}

func runMatchup(
	aSpec, bSpec botSpec,
	size, target int,
	opening protocol.Opening,
	games, workers int,
	baseSeed uint64,
	ignoreDuration bool,
) matchStats {
	jobs := make(chan int, games)
	for g := range games {
		jobs <- g
	}
	close(jobs)

	results := make(chan matchStats, workers)
	var wg sync.WaitGroup

	for w := range workers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			local := matchStats{}

			botA, err := aSpec.make(baseSeed+uint64(workerID)*1000+1, ignoreDuration)
			if err != nil {
				panic(err)
			}
			botB, err := bSpec.make(baseSeed+uint64(workerID)*1000+2, ignoreDuration)
			if err != nil {
				panic(err)
			}

			for g := range jobs {
				botA.SetSeed(baseSeed + uint64(g)*2 + 1)
				botB.SetSeed(baseSeed + uint64(g)*2 + 2)
				gStats := playSingleGame(botA, botB, size, target, opening, g%2 == 0)
				local.aWins += gStats.aWins
				local.bWins += gStats.bWins
				local.draws += gStats.draws
				local.aMoves += gStats.aMoves
				local.bMoves += gStats.bMoves
				local.aPlayouts += gStats.aPlayouts
				local.bPlayouts += gStats.bPlayouts
				local.aElapsedNs += gStats.aElapsedNs
				local.bElapsedNs += gStats.bElapsedNs
				if gStats.aMaxMs > local.aMaxMs {
					local.aMaxMs = gStats.aMaxMs
				}
				if gStats.bMaxMs > local.bMaxMs {
					local.bMaxMs = gStats.bMaxMs
				}
				local.totalPlies += gStats.totalPlies
			}

			results <- local
		}(w)
	}

	wg.Wait()
	close(results)

	total := matchStats{}
	for part := range results {
		total.aWins += part.aWins
		total.bWins += part.bWins
		total.draws += part.draws
		total.aMoves += part.aMoves
		total.bMoves += part.bMoves
		total.aPlayouts += part.aPlayouts
		total.bPlayouts += part.bPlayouts
		total.aElapsedNs += part.aElapsedNs
		total.bElapsedNs += part.bElapsedNs
		if part.aMaxMs > total.aMaxMs {
			total.aMaxMs = part.aMaxMs
		}
		if part.bMaxMs > total.bMaxMs {
			total.bMaxMs = part.bMaxMs
		}
		total.totalPlies += part.totalPlies
	}
	return total
}

func playSingleGame(botA, botB ai.Bot, size, target int, opening protocol.Opening, aIsBlack bool) matchStats {
	b, err := engine.NewBoard(size, target, opening)
	if err != nil {
		panic(err)
	}

	aColor := engine.White
	if aIsBlack {
		aColor = engine.Black
	}

	st := matchStats{}
	ctx := context.Background()
	maxPlies := size*size*4 + 40

	for !b.Finished() && st.totalPlies < maxPlies {
		turnA := b.Turn() == aColor
		var res ai.SearchResult
		if turnA {
			res, err = botA.ChooseMove(ctx, &b)
		} else {
			res, err = botB.ChooseMove(ctx, &b)
		}
		if err != nil {
			panic(err)
		}

		ms := float64(res.Elapsed.Nanoseconds()) / 1e6
		if turnA {
			st.aMoves++
			st.aPlayouts += int64(res.Playouts)
			st.aElapsedNs += res.Elapsed.Nanoseconds()
			if ms > st.aMaxMs {
				st.aMaxMs = ms
			}
		} else {
			st.bMoves++
			st.bPlayouts += int64(res.Playouts)
			st.bElapsedNs += res.Elapsed.Nanoseconds()
			if ms > st.bMaxMs {
				st.bMaxMs = ms
			}
		}

		if _, err := b.Play(res.Move); err != nil {
			panic(err)
		}
		st.totalPlies++
	}

	winner := b.Winner()
	if !b.Finished() {
		bc := b.Captures(engine.Black)
		wc := b.Captures(engine.White)
		if bc > wc {
			winner = engine.Black
		} else if wc > bc {
			winner = engine.White
		}
	}

	switch winner {
	case aColor:
		st.aWins = 1
	case aColor.Opponent():
		st.bWins = 1
	default:
		st.draws = 1
	}

	return st
}

func avgMs(ns int64, moves int) float64 {
	if moves == 0 {
		return 0
	}
	return (float64(ns) / 1e6) / float64(moves)
}

func avgFloat(total int64, moves int) float64 {
	if moves == 0 {
		return 0
	}
	return float64(total) / float64(moves)
}
