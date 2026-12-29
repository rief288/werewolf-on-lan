package game

import (
	"testing"
	"time"
)

func setupTestRoom(gm GMMode, rules HouseRules) *Room {
	r := NewRoom("TEST")
	r.Config.GMMode = gm
	r.Config.HouseRules = rules

	names := []string{"An", "Bình", "Chi", "Dũng", "Em", "Phúc"}
	for i, n := range names {
		id := "p" + string(rune('1'+i))
		r.Players[id] = &Player{
			ID:        id,
			Token:     "tok_" + id,
			Name:      n,
			Avatar:    "🐺",
			IsHost:    i == 0,
			Connected: true,
		}
		r.Order = append(r.Order, id)
	}
	r.HostID = "p1"
	return r
}

func assignRoles(r *Room, roles map[string]Role) {
	now := time.Now()
	r.DayNumber = 1
	r.Phase = PhaseNight
	r.Night = newNightState()
	r.Logs = nil
	for _, id := range r.Order {
		p := r.Players[id]
		if role, ok := roles[id]; ok {
			p.InGame = true
			p.Role = role
			p.Alive = true
			p.DeathCause = DeathNone
			p.HasUsedHeal = false
			p.HasUsedPoison = false
			p.LastProtectedID = ""
		} else {
			p.InGame = false
			p.Alive = false
			p.Role = ""
		}
	}
	r.NightStep = NightStepBodyguard
	r.setTimer(durNightStep, now)
}

func TestHouseRulesWitchAndAntiCheat(t *testing.T) {
	now := time.Now()

	rules := DefaultHouseRules()
	rules.WitchSeesProtectedTarget = false
	rules.WitchAllowTwoPotionsPerNight = false
	rules.RevealRoleOnDeath = false

	r := setupTestRoom(GMModeAuto, rules)
	assignRoles(r, map[string]Role{
		"p1": RoleBodyguard,
		"p2": RoleWerewolf,
		"p3": RoleWitch,
		"p4": RoleSeer,
		"p5": RoleHunter,
		"p6": RoleVillager,
	})

	if err := r.SubmitNightAction("p1", "target", "p6", now); err != nil {
		t.Fatalf("bodyguard failed: %v", err)
	}
	if err := r.SubmitNightAction("p2", "target", "p6", now); err != nil {
		t.Fatalf("wolf failed: %v", err)
	}
	if r.NightStep != NightStepWitch {
		t.Fatalf("expected witch step, got %s", r.NightStep)
	}

	witchSnap := r.SnapshotFor("p3", false)
	if witchSnap.Night.WitchAttackTarget != "" {
		t.Fatalf("expected protected target hidden from witch, got %s", witchSnap.Night.WitchAttackTarget)
	}

	for _, pub := range witchSnap.Players {
		if pub.ID == "p2" && pub.Role != "" {
			t.Fatalf("anti-cheat violation: witch saw wolf role %s", pub.Role)
		}
	}

	if err := r.SubmitNightAction("p3", "poison", "p5", now); err != nil {
		t.Fatalf("witch poison failed: %v", err)
	}
	if err := r.SubmitNightAction("p3", "done", "", now); err != nil {
		t.Fatalf("witch done failed: %v", err)
	}
	if err := r.SubmitNightAction("p4", "target", "p2", now); err != nil {
		t.Fatalf("seer failed: %v", err)
	}
	if r.Night.SeerResultTeam != "wolf" {
		t.Fatalf("expected seer result wolf, got %s", r.Night.SeerResultTeam)
	}
	r.AdvancePhase(now)

	if r.Phase != PhaseMorning {
		t.Fatalf("expected morning, got %s", r.Phase)
	}
	if r.Players["p6"].Alive != true {
		t.Fatalf("p6 should survive because bodyguard protected")
	}
	if r.Players["p5"].Alive != false || r.Players["p5"].DeathCause != DeathPoison {
		t.Fatalf("p5 should be dead by poison")
	}
	if r.PendingHunterID != "" {
		t.Fatalf("poisoned hunter must NOT be allowed to shoot")
	}

	morningSnap := r.SnapshotFor("p6", false)
	for _, pub := range morningSnap.Players {
		if pub.ID == "p5" && pub.Role != "" {
			t.Fatalf("role should remain hidden on death when RevealRoleOnDeath=false")
		}
	}
}

func TestWitchTwoPotionsAndRevealOnDeath(t *testing.T) {
	now := time.Now()
	rules := DefaultHouseRules()
	rules.WitchSeesProtectedTarget = true
	rules.WitchAllowTwoPotionsPerNight = true
	rules.RevealRoleOnDeath = true

	r := setupTestRoom(GMModeHuman, rules)
	assignRoles(r, map[string]Role{
		"p2": RoleWerewolf,
		"p3": RoleWitch,
		"p4": RoleSeer,
		"p5": RoleHunter,
		"p6": RoleVillager,
	})
	r.NightStep = NightStepWerewolf

	if err := r.SubmitNightAction("p2", "target", "p6", now); err != nil {
		t.Fatalf("wolf failed: %v", err)
	}
	r.AdvancePhase(now)

	if err := r.SubmitNightAction("p3", "heal", "", now); err != nil {
		t.Fatalf("witch heal failed: %v", err)
	}
	if err := r.SubmitNightAction("p3", "poison", "p2", now); err != nil {
		t.Fatalf("witch should be allowed second potion when rule enabled: %v", err)
	}
	r.AdvancePhase(now)
	r.AdvancePhase(now)

	if r.Players["p6"].Alive != true {
		t.Fatalf("p6 should live after witch heal")
	}
	if r.Players["p2"].Alive != false {
		t.Fatalf("p2 should die by witch poison")
	}

	snap := r.SnapshotFor("p6", false)
	foundRevealed := false
	for _, pub := range snap.Players {
		if pub.ID == "p2" && pub.Role == RoleWerewolf {
			foundRevealed = true
		}
	}
	if !foundRevealed {
		t.Fatalf("expected p2 role revealed on death when RevealRoleOnDeath=true")
	}

	r.AdvancePhase(now)
	if r.Phase != PhaseGameOver || r.Winner != "village" {
		t.Fatalf("expected village win game_over, got phase=%s winner=%s", r.Phase, r.Winner)
	}
}

func TestHunterShootsWhenKilledByWolf(t *testing.T) {
	now := time.Now()
	r := setupTestRoom(GMModeAuto, DefaultHouseRules())
	assignRoles(r, map[string]Role{
		"p1": RoleVillager,
		"p2": RoleWerewolf,
		"p3": RoleHunter,
		"p4": RoleVillager,
	})
	r.NightStep = NightStepWerewolf

	if err := r.SubmitNightAction("p2", "target", "p3", now); err != nil {
		t.Fatalf("wolf failed: %v", err)
	}
	if r.Phase != PhaseMorning {
		t.Fatalf("expected morning after wolf kill, got %s", r.Phase)
	}
	if r.PendingHunterID != "p3" {
		t.Fatalf("expected pending hunter p3, got %s", r.PendingHunterID)
	}
	r.AdvancePhase(now)
	if r.Phase != PhaseHunterShot {
		t.Fatalf("expected hunter_shot phase, got %s", r.Phase)
	}
	if err := r.SubmitHunterShot("p3", "p2", now); err != nil {
		t.Fatalf("hunter shot failed: %v", err)
	}
	if r.Phase != PhaseGameOver || r.Winner != "village" {
		t.Fatalf("hunter shooting last wolf should win for village, got phase=%s winner=%s", r.Phase, r.Winner)
	}
}
