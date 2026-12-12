package protocol

type IllegalReason string

const (
	IllegalKo      IllegalReason = "ko"
	IllegalSuicide IllegalReason = "suicide"
)

type MatchStatus string

const (
	StatusPlaying  MatchStatus = "playing"
	StatusFinished MatchStatus = "finished"
)

type EndReason string

const (
	EndReasonNone          EndReason = ""
	EndReasonCaptureTarget EndReason = "capture_target"
	EndReasonDoublePass    EndReason = "double_pass"
	EndReasonDraw          EndReason = "draw"
	EndReasonResign        EndReason = "resign"
	EndReasonTimeout       EndReason = "timeout"
	EndReasonAbandon       EndReason = "abandon"
)

type CaptureScore struct {
	Black int `json:"black"`
	White int `json:"white"`
}

type LastMove struct {
	Player   Color `json:"player"`
	Point    int   `json:"point"`
	Captured []int `json:"captured"`
}

type GameSnapshot struct {
	Config            GameConfig            `json:"config"`
	BoardSize         int                   `json:"boardSize"`
	Cells             []int                 `json:"cells"`
	IllegalEmpty      map[int]IllegalReason `json:"illegalEmpty"`
	Turn              Color                 `json:"turn"`
	Captures          CaptureScore          `json:"captures"`
	CaptureTarget     int                   `json:"captureTarget"`
	ConsecutivePasses int                   `json:"consecutivePasses"`
	MoveCount         int                   `json:"moveCount"`
	LastMove          *LastMove             `json:"lastMove,omitempty"`
	Status            MatchStatus           `json:"status"`
	Winner            Color                 `json:"winner,omitempty"`
	EndReason         EndReason             `json:"endReason,omitempty"`
}
