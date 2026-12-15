package protocol

import "fmt"

const ProtocolVersion = 1

type Color string

const (
	ColorBlack Color = "black"
	ColorWhite Color = "white"
)

type HostColorPreference string

const (
	HostColorBlack  HostColorPreference = "black"
	HostColorWhite  HostColorPreference = "white"
	HostColorRandom HostColorPreference = "random"
)

type Opening string

const (
	OpeningEmpty    Opening = "empty"
	OpeningCrossCut Opening = "crosscut"
)

type Difficulty string

const (
	DifficultyNovice Difficulty = "novice"
	DifficultyClub   Difficulty = "club"
	DifficultyStrong Difficulty = "strong"
	DifficultyMaster Difficulty = "master"
)

type TimeControlKind string

const (
	TimeControlUnlimited TimeControlKind = "unlimited"
	TimeControlFischer   TimeControlKind = "fischer"
)

type TimeControl struct {
	Kind        TimeControlKind `json:"kind"`
	BaseMs      int64           `json:"baseMs,omitempty"`
	IncrementMs int64           `json:"incrementMs,omitempty"`
}

type GameConfig struct {
	BoardSize     int                 `json:"boardSize"`
	CaptureTarget int                 `json:"captureTarget"`
	Opening       Opening             `json:"opening"`
	TimeControl   TimeControl         `json:"timeControl"`
	HostColor     HostColorPreference `json:"hostColor"`
}

type FormatPreset struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Config      GameConfig `json:"config"`
}

var ValidBoardSizes = []int{5, 7, 9, 13}

func MaxCaptureTarget(boardSize int) int {
	switch boardSize {
	case 5:
		return 10
	case 7:
		return 20
	case 9:
		return 35
	case 13:
		return 60
	default:
		return 0
	}
}

const (
	MinFischerBaseMs      int64 = 15_000
	MaxFischerBaseMs      int64 = 3_600_000
	MaxFischerIncrementMs int64 = 60_000
)

func ValidateGameConfig(cfg GameConfig) error {
	maxTarget := MaxCaptureTarget(cfg.BoardSize)
	if maxTarget == 0 {
		return fmt.Errorf("invalid boardSize %d: must be one of 5, 7, 9, 13", cfg.BoardSize)
	}
	if cfg.CaptureTarget < 1 || cfg.CaptureTarget > maxTarget {
		return fmt.Errorf("invalid captureTarget %d for %dx%d board: must be in [1, %d]", cfg.CaptureTarget, cfg.BoardSize, cfg.BoardSize, maxTarget)
	}
	switch cfg.Opening {
	case OpeningEmpty, OpeningCrossCut:
	default:
		return fmt.Errorf("invalid opening %q", cfg.Opening)
	}
	switch cfg.HostColor {
	case HostColorBlack, HostColorWhite, HostColorRandom:
	default:
		return fmt.Errorf("invalid hostColor %q", cfg.HostColor)
	}
	switch cfg.TimeControl.Kind {
	case TimeControlUnlimited:
		if cfg.TimeControl.BaseMs != 0 || cfg.TimeControl.IncrementMs != 0 {
			return fmt.Errorf("unlimited timeControl must not specify baseMs or incrementMs")
		}
	case TimeControlFischer:
		if cfg.TimeControl.BaseMs < MinFischerBaseMs || cfg.TimeControl.BaseMs > MaxFischerBaseMs {
			return fmt.Errorf("fischer baseMs %d out of range [%d, %d]", cfg.TimeControl.BaseMs, MinFischerBaseMs, MaxFischerBaseMs)
		}
		if cfg.TimeControl.IncrementMs < 0 || cfg.TimeControl.IncrementMs > MaxFischerIncrementMs {
			return fmt.Errorf("fischer incrementMs %d out of range [0, %d]", cfg.TimeControl.IncrementMs, MaxFischerIncrementMs)
		}
	default:
		return fmt.Errorf("invalid timeControl.kind %q", cfg.TimeControl.Kind)
	}
	return nil
}

func DefaultPresets() []FormatPreset {
	return []FormatPreset{
		{
			ID:          "starter-7",
			Name:        "Starter 7x7",
			Description: "7x7 · First capture wins · Approachable introduction to Capture Go",
			Config: GameConfig{
				BoardSize:     7,
				CaptureTarget: 1,
				Opening:       OpeningEmpty,
				TimeControl:   TimeControl{Kind: TimeControlUnlimited},
				HostColor:     HostColorBlack,
			},
		},
		{
			ID:          "classic-atari",
			Name:        "Classic Atari Go",
			Description: "9x9 · First capture wins · Traditional Capture Go",
			Config: GameConfig{
				BoardSize:     9,
				CaptureTarget: 1,
				Opening:       OpeningEmpty,
				TimeControl:   TimeControl{Kind: TimeControlUnlimited},
				HostColor:     HostColorBlack,
			},
		},
		{
			ID:          "crosscut-duel",
			Name:        "Cross-Cut Duel",
			Description: "9x9 · First capture · Center cross-cut opening",
			Config: GameConfig{
				BoardSize:     9,
				CaptureTarget: 1,
				Opening:       OpeningCrossCut,
				TimeControl:   TimeControl{Kind: TimeControlUnlimited},
				HostColor:     HostColorBlack,
			},
		},
		{
			ID:          "quick-7",
			Name:        "Quick 7x7",
			Description: "7x7 · First to 5 captures · Fast multi-capture skirmishes",
			Config: GameConfig{
				BoardSize:     7,
				CaptureTarget: 5,
				Opening:       OpeningEmpty,
				TimeControl:   TimeControl{Kind: TimeControlUnlimited},
				HostColor:     HostColorBlack,
			},
		},
		{
			ID:          "standard-9",
			Name:        "Standard 9x9",
			Description: "9x9 · First to 10 captures · Extended capture race",
			Config: GameConfig{
				BoardSize:     9,
				CaptureTarget: 10,
				Opening:       OpeningEmpty,
				TimeControl:   TimeControl{Kind: TimeControlUnlimited},
				HostColor:     HostColorBlack,
			},
		},
		{
			ID:          "deep-13",
			Name:        "Deep 13x13",
			Description: "13x13 · First to 10 captures · Full-board ladders and battles",
			Config: GameConfig{
				BoardSize:     13,
				CaptureTarget: 10,
				Opening:       OpeningEmpty,
				TimeControl:   TimeControl{Kind: TimeControlUnlimited},
				HostColor:     HostColorBlack,
			},
		},
	}
}
