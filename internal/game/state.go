package game

import "time"

// Phase biểu diễn trạng thái hiện tại của phòng.
type Phase string

const (
	PhaseLobby Phase = "lobby"
	// Các pha Đêm/Ngày/Kết thúc sẽ được triển khai ở Milestone 2.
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
}

// PublicPlayer là dữ liệu an toàn của người chơi được broadcast cho cả phòng.
type PublicPlayer struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Avatar    string `json:"avatar"`
	IsHost    bool   `json:"isHost"`
	Ready     bool   `json:"ready"`
	Connected bool   `json:"connected"`
}

// Room lưu trạng thái toàn phòng.
type Room struct {
	Code      string             `json:"code"`
	Phase     Phase              `json:"phase"`
	Config    RoomConfig         `json:"config"`
	Players   map[string]*Player `json:"-"`
	Order     []string           `json:"-"` // Thứ tự người chơi tham gia
	HostID    string             `json:"hostId"`
	CreatedAt time.Time          `json:"createdAt"`
}

// NewRoom khởi tạo một phòng sảnh chờ mới.
func NewRoom(code string) *Room {
	return &Room{
		Code:      code,
		Phase:     PhaseLobby,
		Config:    DefaultRoomConfig(),
		Players:   make(map[string]*Player),
		Order:     make([]string, 0),
		CreatedAt: time.Now(),
	}
}

// PlayingCount trả về số người thực tế sẽ nhận vai trò.
// Ở chế độ human_gm, Host đứng ngoài làm Quản trò nên không tính vào số người nhận vai.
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

// OrderedPlayers trả về danh sách người chơi theo thứ tự tham gia.
func (r *Room) OrderedPlayers() []PublicPlayer {
	list := make([]PublicPlayer, 0, len(r.Order))
	for _, id := range r.Order {
		p, ok := r.Players[id]
		if !ok {
			continue
		}
		list = append(list, PublicPlayer{
			ID:        p.ID,
			Name:      p.Name,
			Avatar:    p.Avatar,
			IsHost:    p.IsHost,
			Ready:     p.Ready,
			Connected: p.Connected,
		})
	}
	return list
}

// RoomSnapshot là gói JSON trạng thái phòng gửi xuống client.
type RoomSnapshot struct {
	Code         string         `json:"code"`
	Phase        Phase          `json:"phase"`
	Config       RoomConfig     `json:"config"`
	GameModes    []GameModeInfo `json:"gameModes"`
	ClassicRoles []RoleDef      `json:"classicRoles"`
	Players      []PublicPlayer `json:"players"`
	HostID       string         `json:"hostId"`
	PlayingCount int            `json:"playingCount"`
	TotalRoles   int            `json:"totalRoles"`
	SelfID       string         `json:"selfId"`
	SelfIsHost   bool           `json:"selfIsHost"`
	SelfToken    string         `json:"selfToken,omitempty"`
}

// SnapshotFor tạo bản snapshot an toàn riêng cho từng người chơi (nền tảng chống xem trộm cho Milestone 2).
func (r *Room) SnapshotFor(playerID string, includeToken bool) RoomSnapshot {
	snap := RoomSnapshot{
		Code:         r.Code,
		Phase:        r.Phase,
		Config:       r.Config,
		GameModes:    AvailableGameModes(),
		ClassicRoles: ClassicRoles(),
		Players:      r.OrderedPlayers(),
		HostID:       r.HostID,
		PlayingCount: r.PlayingCount(),
		TotalRoles:   r.TotalRoles(),
		SelfID:       playerID,
		SelfIsHost:   playerID != "" && playerID == r.HostID,
	}
	if includeToken && playerID != "" {
		if p, ok := r.Players[playerID]; ok {
			snap.SelfToken = p.Token
		}
	}
	return snap
}
