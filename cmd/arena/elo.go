package main

import (
	"math"
	"sort"
)

type pairOutcome struct {
	a     string
	b     string
	aWins int
	bWins int
	draws int
}

type eloRating struct {
	name   string
	elo    float64
	wins   int
	losses int
	draws  int
}

// Fits Bradley-Terry maximum-likelihood ratings using Hunter's MM iteration
// with a light symmetric prior (0.5 draw per played pair) so 100% scores stay finite.
func fitBradleyTerryElo(players []string, outcomes []pairOutcome, anchor string, anchorElo float64) []eloRating {
	n := len(players)
	idx := make(map[string]int, n)
	for i, name := range players {
		idx[name] = i
	}

	const priorHalf = 0.25
	wins := make([]float64, n)
	games := make([][]float64, n)
	for i := range n {
		games[i] = make([]float64, n)
	}

	rawW := make([]int, n)
	rawL := make([]int, n)
	rawD := make([]int, n)

	for _, o := range outcomes {
		i, okA := idx[o.a]
		j, okB := idx[o.b]
		if !okA || !okB || i == j {
			continue
		}
		total := float64(o.aWins + o.bWins + o.draws)
		if total == 0 {
			continue
		}
		aScore := float64(o.aWins) + 0.5*float64(o.draws) + priorHalf
		bScore := float64(o.bWins) + 0.5*float64(o.draws) + priorHalf
		g := total + 2*priorHalf

		wins[i] += aScore
		wins[j] += bScore
		games[i][j] += g
		games[j][i] += g

		rawW[i] += o.aWins
		rawL[i] += o.bWins
		rawD[i] += o.draws
		rawW[j] += o.bWins
		rawL[j] += o.aWins
		rawD[j] += o.draws
	}

	strength := make([]float64, n)
	for i := range n {
		strength[i] = 1.0
	}

	next := make([]float64, n)
	for range 400 {
		maxDiff := 0.0
		for i := range n {
			denom := 0.0
			for j := range n {
				if games[i][j] > 0 {
					denom += games[i][j] / (strength[i] + strength[j])
				}
			}
			if denom > 0 {
				next[i] = wins[i] / denom
			} else {
				next[i] = strength[i]
			}
		}

		// Normalize geometric mean to 1 for numerical stability.
		logSum := 0.0
		for i := range n {
			logSum += math.Log(next[i])
		}
		scale := math.Exp(logSum / float64(n))
		for i := range n {
			val := next[i] / scale
			if d := math.Abs(val - strength[i]); d > maxDiff {
				maxDiff = d
			}
			strength[i] = val
		}
		if maxDiff < 1e-9 {
			break
		}
	}

	anchorStrength := 1.0
	if ai, ok := idx[anchor]; ok {
		anchorStrength = strength[ai]
	}

	out := make([]eloRating, n)
	for i, name := range players {
		elo := anchorElo + 400.0*math.Log10(strength[i]/anchorStrength)
		out[i] = eloRating{
			name:   name,
			elo:    elo,
			wins:   rawW[i],
			losses: rawL[i],
			draws:  rawD[i],
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].elo > out[j].elo
	})
	return out
}
