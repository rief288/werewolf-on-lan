package game

import "time"

// PublicPlayer là dữ liệu an toàn của người chơi được gửi xuống client.
type PublicPlayer struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Avatar     string     `json:"avatar"`
	IsHost     bool       `json:"isHost"`
	Ready      bool       `json:"ready"`
	Connected  bool       `json:"connected"`
	InGame     bool       `json:"inGame"`
	Alive      bool       `json:"alive"`
	SeenRole   bool       `json:"seenRole"`
	DeathCause DeathCause `json:"deathCause,omitempty"`
	Role       Role       `json:"role,omitempty"`
	RoleName   string     `json:"roleName,omitempty"`
	RoleIcon   string     `json:"roleIcon,omitempty"`
	RoleTeam   string     `json:"roleTeam,omitempty"`
	IsTeammate bool       `json:"isTeammate,omitempty"`
}

// NightView chứa dữ liệu riêng tư của pha đêm cho đúng người chơi đó.
type NightView struct {
	Step              NightStep         `json:"step"`
	StepTitle         string            `json:"stepTitle"`
	CanAct            bool              `json:"canAct"`
	Done              bool              `json:"done"`
	Acked             bool              `json:"acked"`
	LastProtectedID   string            `json:"lastProtectedId,omitempty"`
	SelectedTargetID  string            `json:"selectedTargetId,omitempty"`
	WolfVotes         map[string]string `json:"wolfVotes,omitempty"`
	WitchAttackTarget string            `json:"witchAttackTarget,omitempty"`
	WitchAttackName   string            `json:"witchAttackName,omitempty"`
	WitchHasHeal      bool              `json:"witchHasHeal,omitempty"`
	WitchHasPoison    bool              `json:"witchHasPoison,omitempty"`
	WitchHealPicked   bool              `json:"witchHealPicked,omitempty"`
	WitchPoisonID     string            `json:"witchPoisonId,omitempty"`
	SeerResultName    string            `json:"seerResultName,omitempty"`
	SeerResultTeam    string            `json:"seerResultTeam,omitempty"`
}

// GMNightSummary cung cấp dữ liệu real-time của đêm cho Human-GM.
type GMNightSummary struct {
	Step            NightStep         `json:"step"`
	BodyguardTarget string            `json:"bodyguardTarget,omitempty"`
	WolfTarget      string            `json:"wolfTarget,omitempty"`
	WolfVotes       map[string]string `json:"wolfVotes,omitempty"`
	WitchHealUsed   bool              `json:"witchHealUsed"`
	WitchPoisonID   string            `json:"witchPoisonId,omitempty"`
	SeerTarget      string            `json:"seerTarget,omitempty"`
	SeerResultTeam  string            `json:"seerResultTeam,omitempty"`
}

// VoteSummary tổng hợp bỏ phiếu ban ngày công khai.
type VoteSummary struct {
	Votes  map[string]string   `json:"votes"`
	Counts map[string]int      `json:"counts"`
	Voters map[string][]string `json:"voters"`
	MyVote string              `json:"myVote,omitempty"`
}

// RoomSnapshot là gói JSON trạng thái phòng đã lọc chống xem trộm cho từng client.
type RoomSnapshot struct {
	Code            string          `json:"code"`
	Phase           Phase           `json:"phase"`
	NightStep       NightStep       `json:"nightStep,omitempty"`
	DayNumber       int             `json:"dayNumber"`
	TimeLeft        int             `json:"timeLeft"`
	Paused          bool            `json:"paused"`
	Config          RoomConfig      `json:"config"`
	GameModes       []GameModeInfo  `json:"gameModes"`
	ClassicRoles    []RoleDef       `json:"classicRoles"`
	Players         []PublicPlayer  `json:"players"`
	HostID          string          `json:"hostId"`
	PlayingCount    int             `json:"playingCount"`
	TotalRoles      int             `json:"totalRoles"`
	SelfID          string          `json:"selfId"`
	SelfIsHost      bool            `json:"selfIsHost"`
	SelfIsHumanGM   bool            `json:"selfIsHumanGM"`
	SelfInGame      bool            `json:"selfInGame"`
	SelfAlive       bool            `json:"selfAlive"`
	SelfSeenRole    bool            `json:"selfSeenRole"`
	SelfRole        *RoleDef        `json:"selfRole,omitempty"`
	SelfToken       string          `json:"selfToken,omitempty"`
	Night           *NightView      `json:"night,omitempty"`
	GMNight         *GMNightSummary `json:"gmNight,omitempty"`
	Votes           *VoteSummary    `json:"votes,omitempty"`
	PendingHunterID string          `json:"pendingHunterId,omitempty"`
	Announcement    Announcement    `json:"announcement"`
	Winner          string          `json:"winner,omitempty"`
	WinnerText      string          `json:"winnerText,omitempty"`
	Logs            []GameLogEntry  `json:"logs,omitempty"`
}

// SnapshotFor tạo bản snapshot riêng an toàn cho từng người chơi (chống lộ vai trò qua DevTools).
func (r *Room) SnapshotFor(playerID string, includeToken bool) RoomSnapshot {
	now := time.Now()
	viewer := r.Players[playerID]
	isHumanGM := r.IsHumanGM(playerID)
	isGameOver := r.Phase == PhaseGameOver
	revealAll := isHumanGM || isGameOver

	snap := RoomSnapshot{
		Code:            r.Code,
		Phase:           r.Phase,
		NightStep:       r.NightStep,
		DayNumber:       r.DayNumber,
		TimeLeft:        r.remainingSeconds(now),
		Paused:          r.Paused,
		Config:          r.Config,
		GameModes:       AvailableGameModes(),
		ClassicRoles:    ClassicRoles(),
		HostID:          r.HostID,
		PlayingCount:    r.PlayingCount(),
		TotalRoles:      r.TotalRoles(),
		SelfID:          playerID,
		SelfIsHost:      playerID != "" && playerID == r.HostID,
		SelfIsHumanGM:   isHumanGM,
		PendingHunterID: r.PendingHunterID,
		Announcement:    r.Announcement,
		Winner:          r.Winner,
		WinnerText:      r.WinnerText,
	}

	if viewer != nil {
		snap.SelfInGame = viewer.InGame
		snap.SelfAlive = viewer.Alive
		snap.SelfSeenRole = viewer.SeenRole
		if viewer.InGame && viewer.Role != "" {
			ri := RoleInfo(viewer.Role)
			snap.SelfRole = &ri
		}
		if includeToken {
			snap.SelfToken = viewer.Token
		}
	}

	snap.Players = make([]PublicPlayer, 0, len(r.Order))
	for _, id := range r.Order {
		p, ok := r.Players[id]
		if !ok {
			continue
		}
		pub := PublicPlayer{
			ID:        p.ID,
			Name:      p.Name,
			Avatar:    p.Avatar,
			IsHost:    p.IsHost,
			Ready:     p.Ready,
			Connected: p.Connected,
			InGame:    p.InGame,
			Alive:     p.Alive,
			SeenRole:  p.SeenRole,
		}

		isSelf := p.ID == playerID
		isWolfTeammate := viewer != nil && viewer.InGame && viewer.Role == RoleWerewolf && p.InGame && p.Role == RoleWerewolf && !isSelf
		revealBecauseDead := p.InGame && !p.Alive && r.Config.HouseRules.RevealRoleOnDeath

		if p.InGame && !p.Alive {
			pub.DeathCause = p.DeathCause
		}
		if isWolfTeammate {
			pub.IsTeammate = true
		}

		if p.InGame && p.Role != "" && (revealAll || isSelf || isWolfTeammate || revealBecauseDead) {
			ri := RoleInfo(p.Role)
			pub.Role = p.Role
			pub.RoleName = ri.Name
			pub.RoleIcon = ri.Icon
			pub.RoleTeam = ri.Team
		}
		snap.Players = append(snap.Players, pub)
	}

	if r.Phase == PhaseNight {
		if viewer != nil && viewer.InGame {
			nv := &NightView{
				Step:      r.NightStep,
				StepTitle: nightStepTitle(r.NightStep),
				Acked:     viewer.NightAck,
			}
			if viewer.Alive {
				switch r.NightStep {
				case NightStepBodyguard:
					if viewer.Role == RoleBodyguard {
						nv.CanAct = true
						nv.Done = r.Night.BodyguardDone
						nv.LastProtectedID = viewer.LastProtectedID
						nv.SelectedTargetID = r.Night.BodyguardTarget
					}
				case NightStepWerewolf:
					if viewer.Role == RoleWerewolf {
						nv.CanAct = true
						nv.Done = r.Night.WolfVotes[viewer.ID] != ""
						nv.SelectedTargetID = r.Night.WolfVotes[viewer.ID]
						nv.WolfVotes = make(map[string]string)
						for k, v := range r.Night.WolfVotes {
							nv.WolfVotes[k] = v
						}
					}
				case NightStepWitch:
					if viewer.Role == RoleWitch {
						nv.CanAct = true
						nv.Done = r.Night.WitchDone
						nv.WitchHasHeal = !viewer.HasUsedHeal
						nv.WitchHasPoison = !viewer.HasUsedPoison
						nv.WitchHealPicked = r.Night.WitchHealUsed
						nv.WitchPoisonID = r.Night.WitchPoisonID
						if r.witchCanSeeAttackTarget() {
							nv.WitchAttackTarget = r.Night.WolfTarget
							nv.WitchAttackName = r.playerName(r.Night.WolfTarget)
						}
					}
				case NightStepSeer:
					if viewer.Role == RoleSeer {
						nv.CanAct = true
						nv.Done = r.Night.SeerDone
						nv.SelectedTargetID = r.Night.SeerTarget
						nv.SeerResultName = r.Night.SeerResultName
						nv.SeerResultTeam = r.Night.SeerResultTeam
					}
				}
			}
			snap.Night = nv
		}

		if isHumanGM {
			wolfVotes := make(map[string]string)
			for k, v := range r.Night.WolfVotes {
				wolfVotes[k] = v
			}
			snap.GMNight = &GMNightSummary{
				Step:            r.NightStep,
				BodyguardTarget: r.Night.BodyguardTarget,
				WolfTarget:      r.Night.WolfTarget,
				WolfVotes:       wolfVotes,
				WitchHealUsed:   r.Night.WitchHealUsed,
				WitchPoisonID:   r.Night.WitchPoisonID,
				SeerTarget:      r.Night.SeerTarget,
				SeerResultTeam:  r.Night.SeerResultTeam,
			}
		}
	}

	if r.Phase == PhaseDayVote {
		vs := &VoteSummary{
			Votes:  make(map[string]string),
			Counts: make(map[string]int),
			Voters: make(map[string][]string),
		}
		for voterID, targetID := range r.DayVotes {
			vs.Votes[voterID] = targetID
			vs.Counts[targetID]++
			vs.Voters[targetID] = append(vs.Voters[targetID], r.playerName(voterID))
			if voterID == playerID {
				vs.MyVote = targetID
			}
		}
		snap.Votes = vs
	}

	if revealAll {
		snap.Logs = make([]GameLogEntry, len(r.Logs))
		copy(snap.Logs, r.Logs)
	}

	return snap
}

func nightStepTitle(step NightStep) string {
	switch step {
	case NightStepBodyguard:
		return "🛡️ Bảo vệ thức dậy"
	case NightStepWerewolf:
		return "🐺 Ma Sói thức dậy"
	case NightStepWitch:
		return "🧙‍♀️ Phù thủy thức dậy"
	case NightStepSeer:
		return "🔮 Tiên tri thức dậy"
	default:
		return "🌙 Màn đêm buông xuống"
	}
}
