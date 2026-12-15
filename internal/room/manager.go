package room

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"

	"github.com/jackdimarco/shicho/internal/protocol"
)

// Room codes omit 0, O, 1, and I so shared links are easy to read aloud.
const roomCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
const roomCodeLen = 6

type Manager struct {
	opts      Options
	randBytes func([]byte) error

	mu    sync.RWMutex
	rooms map[string]*Room
}

func NewManager(opts Options) *Manager {
	opts = opts.withDefaults()
	rb := opts.RandBytes
	if rb == nil {
		rb = func(b []byte) error {
			_, err := rand.Read(b)
			return err
		}
	}
	return &Manager{
		opts:      opts,
		randBytes: rb,
		rooms:     make(map[string]*Room),
	}
}

func (m *Manager) CreateRoom(cfg protocol.GameConfig, displayName string) (JoinResult, error) {
	if err := protocol.ValidateGameConfig(cfg); err != nil {
		return JoinResult{}, err
	}

	hostColor, err := m.resolveHostColor(cfg.HostColor)
	if err != nil {
		return JoinResult{}, err
	}
	hostToken, err := m.generateToken()
	if err != nil {
		return JoinResult{}, err
	}
	hostID, err := m.generateToken()
	if err != nil {
		return JoinResult{}, err
	}
	hostPlayer := protocol.PlayerRef{
		ID:          "guest-" + hostID[:12],
		DisplayName: sanitizeDisplayName(displayName, "Player 1"),
		IsGuest:     true,
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.rooms) >= m.opts.MaxRooms {
		return JoinResult{}, ErrServerFull
	}

	code, err := m.allocateCodeLocked()
	if err != nil {
		return JoinResult{}, err
	}

	r, err := newRoom(
		code,
		cfg,
		hostColor,
		hostToken,
		hostPlayer,
		m.opts,
		m.generateToken,
		m.removeRoom,
	)
	if err != nil {
		return JoinResult{}, err
	}
	m.rooms[code] = r

	return JoinResult{
		Code:      code,
		SeatToken: hostToken,
		Color:     hostColor,
	}, nil
}

func (m *Manager) JoinRoom(code, displayName string) (JoinResult, error) {
	r, err := m.GetRoom(code)
	if err != nil {
		return JoinResult{}, err
	}

	guestID, err := m.generateToken()
	if err != nil {
		return JoinResult{}, err
	}
	guestPlayer := protocol.PlayerRef{
		ID:          "guest-" + guestID[:12],
		DisplayName: sanitizeDisplayName(displayName, "Player 2"),
		IsGuest:     true,
	}
	return r.Join(guestPlayer)
}

func (m *Manager) GetRoom(code string) (*Room, error) {
	normalized := NormalizeCode(code)
	m.mu.RLock()
	r, ok := m.rooms[normalized]
	m.mu.RUnlock()
	if !ok {
		return nil, ErrRoomNotFound
	}
	return r, nil
}

func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.rooms)
}

func (m *Manager) Close() {
	m.mu.Lock()
	list := make([]*Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		list = append(list, r)
	}
	m.rooms = make(map[string]*Room)
	m.mu.Unlock()

	for _, r := range list {
		r.Close()
	}
}

func NormalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func (m *Manager) removeRoom(code string) {
	m.mu.Lock()
	delete(m.rooms, code)
	m.mu.Unlock()
}

func (m *Manager) allocateCodeLocked() (string, error) {
	buf := make([]byte, roomCodeLen)
	for range 16 {
		if err := m.randBytes(buf); err != nil {
			return "", err
		}
		var sb strings.Builder
		sb.Grow(roomCodeLen)
		for _, b := range buf {
			sb.WriteByte(roomCodeAlphabet[int(b)%len(roomCodeAlphabet)])
		}
		code := sb.String()
		if _, exists := m.rooms[code]; !exists {
			return code, nil
		}
	}
	return "", fmt.Errorf("failed to allocate unique room code")
}

func (m *Manager) generateToken() (string, error) {
	buf := make([]byte, 16)
	if err := m.randBytes(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func (m *Manager) resolveHostColor(pref protocol.HostColorPreference) (protocol.Color, error) {
	switch pref {
	case protocol.HostColorBlack:
		return protocol.ColorBlack, nil
	case protocol.HostColorWhite:
		return protocol.ColorWhite, nil
	case protocol.HostColorRandom:
		buf := make([]byte, 1)
		if err := m.randBytes(buf); err != nil {
			return "", err
		}
		if buf[0]&1 == 0 {
			return protocol.ColorBlack, nil
		}
		return protocol.ColorWhite, nil
	default:
		return "", fmt.Errorf("invalid hostColor %q", pref)
	}
}

func sanitizeDisplayName(raw, fallback string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback
	}
	runes := []rune(trimmed)
	if len(runes) > 24 {
		return string(runes[:24])
	}
	return trimmed
}
