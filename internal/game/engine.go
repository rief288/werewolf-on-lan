package game

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

const (
	durRoleReveal = 18 * time.Second
	durNightStep  = 25 * time.Second
	durMorning    = 8 * time.Second
	durHunterShot = 20 * time.Second
	durDayDiscuss = 120 * time.Second
	durDayVote    = 45 * time.Second
	durVoteResult = 7 * time.Second
)

// StartGame chia vai trò ngẫu nhiên và bắt đầu ván đấu.
func (r *Room) StartGame(now time.Time) error {
	if r.Phase != PhaseLobby {
		return errors.New("ván đấu đã bắt đầu")
	}
	if !IsGameModeAvailable(r.Config.GameMode) {
		return errors.New("chế độ chơi này đang xây dựng")
	}

	playingIDs := make([]string, 0, len(r.Order))
	for _, id := range r.Order {
		if r.IsHumanGM(id) {
			continue
		}
		playingIDs = append(playingIDs, id)
	}
	if len(playingIDs) < 3 {
		return errors.New("cần ít nhất 3 người nhận vai để bắt đầu")
	}
	if r.TotalRoles() != len(playingIDs) {
		return fmt.Errorf("đang cấu hình %d vai nhưng có %d người nhận vai", r.TotalRoles(), len(playingIDs))
	}
	if r.Config.RoleCounts[RoleWerewolf] <= 0 {
		return errors.New("cần ít nhất 1 Ma Sói trong ván")
	}
	if r.Config.RoleCounts[RoleWerewolf] >= len(playingIDs) {
		return errors.New("cần ít nhất 1 người phe Dân trong ván")
	}

	deck := make([]Role, 0, len(playingIDs))
	for _, rd := range ClassicRoles() {
		count := r.Config.RoleCounts[rd.ID]
		for i := 0; i < count; i++ {
			deck = append(deck, rd.ID)
		}
	}
	shuffleRoles(deck)

	for _, id := range r.Order {
		p := r.Players[id]
		p.InGame = false
		p.Role = ""
		p.Alive = false
		p.DeathCause = DeathNone
		p.DeathNight = 0
		p.SeenRole = false
		p.HasUsedHeal = false
		p.HasUsedPoison = false
		p.LastProtectedID = ""
		p.NightAck = false
		p.Ready = false
	}

	for i, id := range playingIDs {
		p := r.Players[id]
		p.InGame = true
		p.Role = deck[i]
		p.Alive = true
	}

	r.DayNumber = 1
	r.Night = newNightState()
	r.LastNightDeaths = nil
	r.DayVotes = make(map[string]string)
	r.PendingHunterID = ""
	r.PendingHunterAfter = ""
	r.Winner = ""
	r.WinnerText = ""
	r.Logs = make([]GameLogEntry, 0)
	r.Paused = false
	r.PausedRemainSec = 0

	r.addLog("Bắt đầu", fmt.Sprintf("Ván mới bắt đầu với %d người nhận vai (GM: %s).", len(playingIDs), r.Config.GMMode))
	for _, id := range playingIDs {
		p := r.Players[id]
		r.addLog("Chia vai", fmt.Sprintf("%s nhận vai %s %s", p.Name, RoleInfo(p.Role).Icon, RoleInfo(p.Role).Name))
	}

	r.Phase = PhaseRoleReveal
	r.NightStep = NightStepNone
	r.setTimer(durRoleReveal, now)
	return nil
}

// MarkRoleSeen đánh dấu người chơi đã xem vai trò của mình.
func (r *Room) MarkRoleSeen(playerID string, now time.Time) error {
	if r.Phase != PhaseRoleReveal {
		return nil
	}
	p, ok := r.Players[playerID]
	if !ok || !p.InGame {
		return nil
	}
	p.SeenRole = true

	if r.Config.GMMode == GMModeAuto && r.allRolesSeen() {
		r.beginNight(now)
	}
	return nil
}

// SubmitNightAction xử lý hành động trong pha đêm (hoặc xác nhận giả của vai khác).
func (r *Room) SubmitNightAction(playerID, action, targetID string, now time.Time) error {
	if r.Phase != PhaseNight {
		return errors.New("hiện không phải pha đêm")
	}
	p, ok := r.Players[playerID]
	if !ok || !p.InGame || !p.Alive {
		return errors.New("bạn không thể hành động lúc này")
	}

	if action == "ack" {
		p.NightAck = true
		return nil
	}

	switch r.NightStep {
	case NightStepBodyguard:
		if p.Role != RoleBodyguard {
			return errors.New("không phải lượt của bạn")
		}
		if action == "skip" {
			r.Night.BodyguardTarget = ""
			r.Night.BodyguardDone = true
		} else {
			if !r.isAliveTarget(targetID) {
				return errors.New("mục tiêu không hợp lệ")
			}
			if p.LastProtectedID != "" && p.LastProtectedID == targetID {
				return errors.New("không được bảo vệ cùng 1 người 2 đêm liên tiếp")
			}
			r.Night.BodyguardTarget = targetID
			r.Night.BodyguardDone = true
		}
		if r.Config.GMMode == GMModeAuto {
			r.advanceNightStep(now)
		}
		return nil

	case NightStepWerewolf:
		if p.Role != RoleWerewolf {
			return errors.New("không phải lượt của bạn")
		}
		if action == "skip" {
			r.Night.WolfVotes[playerID] = "skip"
		} else {
			if !r.isAliveTarget(targetID) {
				return errors.New("mục tiêu không hợp lệ")
			}
			r.Night.WolfVotes[playerID] = targetID
		}
		r.Night.WolfTarget = r.computeWolfTarget()
		if r.allAliveWolvesVoted() {
			r.Night.WolfDone = true
			if r.Config.GMMode == GMModeAuto {
				r.advanceNightStep(now)
			}
		}
		return nil

	case NightStepWitch:
		if p.Role != RoleWitch {
			return errors.New("không phải lượt của bạn")
		}
		switch action {
		case "heal":
			if p.HasUsedHeal {
				return errors.New("bạn đã dùng Bình Cứu trước đó")
			}
			if !r.witchCanSeeAttackTarget() {
				return errors.New("đêm nay không có nạn nhân nào để cứu")
			}
			if !r.Config.HouseRules.WitchAllowTwoPotionsPerNight && r.Night.WitchPoisonID != "" {
				return errors.New("luật nhóm chỉ cho phép dùng tối đa 1 bình mỗi đêm")
			}
			r.Night.WitchHealUsed = !r.Night.WitchHealUsed
			return nil

		case "poison":
			if p.HasUsedPoison {
				return errors.New("bạn đã dùng Bình Độc trước đó")
			}
			if !r.Config.HouseRules.WitchAllowTwoPotionsPerNight && r.Night.WitchHealUsed {
				return errors.New("luật nhóm chỉ cho phép dùng tối đa 1 bình mỗi đêm")
			}
			if !r.isAliveTarget(targetID) {
				return errors.New("mục tiêu đầu độc không hợp lệ")
			}
			if r.Night.WitchPoisonID == targetID {
				r.Night.WitchPoisonID = ""
			} else {
				r.Night.WitchPoisonID = targetID
			}
			return nil

		case "done", "skip":
			r.Night.WitchDone = true
			if r.Config.GMMode == GMModeAuto {
				r.advanceNightStep(now)
			}
			return nil
		default:
			return errors.New("hành động Phù thủy không hợp lệ")
		}

	case NightStepSeer:
		if p.Role != RoleSeer {
			return errors.New("không phải lượt của bạn")
		}
		if action == "done" {
			r.Night.SeerDone = true
			if r.Config.GMMode == GMModeAuto {
				r.advanceNightStep(now)
			}
			return nil
		}
		if action == "skip" {
			r.Night.SeerTarget = ""
			r.Night.SeerDone = true
			if r.Config.GMMode == GMModeAuto {
				r.advanceNightStep(now)
			}
			return nil
		}
		if r.Night.SeerTarget != "" {
			return errors.New("bạn đã soi đêm nay rồi")
		}
		if !r.isAliveTarget(targetID) || targetID == playerID {
			return errors.New("mục tiêu soi không hợp lệ")
		}
		target := r.Players[targetID]
		r.Night.SeerTarget = targetID
		r.Night.SeerResultName = target.Name
		if target.Role == RoleWerewolf {
			r.Night.SeerResultTeam = "wolf"
		} else {
			r.Night.SeerResultTeam = "village"
		}
		r.Night.SeerDone = true
		r.addLog("Tiên tri", fmt.Sprintf("%s soi %s → %s", p.Name, target.Name, teamLabel(r.Night.SeerResultTeam)))
		if r.Config.GMMode == GMModeAuto {
			r.setTimer(6*time.Second, now)
		}
		return nil
	}

	return errors.New("bước đêm không hợp lệ")
}

// SubmitHunterShot xử lý phát bắn kéo theo của Thợ săn khi chết.
func (r *Room) SubmitHunterShot(playerID, targetID string, now time.Time) error {
	if r.Phase != PhaseHunterShot {
		return errors.New("hiện không phải lượt Thợ săn")
	}
	if playerID != r.PendingHunterID {
		return errors.New("chỉ Thợ săn vừa chết mới được bắn")
	}

	hunter := r.Players[playerID]
	r.PendingHunterID = ""

	if targetID != "" && targetID != "skip" {
		if !r.isAliveTarget(targetID) {
			return errors.New("mục tiêu bắn không hợp lệ")
		}
		victim := r.Players[targetID]
		victim.Alive = false
		victim.DeathCause = DeathHunter
		victim.DeathNight = r.DayNumber
		r.addLog("Thợ săn", fmt.Sprintf("%s bắn kéo theo %s", hunter.Name, victim.Name))
		r.Announcement = Announcement{
			Title:   "🏹 Phát súng của Thợ săn",
			Summary: fmt.Sprintf("%s đã kéo theo %s!", hunter.Name, victim.Name),
			Deaths:  []string{r.formatDeathLabel(victim)},
		}
	} else {
		r.addLog("Thợ săn", fmt.Sprintf("%s chọn không bắn ai", hunter.Name))
		r.Announcement = Announcement{
			Title:   "🏹 Phát súng của Thợ săn",
			Summary: fmt.Sprintf("%s chọn giữ lại viên đạn.", hunter.Name),
		}
	}

	if r.checkAndSetWinner() {
		r.Phase = PhaseGameOver
		r.NightStep = NightStepNone
		r.clearTimer()
		return nil
	}

	if r.PendingHunterAfter == PhaseNight {
		r.DayNumber++
		r.beginNight(now)
	} else {
		r.beginDayDiscuss(now)
	}
	return nil
}

// SubmitDayVote xử lý bỏ phiếu treo cổ công khai ban ngày.
func (r *Room) SubmitDayVote(playerID, targetID string, now time.Time) error {
	if r.Phase != PhaseDayVote {
		return errors.New("hiện không phải pha bỏ phiếu")
	}
	p, ok := r.Players[playerID]
	if !ok || !p.InGame || !p.Alive {
		return errors.New("chỉ người còn sống mới được bỏ phiếu")
	}
	if targetID != "skip" && !r.isAliveTarget(targetID) {
		return errors.New("mục tiêu bỏ phiếu không hợp lệ")
	}

	r.DayVotes[playerID] = targetID

	if r.Config.GMMode == GMModeAuto && r.allAliveVoted() {
		r.resolveDayVote(now)
	}
	return nil
}

// AdvancePhase cho phép Host (hoặc Human-GM) chủ động chuyển sang bước tiếp theo.
func (r *Room) AdvancePhase(now time.Time) {
	switch r.Phase {
	case PhaseRoleReveal:
		r.beginNight(now)
	case PhaseNight:
		r.advanceNightStep(now)
	case PhaseMorning:
		if r.PendingHunterID != "" {
			r.Phase = PhaseHunterShot
			r.setTimer(durHunterShot, now)
		} else if r.checkAndSetWinner() {
			r.Phase = PhaseGameOver
			r.clearTimer()
		} else {
			r.beginDayDiscuss(now)
		}
	case PhaseHunterShot:
		if r.PendingHunterID != "" {
			_ = r.SubmitHunterShot(r.PendingHunterID, "skip", now)
		}
	case PhaseDayDiscuss:
		r.beginDayVote(now)
	case PhaseDayVote:
		r.resolveDayVote(now)
	case PhaseVoteResult:
		if r.PendingHunterID != "" {
			r.Phase = PhaseHunterShot
			r.setTimer(durHunterShot, now)
		} else if r.checkAndSetWinner() {
			r.Phase = PhaseGameOver
			r.clearTimer()
		} else {
			r.DayNumber++
			r.beginNight(now)
		}
	}
}

// AddDiscussTime cộng thêm giây cho pha thảo luận ban ngày.
func (r *Room) AddDiscussTime(seconds int, now time.Time) {
	if r.Phase != PhaseDayDiscuss {
		return
	}
	if r.Paused {
		r.PausedRemainSec += seconds
		return
	}
	if r.PhaseEndsAt.Before(now) {
		r.PhaseEndsAt = now.Add(time.Duration(seconds) * time.Second)
	} else {
		r.PhaseEndsAt = r.PhaseEndsAt.Add(time.Duration(seconds) * time.Second)
	}
}

// TogglePause bật/tắt tạm dừng đồng hồ đếm ngược.
func (r *Room) TogglePause(now time.Time) {
	if r.Phase == PhaseLobby || r.Phase == PhaseGameOver {
		return
	}
	if !r.Paused {
		r.PausedRemainSec = r.remainingSeconds(now)
		r.Paused = true
	} else {
		r.Paused = false
		r.PhaseEndsAt = now.Add(time.Duration(r.PausedRemainSec) * time.Second)
	}
}

// ReturnToLobby đưa cả phòng quay lại sảnh chờ để chơi ván mới (giữ nguyên người chơi).
func (r *Room) ReturnToLobby() {
	r.Phase = PhaseLobby
	r.NightStep = NightStepNone
	r.DayNumber = 0
	r.Night = newNightState()
	r.LastNightDeaths = nil
	r.DayVotes = make(map[string]string)
	r.PendingHunterID = ""
	r.PendingHunterAfter = ""
	r.Winner = ""
	r.WinnerText = ""
	r.Announcement = Announcement{}
	r.Paused = false
	r.PausedRemainSec = 0
	r.clearTimer()

	for _, p := range r.Players {
		p.InGame = false
		p.Role = ""
		p.Alive = false
		p.DeathCause = DeathNone
		p.DeathNight = 0
		p.SeenRole = false
		p.HasUsedHeal = false
		p.HasUsedPoison = false
		p.LastProtectedID = ""
		p.NightAck = false
		p.Ready = false
	}
}

// CheckTick được gọi mỗi giây từ Hub; trả về true nếu state vừa chuyển pha.
func (r *Room) CheckTick(now time.Time) bool {
	if r.Config.GMMode != GMModeAuto {
		return false
	}
	if r.Paused || r.Phase == PhaseLobby || r.Phase == PhaseGameOver {
		return false
	}
	if r.PhaseEndsAt.IsZero() || now.Before(r.PhaseEndsAt) {
		return false
	}
	r.AdvancePhase(now)
	return true
}

func (r *Room) beginNight(now time.Time) {
	r.Phase = PhaseNight
	r.Night = newNightState()
	r.resetNightAck()
	r.NightStep = r.nextAvailableNightStep(NightStepNone)
	if r.NightStep == NightStepNone {
		r.resolveNight(now)
		return
	}
	r.setTimer(durNightStep, now)
}

func (r *Room) advanceNightStep(now time.Time) {
	if r.NightStep == NightStepWerewolf {
		r.Night.WolfTarget = r.computeWolfTarget()
	}
	r.resetNightAck()
	next := r.nextAvailableNightStep(r.NightStep)
	if next == NightStepNone {
		r.resolveNight(now)
		return
	}
	r.NightStep = next
	r.setTimer(durNightStep, now)
}

func (r *Room) nextAvailableNightStep(after NightStep) NightStep {
	order := []NightStep{NightStepBodyguard, NightStepWerewolf, NightStepWitch, NightStepSeer}
	startIdx := 0
	if after != NightStepNone {
		startIdx = len(order)
		for i, s := range order {
			if s == after {
				startIdx = i + 1
				break
			}
		}
	}
	for i := startIdx; i < len(order); i++ {
		step := order[i]
		if r.hasActorForStep(step) {
			return step
		}
	}
	return NightStepNone
}

func (r *Room) hasActorForStep(step NightStep) bool {
	switch step {
	case NightStepBodyguard:
		return r.hasAliveRole(RoleBodyguard)
	case NightStepWerewolf:
		return r.hasAliveRole(RoleWerewolf)
	case NightStepWitch:
		for _, p := range r.Players {
			if p.InGame && p.Alive && p.Role == RoleWitch {
				if !p.HasUsedHeal || !p.HasUsedPoison {
					return true
				}
			}
		}
		return false
	case NightStepSeer:
		return r.hasAliveRole(RoleSeer)
	}
	return false
}

func (r *Room) resolveNight(now time.Time) {
	r.NightStep = NightStepNone

	if r.Night.BodyguardTarget != "" {
		for _, p := range r.Players {
			if p.InGame && p.Alive && p.Role == RoleBodyguard {
				p.LastProtectedID = r.Night.BodyguardTarget
			}
		}
		r.addLog("Bảo vệ", fmt.Sprintf("Bảo vệ đã che chắn cho %s.", r.playerName(r.Night.BodyguardTarget)))
	}

	if r.Night.WolfTarget != "" {
		r.addLog("Ma Sói", fmt.Sprintf("Ma Sói chọn cắn %s.", r.playerName(r.Night.WolfTarget)))
	} else {
		r.addLog("Ma Sói", "Ma Sói không cắn ai đêm nay.")
	}

	protected := r.Night.WolfTarget != "" && r.Night.WolfTarget == r.Night.BodyguardTarget
	healed := false
	if r.Night.WitchHealUsed {
		for _, p := range r.Players {
			if p.InGame && p.Alive && p.Role == RoleWitch {
				p.HasUsedHeal = true
			}
		}
		if r.Night.WolfTarget != "" {
			healed = true
			r.addLog("Phù thủy", fmt.Sprintf("Phù thủy dùng Bình Cứu cho %s.", r.playerName(r.Night.WolfTarget)))
		}
	}

	poisonedID := r.Night.WitchPoisonID
	if poisonedID != "" {
		for _, p := range r.Players {
			if p.InGame && p.Alive && p.Role == RoleWitch {
				p.HasUsedPoison = true
			}
		}
		r.addLog("Phù thủy", fmt.Sprintf("Phù thủy dùng Bình Độc lên %s.", r.playerName(poisonedID)))
	}

	deathCauseByID := make(map[string]DeathCause)
	if r.Night.WolfTarget != "" && !protected && !healed {
		deathCauseByID[r.Night.WolfTarget] = DeathWolf
	}
	if poisonedID != "" {
		deathCauseByID[poisonedID] = DeathPoison
	}

	r.LastNightDeaths = make([]string, 0, len(deathCauseByID))
	deathLabels := make([]string, 0, len(deathCauseByID))
	r.PendingHunterID = ""

	for _, id := range r.Order {
		cause, died := deathCauseByID[id]
		if !died {
			continue
		}
		p := r.Players[id]
		if !p.Alive {
			continue
		}
		p.Alive = false
		p.DeathCause = cause
		p.DeathNight = r.DayNumber
		r.LastNightDeaths = append(r.LastNightDeaths, id)
		deathLabels = append(deathLabels, r.formatDeathLabel(p))

		if p.Role == RoleHunter && cause != DeathPoison {
			r.PendingHunterID = p.ID
			r.PendingHunterAfter = PhaseDayDiscuss
		}
	}

	if len(deathLabels) == 0 {
		r.Announcement = Announcement{
			Title:   fmt.Sprintf("☀️ Sáng ngày %d", r.DayNumber),
			Summary: "Đêm qua là một đêm bình yên, không ai bị loại!",
		}
		r.addLog("Sáng", "Đêm bình yên, không ai chết.")
	} else {
		r.Announcement = Announcement{
			Title:   fmt.Sprintf("☀️ Sáng ngày %d", r.DayNumber),
			Summary: fmt.Sprintf("Đêm qua có %d người bị loại: %s.", len(deathLabels), strings.Join(deathLabels, ", ")),
			Deaths:  deathLabels,
		}
		r.addLog("Sáng", r.Announcement.Summary)
	}

	r.Phase = PhaseMorning
	r.setTimer(durMorning, now)
}

func (r *Room) beginDayDiscuss(now time.Time) {
	r.Phase = PhaseDayDiscuss
	r.NightStep = NightStepNone
	r.DayVotes = make(map[string]string)
	r.setTimer(durDayDiscuss, now)
}

func (r *Room) beginDayVote(now time.Time) {
	r.Phase = PhaseDayVote
	r.DayVotes = make(map[string]string)
	r.setTimer(durDayVote, now)
}

func (r *Room) resolveDayVote(now time.Time) {
	counts := make(map[string]int)
	skipCount := 0
	for voterID, targetID := range r.DayVotes {
		voter, ok := r.Players[voterID]
		if !ok || !voter.InGame || !voter.Alive {
			continue
		}
		if targetID == "skip" {
			skipCount++
			continue
		}
		if r.isAliveTarget(targetID) {
			counts[targetID]++
		}
	}

	maxVotes := 0
	leaders := make([]string, 0)
	for id, c := range counts {
		if c > maxVotes {
			maxVotes = c
			leaders = []string{id}
		} else if c == maxVotes && c > 0 {
			leaders = append(leaders, id)
		}
	}

	r.PendingHunterID = ""
	if maxVotes == 0 || skipCount >= maxVotes || len(leaders) != 1 {
		r.Announcement = Announcement{
			Title:   "⚖️ Kết quả bỏ phiếu",
			Summary: "Hòa phiếu hoặc đa số bỏ qua — hôm nay không ai bị treo cổ!",
		}
		r.addLog("Bỏ phiếu", "Không ai bị treo cổ (hòa phiếu / bỏ qua).")
	} else {
		lynched := r.Players[leaders[0]]
		lynched.Alive = false
		lynched.DeathCause = DeathLynch
		lynched.DeathNight = r.DayNumber
		label := r.formatDeathLabel(lynched)
		r.Announcement = Announcement{
			Title:   "⚖️ Kết quả bỏ phiếu",
			Summary: fmt.Sprintf("Làng đã quyết định treo cổ %s (%d phiếu).", label, maxVotes),
			Deaths:  []string{label},
		}
		r.addLog("Bỏ phiếu", r.Announcement.Summary)

		if lynched.Role == RoleHunter {
			r.PendingHunterID = lynched.ID
			r.PendingHunterAfter = PhaseNight
		}
	}

	r.Phase = PhaseVoteResult
	r.setTimer(durVoteResult, now)
}

func (r *Room) checkAndSetWinner() bool {
	wolves := 0
	village := 0
	for _, p := range r.Players {
		if !p.InGame || !p.Alive {
			continue
		}
		if p.Role == RoleWerewolf {
			wolves++
		} else {
			village++
		}
	}
	if wolves == 0 {
		r.Winner = "village"
		r.WinnerText = "Phe Dân làng chiến thắng! Toàn bộ Ma Sói đã bị loại."
		r.addLog("Kết thúc", r.WinnerText)
		return true
	}
	if wolves >= village {
		r.Winner = "wolf"
		r.WinnerText = "Phe Ma Sói chiến thắng! Số Sói đã áp đảo Dân làng."
		r.addLog("Kết thúc", r.WinnerText)
		return true
	}
	return false
}

func (r *Room) witchCanSeeAttackTarget() bool {
	if r.Night.WolfTarget == "" {
		return false
	}
	if !r.Config.HouseRules.WitchSeesProtectedTarget && r.Night.WolfTarget == r.Night.BodyguardTarget {
		return false
	}
	return true
}

func (r *Room) formatDeathLabel(p *Player) string {
	if r.Config.HouseRules.RevealRoleOnDeath {
		ri := RoleInfo(p.Role)
		return fmt.Sprintf("%s (%s %s)", p.Name, ri.Icon, ri.Name)
	}
	return p.Name
}

func (r *Room) computeWolfTarget() string {
	counts := make(map[string]int)
	lastValid := ""
	for _, id := range r.Order {
		p := r.Players[id]
		if !p.InGame || !p.Alive || p.Role != RoleWerewolf {
			continue
		}
		vote := r.Night.WolfVotes[id]
		if vote != "" && vote != "skip" && r.isAliveTarget(vote) {
			counts[vote]++
			lastValid = vote
		}
	}
	best := ""
	bestCount := 0
	for target, c := range counts {
		if c > bestCount {
			bestCount = c
			best = target
		}
	}
	if best == "" {
		return lastValid
	}
	return best
}

func (r *Room) allRolesSeen() bool {
	for _, p := range r.Players {
		if p.InGame && !p.SeenRole {
			return false
		}
	}
	return true
}

func (r *Room) allAliveWolvesVoted() bool {
	for _, p := range r.Players {
		if p.InGame && p.Alive && p.Role == RoleWerewolf {
			if r.Night.WolfVotes[p.ID] == "" {
				return false
			}
		}
	}
	return true
}

func (r *Room) allAliveVoted() bool {
	for _, p := range r.Players {
		if p.InGame && p.Alive {
			if r.DayVotes[p.ID] == "" {
				return false
			}
		}
	}
	return true
}

func (r *Room) hasAliveRole(role Role) bool {
	for _, p := range r.Players {
		if p.InGame && p.Alive && p.Role == role {
			return true
		}
	}
	return false
}

func (r *Room) isAliveTarget(id string) bool {
	p, ok := r.Players[id]
	return ok && p.InGame && p.Alive
}

func (r *Room) resetNightAck() {
	for _, p := range r.Players {
		p.NightAck = false
	}
}

func (r *Room) setTimer(dur time.Duration, now time.Time) {
	r.Paused = false
	r.PausedRemainSec = 0
	r.PhaseEndsAt = now.Add(dur)
}

func (r *Room) clearTimer() {
	r.PhaseEndsAt = time.Time{}
	r.Paused = false
	r.PausedRemainSec = 0
}

func teamLabel(team string) string {
	if team == "wolf" {
		return "Phe Sói 🐺"
	}
	return "Phe Dân 🏡"
}

func shuffleRoles(deck []Role) {
	for i := len(deck) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			continue
		}
		j := int(n.Int64())
		deck[i], deck[j] = deck[j], deck[i]
	}
}
