package ai

import (
	"context"
	"math"
	"time"

	"github.com/jackdimarco/shicho/internal/engine"
	"github.com/jackdimarco/shicho/internal/protocol"
)

const (
	maxTreeDepth    = 256
	maxPlayoutMoves = 384
)

type mctsNode struct {
	wins       float32
	amafWins   float32
	prior      float32
	visits     uint32
	amafVisits uint32
	parent     int32
	firstChild int32
	childCount uint16
	move       engine.Point
	player     engine.Stone
	expanded   bool
}

type playoutStep struct {
	move   engine.Point
	player engine.Stone
}

type MCTSBot struct {
	opts SearchOptions

	nodes []mctsNode
	rng   fastRNG

	ladder       ladderReader
	path         [maxTreeDepth]int32
	playoutMoves [maxPlayoutMoves]playoutStep
	amafStamp    [engine.MaxPoints]uint32
	amafColor    [engine.MaxPoints]engine.Stone
	stamp        uint32

	legalBuf [engine.MaxPoints]engine.Point
	candBuf  [engine.MaxPoints]engine.Point
	priorBuf [engine.MaxPoints]float32
	probBuf  [engine.MaxPoints]float64
}

func NewMCTSBot(opts SearchOptions) *MCTSBot {
	maxNodes := opts.MaxNodes
	if maxNodes <= 0 {
		maxNodes = defaultMaxNodes
	}
	if opts.ExpandThreshold == 0 {
		opts.ExpandThreshold = 2
	}
	if opts.ExplorationC <= 0 {
		opts.ExplorationC = 0.65
	}
	if opts.RaveEquiv <= 0 {
		opts.RaveEquiv = 350
	}
	opts.MaxNodes = maxNodes

	seed := opts.Seed
	if seed == 0 {
		seed = uint64(time.Now().UnixNano())
	}

	return &MCTSBot{
		opts:  opts,
		nodes: make([]mctsNode, 0, maxNodes),
		rng:   newFastRNG(seed),
	}
}

func NewBotForDifficulty(d protocol.Difficulty, seed uint64) (*MCTSBot, error) {
	opts, err := OptionsForDifficulty(d)
	if err != nil {
		return nil, err
	}
	opts.Seed = seed
	return NewMCTSBot(opts), nil
}

func (m *MCTSBot) Options() SearchOptions {
	return m.opts
}

func (m *MCTSBot) SetSeed(seed uint64) {
	m.opts.Seed = seed
	if seed == 0 {
		seed = uint64(time.Now().UnixNano())
	}
	m.rng.Seed(seed)
}

func (m *MCTSBot) ChooseMove(ctx context.Context, board *engine.Board) (SearchResult, error) {
	if board.Finished() {
		return SearchResult{}, engine.ErrGameOver
	}

	start := time.Now()

	legal := board.LegalMoves(m.legalBuf[:0])
	if len(legal) == 0 {
		return SearchResult{
			Move:        engine.PassPoint,
			WinRate:     0.5,
			Elapsed:     time.Since(start),
			TacticalHit: "no_legal_moves",
		}, nil
	}

	if m.opts.UseRootTactics {
		if winMove, ok := findImmediateWin(board, legal); ok {
			return SearchResult{
				Move:        winMove,
				WinRate:     1.0,
				Elapsed:     time.Since(start),
				TacticalHit: "immediate_win",
			}, nil
		}
	}

	rootCandidates := legal
	if m.opts.UseThreatDefense {
		if defenses, urgent := filterThreatDefenses(board, legal, m.candBuf[:0]); urgent {
			if len(defenses) == 1 {
				return SearchResult{
					Move:        defenses[0],
					WinRate:     0.5,
					Elapsed:     time.Since(start),
					TacticalHit: "forced_defense",
				}, nil
			}
			rootCandidates = defenses
		}
	}

	if len(rootCandidates) == 1 {
		return SearchResult{
			Move:        rootCandidates[0],
			WinRate:     0.5,
			Elapsed:     time.Since(start),
			TacticalHit: "only_move",
		}, nil
	}

	m.nodes = m.nodes[:0]
	m.nodes = append(m.nodes, mctsNode{
		parent:     -1,
		firstChild: -1,
		move:       engine.NoPoint,
		player:     board.Turn().Opponent(),
	})

	m.expandWithCandidates(0, board, rootCandidates, engine.NoPoint)

	maxPlayouts := m.opts.MaxPlayouts
	if maxPlayouts <= 0 {
		maxPlayouts = 1000
	}
	maxDuration := m.opts.MaxDuration
	playoutCap := min(maxPlayoutMoves, board.PointCount()*2+24)

	playouts := 0
	for playouts < maxPlayouts {
		if playouts&63 == 0 && playouts > 0 {
			if err := ctx.Err(); err != nil {
				break
			}
			if maxDuration > 0 && time.Since(start) >= maxDuration {
				break
			}
		}

		m.runPlayout(board, playoutCap)
		playouts++
	}

	bestIdx := m.selectFinalChild(0)
	if bestIdx < 0 {
		return SearchResult{
			Move:      rootCandidates[0],
			Playouts:  playouts,
			NodesUsed: len(m.nodes),
			Elapsed:   time.Since(start),
		}, nil
	}

	chosen := &m.nodes[bestIdx]
	winRate := 0.5
	if chosen.visits > 0 {
		winRate = float64(chosen.wins) / float64(chosen.visits)
	}

	return SearchResult{
		Move:      chosen.move,
		Playouts:  playouts,
		WinRate:   winRate,
		NodesUsed: len(m.nodes),
		Elapsed:   time.Since(start),
	}, nil
}

func (m *MCTSBot) runPlayout(rootBoard *engine.Board, playoutCap int) {
	sim := *rootBoard
	pathLen := 0
	moveLen := 0
	lastMove := engine.NoPoint

	nodeIdx := int32(0)
	m.path[pathLen] = nodeIdx
	pathLen++

	for !sim.Finished() && pathLen < maxTreeDepth {
		n := &m.nodes[nodeIdx]
		if !n.expanded {
			if n.visits >= m.opts.ExpandThreshold {
				m.expandNode(nodeIdx, &sim, lastMove)
				n = &m.nodes[nodeIdx]
			}
			if !n.expanded || n.childCount == 0 {
				break
			}
		} else if n.childCount == 0 {
			break
		}

		childIdx := m.selectChild(nodeIdx)
		child := &m.nodes[childIdx]
		mover := sim.Turn()

		if _, err := sim.Play(child.move); err != nil {
			break
		}

		lastMove = child.move
		if moveLen < maxPlayoutMoves {
			m.playoutMoves[moveLen] = playoutStep{move: child.move, player: mover}
			moveLen++
		}

		nodeIdx = childIdx
		m.path[pathLen] = nodeIdx
		pathLen++
	}

	treeMoves := moveLen

	for !sim.Finished() && moveLen < playoutCap {
		mover := sim.Turn()
		var mv engine.Point
		if m.opts.UseHeavyPlayouts {
			mv = selectHeavyPlayoutMove(&sim, lastMove, &m.rng)
		} else {
			mv = selectLightPlayoutMove(&sim, lastMove, &m.rng)
		}

		if _, err := sim.Play(mv); err != nil {
			if _, passErr := sim.Pass(); passErr != nil {
				break
			}
			mv = engine.PassPoint
		}

		lastMove = mv
		m.playoutMoves[moveLen] = playoutStep{move: mv, player: mover}
		moveLen++
	}

	winner := sim.Winner()
	if !sim.Finished() {
		bc := sim.Captures(engine.Black)
		wc := sim.Captures(engine.White)
		if bc > wc {
			winner = engine.Black
		} else if wc > bc {
			winner = engine.White
		} else {
			winner = engine.Empty
		}
	}

	m.backpropagate(pathLen, treeMoves, moveLen, winner)
}

func (m *MCTSBot) backpropagate(pathLen, treeMoves, moveLen int, winner engine.Stone) {
	if !m.opts.UseRAVE {
		for i := pathLen - 1; i >= 0; i-- {
			n := &m.nodes[m.path[i]]
			n.visits++
			n.wins += rewardFor(winner, n.player)
		}
		return
	}

	m.stamp++
	if m.stamp == 0 {
		clear(m.amafStamp[:])
		m.stamp = 1
	}
	stamp := m.stamp

	// Walking backwards from the end of the playout overwrites later plays with earlier ones,
	// so amafColor[pt] holds the first color to play pt in the suffix after each tree depth.
	for i := moveLen - 1; i >= treeMoves; i-- {
		step := m.playoutMoves[i]
		if step.move != engine.PassPoint && step.move != engine.NoPoint {
			m.amafStamp[step.move] = stamp
			m.amafColor[step.move] = step.player
		}
	}

	for depth := pathLen - 1; depth >= 0; depth-- {
		nodeIdx := m.path[depth]
		n := &m.nodes[nodeIdx]
		n.visits++
		n.wins += rewardFor(winner, n.player)

		if n.childCount > 0 {
			turnAtNode := n.player.Opponent()
			amafReward := rewardFor(winner, turnAtNode)
			first := int(n.firstChild)
			end := first + int(n.childCount)
			for ci := first; ci < end; ci++ {
				child := &m.nodes[ci]
				mv := child.move
				if mv != engine.PassPoint && mv != engine.NoPoint &&
					m.amafStamp[mv] == stamp && m.amafColor[mv] == turnAtNode {
					child.amafVisits++
					child.amafWins += amafReward
				}
			}
		}

		if depth > 0 {
			step := m.playoutMoves[depth-1]
			if step.move != engine.PassPoint && step.move != engine.NoPoint {
				m.amafStamp[step.move] = stamp
				m.amafColor[step.move] = step.player
			}
		}
	}
}

func (m *MCTSBot) expandNode(nodeIdx int32, board *engine.Board, lastMove engine.Point) {
	legal := board.LegalMoves(m.legalBuf[:0])
	if len(legal) == 0 {
		legal = append(legal, engine.PassPoint)
	} else if board.ConsecutivePasses() == 1 && board.Captures(board.Turn()) >= board.Captures(board.Turn().Opponent()) {
		legal = append(legal, engine.PassPoint)
	}
	m.expandWithCandidates(nodeIdx, board, legal, lastMove)
}

func (m *MCTSBot) expandWithCandidates(nodeIdx int32, board *engine.Board, candidates []engine.Point, lastMove engine.Point) {
	if len(candidates) == 0 {
		m.nodes[nodeIdx].expanded = true
		return
	}
	if len(m.nodes)+len(candidates) > cap(m.nodes) {
		m.nodes[nodeIdx].expanded = true
		return
	}

	var priors []float32
	if m.opts.UsePriors {
		useLadder := m.opts.UseLadder && (nodeIdx == 0 || m.nodes[nodeIdx].parent == 0)
		priors = computeMovePriors(board, candidates, lastMove, &m.ladder, useLadder, m.priorBuf[:0])
	}

	firstChild := int32(len(m.nodes))
	mover := board.Turn()

	for i, mv := range candidates {
		prior := float32(0.5)
		if len(priors) == len(candidates) {
			prior = priors[i]
		}
		m.nodes = append(m.nodes, mctsNode{
			prior:      prior,
			parent:     nodeIdx,
			firstChild: -1,
			move:       mv,
			player:     mover,
		})
	}

	n := &m.nodes[nodeIdx]
	n.firstChild = firstChild
	n.childCount = uint16(len(candidates))
	n.expanded = true
}

func (m *MCTSBot) selectChild(parentIdx int32) int32 {
	parent := &m.nodes[parentIdx]
	first := int(parent.firstChild)
	end := first + int(parent.childCount)

	parentVisits := float64(parent.visits)
	if parentVisits < 1 {
		parentVisits = 1
	}
	logParent := math.Log(parentVisits + 1.0)
	c := m.opts.ExplorationC
	useRAVE := m.opts.UseRAVE
	raveEquiv := m.opts.RaveEquiv
	priorWeight := m.opts.PriorWeight

	bestIdx := int32(first)
	bestScore := -1e9

	for i := first; i < end; i++ {
		child := &m.nodes[i]
		mcN := float64(child.visits)

		var mcQ float64
		if priorWeight > 0 {
			mcQ = (float64(child.wins) + priorWeight*float64(child.prior)) / (mcN + priorWeight)
		} else if mcN > 0 {
			mcQ = float64(child.wins) / mcN
		} else {
			mcQ = 0.5
		}

		q := mcQ
		if useRAVE && child.amafVisits > 0 {
			amafN := float64(child.amafVisits)
			amafQ := float64(child.amafWins) / amafN
			effN := mcN + priorWeight
			beta := amafN / (effN + amafN + (effN*amafN)/raveEquiv)
			q = (1.0-beta)*mcQ + beta*amafQ
		}

		explore := c * math.Sqrt(logParent/(mcN+1.0))
		// Tiny jitter breaks exact ties on unvisited children without affecting visited ranking.
		score := q + explore + m.rng.Float64()*1e-6

		if score > bestScore {
			bestScore = score
			bestIdx = int32(i)
		}
	}

	return bestIdx
}

func (m *MCTSBot) selectFinalChild(rootIdx int32) int32 {
	root := &m.nodes[rootIdx]
	if root.childCount == 0 {
		return -1
	}

	first := int(root.firstChild)
	end := first + int(root.childCount)

	bestIdx := int32(first)
	bestVisits := m.nodes[first].visits
	bestWinRate := childWinRate(&m.nodes[first])

	for i := first + 1; i < end; i++ {
		ch := &m.nodes[i]
		wr := childWinRate(ch)
		if ch.visits > bestVisits || (ch.visits == bestVisits && wr > bestWinRate) {
			bestVisits = ch.visits
			bestWinRate = wr
			bestIdx = int32(i)
		}
	}

	if m.opts.Temperature <= 0 || bestVisits == 0 {
		return bestIdx
	}

	minVisits := bestVisits / 3
	if minVisits < 1 {
		minVisits = 1
	}

	invTemp := 1.0 / m.opts.Temperature
	totalWeight := 0.0
	count := 0
	for i := first; i < end; i++ {
		ch := &m.nodes[i]
		w := 0.0
		if ch.visits >= minVisits {
			w = math.Pow(float64(ch.visits), invTemp)
		}
		m.probBuf[count] = w
		totalWeight += w
		count++
	}

	if totalWeight <= 0 {
		return bestIdx
	}

	pick := m.rng.Float64() * totalWeight
	acc := 0.0
	for i := range count {
		acc += m.probBuf[i]
		if pick <= acc {
			return int32(first + i)
		}
	}
	return bestIdx
}

func childWinRate(n *mctsNode) float64 {
	if n.visits == 0 {
		return float64(n.prior)
	}
	return float64(n.wins) / float64(n.visits)
}

func rewardFor(winner, player engine.Stone) float32 {
	if winner == player {
		return 1.0
	}
	if winner == engine.Empty {
		return 0.5
	}
	return 0.0
}
