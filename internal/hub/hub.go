package hub

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gorilla/websocket"
	"werewolf-on-lan/internal/game"
)

var allowedAvatars = map[string]bool{
	"😀": true, "😎": true, "🦊": true, "🐺": true,
	"🐱": true, "🐶": true, "🐼": true, "🐯": true,
	"🐸": true, "🦉": true, "🧙": true, "🕵️": true,
	"👻": true, "🧛": true, "🤠": true, "🎭": true,
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Hub quản lý phòng chơi và toàn bộ kết nối WebSocket.
type Hub struct {
	mu      sync.Mutex
	room    *game.Room
	clients map[*Client]bool
	byID    map[string]*Client
}

// NewHub khởi tạo Hub với một phòng mặc định và bộ đếm thời gian tự động.
func NewHub() *Hub {
	code := generateRoomCode()
	h := &Hub{
		room:    game.NewRoom(code),
		clients: make(map[*Client]bool),
		byID:    make(map[string]*Client),
	}
	go h.runTicker()
	return h
}

func (h *Hub) runTicker() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for now := range ticker.C {
		h.mu.Lock()
		changed := h.room.CheckTick(now)
		if changed {
			h.broadcastStateLocked()
		}
		h.mu.Unlock()
	}
}

// RoomCode trả về mã phòng hiện tại.
func (h *Hub) RoomCode() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.room.Code
}

// ServeWS nâng cấp HTTP request lên WebSocket.
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[ws] upgrade error: %v", err)
		return
	}

	client := newClient(h, conn)
	h.mu.Lock()
	h.clients[client] = true
	h.mu.Unlock()

	go client.writePump()
	go client.readPump()
}

func (h *Hub) unregisterClient(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.clients, c)
	if c.playerID != "" {
		if current, ok := h.byID[c.playerID]; ok && current == c {
			delete(h.byID, c.playerID)
			if p, exists := h.room.Players[c.playerID]; exists {
				p.Connected = false
				p.LastSeen = time.Now()
				h.broadcastStateLocked()
			}
		}
	}
}

func (h *Hub) handleMessage(c *Client, msg IncomingMessage) {
	switch msg.Type {
	case "join":
		h.handleJoin(c, msg.Payload)
	case "update_profile":
		h.handleUpdateProfile(c, msg.Payload)
	case "toggle_ready":
		h.handleToggleReady(c)
	case "update_config":
		h.handleUpdateConfig(c, msg.Payload)
	case "auto_balance":
		h.handleAutoBalance(c)
	case "kick_player":
		h.handleKickPlayer(c, msg.Payload)
	case "transfer_host":
		h.handleTransferHost(c, msg.Payload)

	// Milestone 2 — In-game commands
	case "start_game":
		h.handleStartGame(c)
	case "role_seen":
		h.handleRoleSeen(c)
	case "night_action":
		h.handleNightAction(c, msg.Payload)
	case "hunter_shot":
		h.handleHunterShot(c, msg.Payload)
	case "day_vote":
		h.handleDayVote(c, msg.Payload)
	case "advance_phase":
		h.handleAdvancePhase(c)
	case "add_time":
		h.handleAddTime(c, msg.Payload)
	case "toggle_pause":
		h.handleTogglePause(c)
	case "new_round":
		h.handleNewRound(c)
	default:
		c.sendError("unknown_type", "Lệnh không được hỗ trợ.")
	}
}

type joinPayload struct {
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	PlayerID     string `json:"playerId"`
	SessionToken string `json:"sessionToken"`
}

func (h *Hub) handleJoin(c *Client, raw json.RawMessage) {
	var p joinPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		c.sendError("bad_payload", "Thông tin tham gia không hợp lệ.")
		return
	}

	name := sanitizeName(p.Name)
	avatar := sanitizeAvatar(p.Avatar)

	h.mu.Lock()
	defer h.mu.Unlock()

	if p.PlayerID != "" && p.SessionToken != "" {
		if existing, ok := h.room.Players[p.PlayerID]; ok && existing.Token == p.SessionToken {
			if oldClient, connected := h.byID[existing.ID]; connected && oldClient != c {
				oldClient.playerID = ""
				oldClient.sendJSON("replaced", map[string]string{
					"message": "Phiên của bạn đã được mở ở tab hoặc thiết bị khác.",
				})
				close(oldClient.send)
				delete(h.clients, oldClient)
			}

			existing.Connected = true
			existing.LastSeen = time.Now()
			if name != "" && h.room.Phase == game.PhaseLobby {
				existing.Name = name
			}
			if p.Avatar != "" && h.room.Phase == game.PhaseLobby {
				existing.Avatar = avatar
			}

			c.playerID = existing.ID
			h.byID[existing.ID] = c

			c.sendJSON("joined", h.room.SnapshotFor(existing.ID, true))
			h.broadcastStateLocked()
			return
		}
	}

	if name == "" {
		c.sendError("name_required", "Vui lòng nhập tên hiển thị.")
		return
	}
	if h.room.Phase != game.PhaseLobby {
		c.sendError("game_started", "Ván đấu đã bắt đầu, không thể vào thêm.")
		return
	}

	newID := "p_" + randomHex(6)
	newToken := randomHex(16)
	isHost := h.room.HostID == ""

	player := &game.Player{
		ID:        newID,
		Token:     newToken,
		Name:      name,
		Avatar:    avatar,
		IsHost:    isHost,
		Ready:     false,
		Connected: true,
		JoinedAt:  time.Now(),
		LastSeen:  time.Now(),
	}

	h.room.Players[newID] = player
	h.room.Order = append(h.room.Order, newID)
	if isHost {
		h.room.HostID = newID
	}

	c.playerID = newID
	h.byID[newID] = c

	c.sendJSON("joined", h.room.SnapshotFor(newID, true))
	h.broadcastStateLocked()
}

type profilePayload struct {
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}

func (h *Hub) handleUpdateProfile(c *Client, raw json.RawMessage) {
	var p profilePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		c.sendError("bad_payload", "Dữ liệu hồ sơ không hợp lệ.")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	player, ok := h.requirePlayerLocked(c)
	if !ok {
		return
	}
	if h.room.Phase != game.PhaseLobby {
		c.sendError("not_lobby", "Chỉ đổi tên khi ở sảnh chờ.")
		return
	}
	if name := sanitizeName(p.Name); name != "" {
		player.Name = name
	}
	if p.Avatar != "" {
		player.Avatar = sanitizeAvatar(p.Avatar)
	}
	player.LastSeen = time.Now()
	h.broadcastStateLocked()
}

func (h *Hub) handleToggleReady(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.room.Phase != game.PhaseLobby {
		return
	}
	player, ok := h.requirePlayerLocked(c)
	if !ok {
		return
	}
	player.Ready = !player.Ready
	player.LastSeen = time.Now()
	h.broadcastStateLocked()
}

type configPayload struct {
	GMMode     *game.GMMode      `json:"gmMode,omitempty"`
	GameMode   *game.GameMode    `json:"gameMode,omitempty"`
	HouseRules *game.HouseRules  `json:"houseRules,omitempty"`
	RoleCounts map[game.Role]int `json:"roleCounts,omitempty"`
}

func (h *Hub) handleUpdateConfig(c *Client, raw json.RawMessage) {
	var p configPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		c.sendError("bad_payload", "Dữ liệu cấu hình không hợp lệ.")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.requireHostLocked(c) {
		return
	}
	if h.room.Phase != game.PhaseLobby {
		c.sendError("not_lobby", "Chỉ có thể đổi cài đặt khi ở sảnh chờ.")
		return
	}

	if p.GMMode != nil {
		if *p.GMMode == game.GMModeAuto || *p.GMMode == game.GMModeHuman {
			h.room.Config.GMMode = *p.GMMode
		} else {
			c.sendError("invalid_gm_mode", "Chế độ quản trò không hợp lệ.")
			return
		}
	}

	if p.GameMode != nil {
		if !game.IsGameModeAvailable(*p.GameMode) {
			c.sendError("mode_unavailable", "Chế độ chơi này đang xây dựng.")
			return
		}
		h.room.Config.GameMode = *p.GameMode
	}

	if p.HouseRules != nil {
		h.room.Config.HouseRules = *p.HouseRules
	}

	if p.RoleCounts != nil {
		validRoles := make(map[game.Role]bool)
		for _, rd := range game.ClassicRoles() {
			validRoles[rd.ID] = true
		}
		for role, count := range p.RoleCounts {
			if !validRoles[role] {
				continue
			}
			if count < 0 {
				count = 0
			}
			if count > 20 {
				count = 20
			}
			h.room.Config.RoleCounts[role] = count
		}
	}

	h.broadcastStateLocked()
}

func (h *Hub) handleAutoBalance(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.requireHostLocked(c) {
		return
	}
	if h.room.Phase != game.PhaseLobby {
		c.sendError("not_lobby", "Chỉ có thể cân bằng vai trò khi ở sảnh chờ.")
		return
	}

	count := h.room.PlayingCount()
	if count < 4 {
		count = 4
	}
	h.room.Config.RoleCounts = game.DefaultRoleCounts(count)
	h.broadcastStateLocked()
}

type targetPayload struct {
	PlayerID string `json:"playerId"`
}

func (h *Hub) handleKickPlayer(c *Client, raw json.RawMessage) {
	var p targetPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		c.sendError("bad_payload", "Dữ liệu không hợp lệ.")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.requireHostLocked(c) {
		return
	}
	if h.room.Phase != game.PhaseLobby {
		c.sendError("not_lobby", "Chỉ có thể mời ra khi ở sảnh chờ.")
		return
	}
	if p.PlayerID == "" || p.PlayerID == h.room.HostID {
		return
	}
	if _, exists := h.room.Players[p.PlayerID]; !exists {
		return
	}

	if targetClient, ok := h.byID[p.PlayerID]; ok {
		targetClient.playerID = ""
		targetClient.sendJSON("kicked", map[string]string{
			"message": "Bạn đã được Host mời ra khỏi phòng.",
		})
		close(targetClient.send)
		delete(h.clients, targetClient)
		delete(h.byID, p.PlayerID)
	}

	delete(h.room.Players, p.PlayerID)
	newOrder := make([]string, 0, len(h.room.Order))
	for _, id := range h.room.Order {
		if id != p.PlayerID {
			newOrder = append(newOrder, id)
		}
	}
	h.room.Order = newOrder
	h.broadcastStateLocked()
}

func (h *Hub) handleTransferHost(c *Client, raw json.RawMessage) {
	var p targetPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		c.sendError("bad_payload", "Dữ liệu không hợp lệ.")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.requireHostLocked(c) {
		return
	}
	if h.room.Phase != game.PhaseLobby {
		c.sendError("not_lobby", "Chỉ có thể giao Host khi ở sảnh chờ.")
		return
	}
	newHost, exists := h.room.Players[p.PlayerID]
	if !exists || p.PlayerID == h.room.HostID {
		return
	}
	if oldHost, ok := h.room.Players[h.room.HostID]; ok {
		oldHost.IsHost = false
	}
	newHost.IsHost = true
	h.room.HostID = newHost.ID
	h.broadcastStateLocked()
}

// ---------- IN-GAME HANDLERS ----------

func (h *Hub) handleStartGame(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.requireHostLocked(c) {
		return
	}
	if err := h.room.StartGame(time.Now()); err != nil {
		c.sendError("cannot_start", err.Error())
		return
	}
	h.broadcastStateLocked()
}

func (h *Hub) handleRoleSeen(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.requirePlayerLocked(c); !ok {
		return
	}
	_ = h.room.MarkRoleSeen(c.playerID, time.Now())
	h.broadcastStateLocked()
}

type nightActionPayload struct {
	Action   string `json:"action"`
	TargetID string `json:"targetId"`
}

func (h *Hub) handleNightAction(c *Client, raw json.RawMessage) {
	var p nightActionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		c.sendError("bad_payload", "Dữ liệu hành động đêm không hợp lệ.")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.requirePlayerLocked(c); !ok {
		return
	}
	if err := h.room.SubmitNightAction(c.playerID, p.Action, p.TargetID, time.Now()); err != nil {
		c.sendError("night_error", err.Error())
		return
	}
	h.broadcastStateLocked()
}

type shotPayload struct {
	TargetID string `json:"targetId"`
}

func (h *Hub) handleHunterShot(c *Client, raw json.RawMessage) {
	var p shotPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		c.sendError("bad_payload", "Dữ liệu bắn không hợp lệ.")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.requirePlayerLocked(c); !ok {
		return
	}
	if err := h.room.SubmitHunterShot(c.playerID, p.TargetID, time.Now()); err != nil {
		c.sendError("shot_error", err.Error())
		return
	}
	h.broadcastStateLocked()
}

type votePayload struct {
	TargetID string `json:"targetId"`
}

func (h *Hub) handleDayVote(c *Client, raw json.RawMessage) {
	var p votePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		c.sendError("bad_payload", "Dữ liệu bỏ phiếu không hợp lệ.")
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.requirePlayerLocked(c); !ok {
		return
	}
	if err := h.room.SubmitDayVote(c.playerID, p.TargetID, time.Now()); err != nil {
		c.sendError("vote_error", err.Error())
		return
	}
	h.broadcastStateLocked()
}

func (h *Hub) handleAdvancePhase(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.requireHostLocked(c) {
		return
	}
	h.room.AdvancePhase(time.Now())
	h.broadcastStateLocked()
}

type timePayload struct {
	Seconds int `json:"seconds"`
}

func (h *Hub) handleAddTime(c *Client, raw json.RawMessage) {
	var p timePayload
	_ = json.Unmarshal(raw, &p)
	if p.Seconds <= 0 {
		p.Seconds = 30
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.requireHostLocked(c) {
		return
	}
	h.room.AddDiscussTime(p.Seconds, time.Now())
	h.broadcastStateLocked()
}

func (h *Hub) handleTogglePause(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.requireHostLocked(c) {
		return
	}
	h.room.TogglePause(time.Now())
	h.broadcastStateLocked()
}

func (h *Hub) handleNewRound(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.requireHostLocked(c) {
		return
	}
	h.room.ReturnToLobby()
	h.broadcastStateLocked()
}

func (h *Hub) requirePlayerLocked(c *Client) (*game.Player, bool) {
	if c.playerID == "" {
		c.sendError("not_joined", "Bạn chưa vào phòng.")
		return nil, false
	}
	p, ok := h.room.Players[c.playerID]
	if !ok {
		c.sendError("not_found", "Không tìm thấy phiên người chơi.")
		return nil, false
	}
	return p, true
}

func (h *Hub) requireHostLocked(c *Client) bool {
	if c.playerID == "" || c.playerID != h.room.HostID {
		c.sendError("forbidden", "Chỉ Host mới có quyền thực hiện thao tác này.")
		return false
	}
	return true
}

func (h *Hub) broadcastStateLocked() {
	for id, client := range h.byID {
		snap := h.room.SnapshotFor(id, false)
		client.sendJSON("state", snap)
	}
}

func sanitizeName(raw string) string {
	s := strings.TrimSpace(raw)
	if utf8.RuneCountInString(s) > 20 {
		runes := []rune(s)
		s = string(runes[:20])
	}
	return s
}

func sanitizeAvatar(raw string) string {
	if allowedAvatars[raw] {
		return raw
	}
	return "🐺"
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "fallback"
	}
	return hex.EncodeToString(b)
}

func generateRoomCode() string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "WOLF"
	}
	out := make([]byte, 4)
	for i := range out {
		out[i] = letters[int(b[i])%len(letters)]
	}
	return string(out)
}
