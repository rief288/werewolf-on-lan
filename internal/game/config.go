package game

// GMMode xác định chế độ quản trò.
type GMMode string

const (
	GMModeAuto  GMMode = "auto_gm"
	GMModeHuman GMMode = "human_gm"
)

// GameMode xác định chế độ chơi.
type GameMode string

const (
	GameModeClassic     GameMode = "classic"
	GameModeOneNight    GameMode = "one_night"
	GameModeExpansion   GameMode = "expansion"
	GameModeChaos       GameMode = "chaos"
	GameModeHiddenRoles GameMode = "hidden_roles"
)

// GameModeInfo mô tả metadata cho thẻ chọn chế độ chơi ở sảnh Host.
type GameModeInfo struct {
	ID          GameMode `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Available   bool     `json:"available"`
	Badge       string   `json:"badge,omitempty"`
}

// AvailableGameModes trả về danh sách 5 chế độ chơi hiển thị ở sảnh chờ Host.
func AvailableGameModes() []GameModeInfo {
	return []GameModeInfo{
		{
			ID:          GameModeClassic,
			Name:        "Cơ bản",
			Description: "6 vai trò cốt lõi (Dân làng, Ma Sói, Tiên tri, Bảo vệ, Phù thủy, Thợ săn). Tự cân bằng cho 6–12 người.",
			Available:   true,
			Badge:       "Sẵn sàng",
		},
		{
			ID:          GameModeOneNight,
			Name:        "Một đêm",
			Description: "Chơi nhanh 1 đêm duy nhất (kiểu One Night), tráo/soi bài và bỏ phiếu chốt ngay ban ngày.",
			Available:   false,
			Badge:       "Đang xây dựng",
		},
		{
			ID:          GameModeExpansion,
			Name:        "Mở rộng",
			Description: "Thêm Sói Nguyền, Sói Con, Bán Sói, Cupid, Già Làng, Thị Trưởng cho nhóm đông.",
			Available:   false,
			Badge:       "Đang xây dựng",
		},
		{
			ID:          GameModeChaos,
			Name:        "Làng điên",
			Description: "Hỗn loạn nhiều phe thứ 3 và tương tác bất ngờ (Kẻ Chán Đời, Cupid, nhiều vai chức năng).",
			Available:   false,
			Badge:       "Đang xây dựng",
		},
		{
			ID:          GameModeHiddenRoles,
			Name:        "Ẩn vai",
			Description: "Ẩn thông tin bộ vai trong ván, không công bố số lượng từng vai khi bắt đầu.",
			Available:   false,
			Badge:       "Đang xây dựng",
		},
	}
}

// IsGameModeAvailable kiểm tra chế độ chơi có sẵn sàng để chọn hay không.
func IsGameModeAvailable(mode GameMode) bool {
	for _, m := range AvailableGameModes() {
		if m.ID == mode {
			return m.Available
		}
	}
	return false
}

// HouseRules chứa 3 tùy chọn luật nhóm có thể chỉnh trước khi bắt đầu ván.
type HouseRules struct {
	// true: Phù thủy thấy tên người bị Sói cắn kể cả khi đã được Bảo vệ.
	// false: Ẩn nếu nạn nhân đã được Bảo vệ thành công.
	WitchSeesProtectedTarget bool `json:"witchSeesProtectedTarget"`

	// true: Cho phép Phù thủy dùng cả Bình Cứu và Bình Độc trong cùng 1 đêm.
	// false: Tối đa 1 bình mỗi đêm.
	WitchAllowTwoPotionsPerNight bool `json:"witchAllowTwoPotionsPerNight"`

	// true: Lật công khai vai trò ngay khi người chơi chết.
	// false: Giữ kín vai trò tới cuối ván (chỉ thông báo đã chết).
	RevealRoleOnDeath bool `json:"revealRoleOnDeath"`
}

// DefaultHouseRules trả về luật mặc định của chế độ Cơ bản.
func DefaultHouseRules() HouseRules {
	return HouseRules{
		WitchSeesProtectedTarget:     true,
		WitchAllowTwoPotionsPerNight: false,
		RevealRoleOnDeath:            false,
	}
}

// Role định danh vai trò trong chế độ Cơ bản.
type Role string

const (
	RoleVillager  Role = "villager"
	RoleWerewolf  Role = "werewolf"
	RoleSeer      Role = "seer"
	RoleBodyguard Role = "bodyguard"
	RoleWitch     Role = "witch"
	RoleHunter    Role = "hunter"
)

// RoleDef mô tả thông tin hiển thị của vai trò.
type RoleDef struct {
	ID          Role   `json:"id"`
	Name        string `json:"name"`
	Team        string `json:"team"` // "village" | "wolf"
	Icon        string `json:"icon"`
	Description string `json:"description"`
}

// ClassicRoles trả về danh sách 6 vai trò cốt lõi.
func ClassicRoles() []RoleDef {
	return []RoleDef{
		{
			ID:          RoleVillager,
			Name:        "Dân làng",
			Team:        "village",
			Icon:        "🧑‍🌾",
			Description: "Không có chức năng đêm. Thảo luận và bỏ phiếu ban ngày để tìm ra Ma Sói.",
		},
		{
			ID:          RoleWerewolf,
			Name:        "Ma Sói",
			Team:        "wolf",
			Icon:        "🐺",
			Description: "Thấy đồng đội Sói. Mỗi đêm cùng chọn cắn 1 người để loại khỏi làng.",
		},
		{
			ID:          RoleSeer,
			Name:        "Tiên tri",
			Team:        "village",
			Icon:        "🔮",
			Description: "Mỗi đêm soi 1 người để biết người đó thuộc Phe Sói hay Phe Dân.",
		},
		{
			ID:          RoleBodyguard,
			Name:        "Bảo vệ",
			Team:        "village",
			Icon:        "🛡️",
			Description: "Mỗi đêm bảo vệ 1 người khỏi bị Sói cắn (không bảo vệ trùng 2 đêm liên tiếp).",
		},
		{
			ID:          RoleWitch,
			Name:        "Phù thủy",
			Team:        "village",
			Icon:        "🧙‍♀️",
			Description: "Có 1 Bình Cứu và 1 Bình Độc dùng cho cả ván đấu.",
		},
		{
			ID:          RoleHunter,
			Name:        "Thợ săn",
			Team:        "village",
			Icon:        "🏹",
			Description: "Khi bị Sói cắn hoặc bị treo cổ, được bắn kéo theo 1 người. Bị đầu độc thì không bắn được.",
		},
	}
}

// RoleInfo tra cứu nhanh thông tin hiển thị của vai trò.
func RoleInfo(role Role) RoleDef {
	for _, r := range ClassicRoles() {
		if r.ID == role {
			return r
		}
	}
	return RoleDef{ID: role, Name: string(role), Team: "village", Icon: "❔"}
}

// RoomConfig gom toàn bộ cấu hình sảnh chờ do Host điều chỉnh.
type RoomConfig struct {
	GMMode     GMMode       `json:"gmMode"`
	GameMode   GameMode     `json:"gameMode"`
	HouseRules HouseRules   `json:"houseRules"`
	RoleCounts map[Role]int `json:"roleCounts"`
}

// DefaultRoleCounts trả về bộ vai cân bằng mặc định theo số lượng người chơi.
func DefaultRoleCounts(playerCount int) map[Role]int {
	counts := map[Role]int{
		RoleWerewolf:  1,
		RoleSeer:      1,
		RoleBodyguard: 1,
		RoleWitch:     1,
		RoleHunter:    0,
		RoleVillager:  0,
	}

	switch {
	case playerCount <= 4:
		counts[RoleWerewolf] = 1
		counts[RoleSeer] = 1
		counts[RoleBodyguard] = 0
		counts[RoleWitch] = 1
		counts[RoleHunter] = 0
		counts[RoleVillager] = maxInt(0, playerCount-3)
	case playerCount == 5:
		counts[RoleWerewolf] = 1
		counts[RoleSeer] = 1
		counts[RoleBodyguard] = 1
		counts[RoleWitch] = 1
		counts[RoleHunter] = 0
		counts[RoleVillager] = 1
	case playerCount == 6:
		counts[RoleWerewolf] = 1
		counts[RoleSeer] = 1
		counts[RoleBodyguard] = 1
		counts[RoleWitch] = 1
		counts[RoleHunter] = 0
		counts[RoleVillager] = 2
	case playerCount == 7:
		counts[RoleWerewolf] = 2
		counts[RoleSeer] = 1
		counts[RoleBodyguard] = 1
		counts[RoleWitch] = 1
		counts[RoleHunter] = 0
		counts[RoleVillager] = 2
	case playerCount == 8:
		counts[RoleWerewolf] = 2
		counts[RoleSeer] = 1
		counts[RoleBodyguard] = 1
		counts[RoleWitch] = 1
		counts[RoleHunter] = 1
		counts[RoleVillager] = 2
	case playerCount == 9:
		counts[RoleWerewolf] = 2
		counts[RoleSeer] = 1
		counts[RoleBodyguard] = 1
		counts[RoleWitch] = 1
		counts[RoleHunter] = 1
		counts[RoleVillager] = 3
	case playerCount <= 11:
		counts[RoleWerewolf] = 3
		counts[RoleSeer] = 1
		counts[RoleBodyguard] = 1
		counts[RoleWitch] = 1
		counts[RoleHunter] = 1
		counts[RoleVillager] = maxInt(0, playerCount-7)
	default:
		wolves := playerCount / 3
		if wolves < 3 {
			wolves = 3
		}
		counts[RoleWerewolf] = wolves
		counts[RoleSeer] = 1
		counts[RoleBodyguard] = 1
		counts[RoleWitch] = 1
		counts[RoleHunter] = 1
		counts[RoleVillager] = maxInt(0, playerCount-wolves-4)
	}

	return counts
}

// DefaultRoomConfig khởi tạo cấu hình mặc định cho phòng mới.
func DefaultRoomConfig() RoomConfig {
	return RoomConfig{
		GMMode:     GMModeAuto,
		GameMode:   GameModeClassic,
		HouseRules: DefaultHouseRules(),
		RoleCounts: DefaultRoleCounts(6),
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
