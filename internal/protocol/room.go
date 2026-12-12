package protocol

type PlayerRef struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	IsGuest     bool   `json:"isGuest"`
}

type RoomPhase string

const (
	RoomPhaseWaiting    RoomPhase = "waiting"
	RoomPhasePlaying    RoomPhase = "playing"
	RoomPhaseGracePause RoomPhase = "grace_pause"
	RoomPhaseFinished   RoomPhase = "finished"
	RoomPhaseExpired    RoomPhase = "expired"
)

type ClockSnapshot struct {
	BlackMs     int64 `json:"blackMs"`
	WhiteMs     int64 `json:"whiteMs"`
	ActiveColor Color `json:"activeColor,omitempty"`
}

type SeatSnapshot struct {
	Color        Color     `json:"color"`
	Player       PlayerRef `json:"player"`
	Connected    bool      `json:"connected"`
	RematchReady bool      `json:"rematchReady"`
}

type RoomState struct {
	Code             string         `json:"code"`
	Phase            RoomPhase      `json:"phase"`
	YourColor        Color          `json:"yourColor"`
	Seats            []SeatSnapshot `json:"seats"`
	Game             GameSnapshot   `json:"game"`
	Clocks           *ClockSnapshot `json:"clocks,omitempty"`
	GraceRemainingMs int64          `json:"graceRemainingMs,omitempty"`
	GracePlayer      Color          `json:"gracePlayer,omitempty"`
	MatchNumber      int            `json:"matchNumber"`
}

type CreateRoomRequest struct {
	Config      GameConfig `json:"config"`
	DisplayName string     `json:"displayName,omitempty"`
}

type CreateRoomResponse struct {
	Code      string `json:"code"`
	SeatToken string `json:"seatToken"`
	Color     Color  `json:"color"`
	SharePath string `json:"sharePath"`
}

type JoinRoomRequest struct {
	DisplayName string `json:"displayName,omitempty"`
}

type JoinRoomResponse struct {
	Code      string `json:"code"`
	SeatToken string `json:"seatToken"`
	Color     Color  `json:"color"`
}

type WSClientMessage struct {
	Type  string `json:"type"`
	Point *int   `json:"point,omitempty"`
}

type WSServerMessage struct {
	Type  string     `json:"type"`
	State *RoomState `json:"state,omitempty"`
	Error string     `json:"error,omitempty"`
}
