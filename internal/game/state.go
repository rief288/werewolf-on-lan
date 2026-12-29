package game

import "time"

// Phase biểu diễn trạng thái hiện tại của phòng.
type Phase string

const (
	PhaseLobby      Phase = "lobby"
	PhaseRoleReveal Phase = "role_reveal"
	PhaseNight      Phase = "night"
	PhaseMorning    Phase = "morning"
	PhaseHunterShot Phase = "hunter_shot"
	PhaseDayDiscuss Phase = "day_discuss"
	PhaseDayVote    Phase = "day_vote"
	PhaseVoteResult Phase = "vote_result"
	PhaseGameOver   Phase = "game_over"
)

// NightStep biểu diễn bước hành động bên trong pha Đêm.
type NightStep string

const (
	NightStepNone      NightStep = ""
	NightStepBodyguard NightStep = "bodyguard"
	NightStepWerewolf  NightStep = "werewolf"
	NightStepWitch     NightStep = "witch"
	NightStepSeer      NightStep = "seer"
)

// DeathCause ghi nguyên nhân người chơi bị loại.
type DeathCause string

const (
	DeathNone   DeathCause = ""
	DeathWolf   DeathCause = "wolf"
	DeathPoison DeathCause = "poison"
	DeathLynch  DeathCause = "lynch"
	DeathHunter DeathCause = "hunter"
)

// Player đại diện cho một người chơi trong phòng.
type Player struct {
	ID        string    `json:"id"`
	Token     string    `json:"-"` // Không bao giờ gửi token của người khác xuống client
	Name      string    `json:"name"`
	Avatar    string    `json:"avatar"`
	IsHost    bool      `json:"isHost"`
	Ready     bool      `json:"ready"`
	Connected bool      `json:"connected"`
	JoinedAt  time.Time `json:"joinedAt"`
	LastSeen  time.Time `json:"-"`

	// Trạng thái trong ván đấu
	InGame          bool       `json:"-"`
	Role            Role       `json:"-"`
	Alive           bool       `json:"-"`
	DeathCause      DeathCause `json:"-"`
	DeathNight      int        `json:"-"`
	SeenRole        bool       `json:"-"`
	HasUsedHeal     bool       `json:"-"`
	HasUsedPoison   bool       `json:"-"`
	LastProtectedID string     `json:"-"`
	NightAck        bool       `json:"-"` // Người không hành động bấm xác nhận giả chống lộ thao tác
}

// NightState lưu các lựa chọn trong đêm hiện tại (chỉ nằm ở server + GM view).
type NightState struct {
	BodyguardTarget string            `json:"bodyguardTarget"`
	BodyguardDone   bool              `json:"bodyguardDone"`
	WolfVotes       map[string]string `json:"wolfVotes"` // wolfID -> targetID
	WolfTarget      string            `json:"wolfTarget"`
	WolfDone        bool              `json:"wolfDone"`
	WitchHealUsed   bool              `json:"witchHealUsed"`
	WitchPoisonID   string            `json:"witchPoisonId"`
	WitchDone       bool              `json:"witchDone"`
	SeerTarget      string            `json:"seerTarget"`
	SeerResultTeam  string            `json:"seerResultTeam"` // "wolf" | "village"
	SeerResultName  string            `json:"seerResultName"`
	SeerDone        bool              `json:"seerDone"`
}

func newNightState() NightState {
	return NightState{
		WolfVotes: make(map[string]string),
	}
}

// Announcement hiển thị kết quả công bố buổi sáng hoặc sau khi bỏ phiếu.
type Announcement struct {
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Deaths  []string `json:"deaths,omitempty"`
}

// GameLogEntry là 1 dòng trong nhật ký ván đấu (chỉ hiện cho Human-GM và ở Game Over).
type GameLogEntry struct {
	Day     int    `json:"day"`
	Phase   string `json:"phase"`
	Message string `json:"message"`
}

// Room lưu trạng thái toàn phòng.
type Room struct {
	Code      string             `json:"code"`
	Phase     Phase              `json:"phase"`
	NightStep NightStep          `json:"nightStep"`
	DayNumber int                `json:"dayNumber"`
	Config    RoomConfig         `json:"config"`
	Players   map[string]*Player `json:"-"`
	Order     []string           `json:"-"`
	HostID    string             `json:"hostId"`
	CreatedAt time.Time          `json:"createdAt"`

	// Timer & điều phối
	PhaseEndsAt     time.Time `json:"-"`
	Paused          bool      `json:"-"`
	PausedRemainSec int       `json:"-"`

	// Dữ liệu vòng hiện tại
	Night              NightState
	LastNightDeaths    []string
	DayVotes           map[string]string
	PendingHunterID    string
	PendingHunterAfter Phase
	Announcement       Announcement
	Winner             string
	WinnerText         string
	Logs               []GameLogEntry
}

// NewRoom khởi tạo một phòng sảnh chờ mới.
func NewRoom(code string) *Room {
	return &Room{
		Code:      code,
		Phase:     PhaseLobby,
		Config:    DefaultRoomConfig(),
		Players:   make(map[string]*Player),
		Order:     make([]string, 0),
		Night:     newNightState(),
		DayVotes:  make(map[string]string),
		Logs:      make([]GameLogEntry, 0),
		CreatedAt: time.Now(),
	}
}

// PlayingCount trả về số người thực tế sẽ nhận vai trò.
func (r *Room) PlayingCount() int {
	total := len(r.Order)
	if r.Config.GMMode == GMModeHuman && r.HostID != "" {
		if _, ok := r.Players[r.HostID]; ok {
			total--
		}
	}
	if total < 0 {
		return 0
	}
	return total
}

// TotalRoles đếm tổng số vai đang cấu hình trong RoomConfig.RoleCounts.
func (r *Room) TotalRoles() int {
	total := 0
	for _, c := range r.Config.RoleCounts {
		total += c
	}
	return total
}

// IsHumanGM kiểm tra một player có phải Quản trò người của ván này không.
func (r *Room) IsHumanGM(playerID string) bool {
	return r.Config.GMMode == GMModeHuman && playerID != "" && playerID == r.HostID
}

func (r *Room) playerName(id string) string {
	if p, ok := r.Players[id]; ok {
		return p.Name
	}
	return "Không rõ"
}

func (r *Room) addLog(phase, msg string) {
	r.Logs = append(r.Logs, GameLogEntry{
		Day:     r.DayNumber,
		Phase:   phase,
		Message: msg,
	})
}

func (r *Room) remainingSeconds(now time.Time) int {
	if r.Paused {
		return r.PausedRemainSec
	}
	if r.PhaseEndsAt.IsZero() {
		return 0
	}
	sec := int(r.PhaseEndsAt.Sub(now).Seconds())
	if sec < 0 {
		return 0
	}
	return sec
}
