package engine

import "github.com/jackdimarco/shicho/internal/protocol"

type MoveRecord struct {
	MoveNumber int
	Player     Stone
	Point      Point
	Captured   []Point
}

type Game struct {
	config    protocol.GameConfig
	board     Board
	history   []MoveRecord
	finished  bool
	winner    Stone
	endReason EndReason
}

func NewGame(cfg protocol.GameConfig) (*Game, error) {
	if err := protocol.ValidateGameConfig(cfg); err != nil {
		return nil, err
	}
	board, err := NewBoard(cfg.BoardSize, cfg.CaptureTarget, cfg.Opening)
	if err != nil {
		return nil, err
	}
	return &Game{
		config: cfg,
		board:  board,
	}, nil
}

func (g *Game) Config() protocol.GameConfig { return g.config }
func (g *Game) Board() Board                { return g.board }
func (g *Game) Turn() Stone                 { return g.board.Turn() }
func (g *Game) Finished() bool              { return g.finished }
func (g *Game) Winner() Stone               { return g.winner }
func (g *Game) EndReason() EndReason        { return g.endReason }
func (g *Game) History() []MoveRecord       { return g.history }

func (g *Game) Status() MatchStatus {
	if g.finished {
		return StatusFinished
	}
	return StatusPlaying
}

func (g *Game) IsLegal(p Point) error {
	if g.finished {
		return ErrGameOver
	}
	return g.board.IsLegal(p)
}

func (g *Game) Play(p Point) (MoveResult, error) {
	if g.finished {
		return MoveResult{}, ErrGameOver
	}

	mover := g.board.Turn()
	var captured []Point
	res, captured, err := g.board.PlayCaptureList(p, captured)
	if err != nil {
		return MoveResult{}, err
	}

	g.history = append(g.history, MoveRecord{
		MoveNumber: len(g.history) + 1,
		Player:     mover,
		Point:      p,
		Captured:   captured,
	})

	if res.Status == StatusFinished {
		g.finished = true
		g.winner = res.Winner
		g.endReason = res.EndReason
	}

	return res, nil
}

func (g *Game) Pass() (MoveResult, error) {
	return g.Play(PassPoint)
}

func (g *Game) Resign(loser Stone) (MoveResult, error) {
	if g.finished {
		return MoveResult{}, ErrGameOver
	}
	if loser != Black && loser != White {
		return MoveResult{}, ErrInvalidPlayer
	}
	g.finished = true
	g.winner = loser.Opponent()
	g.endReason = EndReasonResign
	return MoveResult{
		Status:    StatusFinished,
		Winner:    g.winner,
		EndReason: g.endReason,
	}, nil
}

func (g *Game) Timeout(loser Stone) (MoveResult, error) {
	if g.finished {
		return MoveResult{}, ErrGameOver
	}
	if loser != Black && loser != White {
		return MoveResult{}, ErrInvalidPlayer
	}
	g.finished = true
	g.winner = loser.Opponent()
	g.endReason = EndReasonTimeout
	return MoveResult{
		Status:    StatusFinished,
		Winner:    g.winner,
		EndReason: g.endReason,
	}, nil
}
