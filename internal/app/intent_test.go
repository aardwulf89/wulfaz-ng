package app

import (
	"image"
	"math"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/ui/renderer"
)

func intentUnit(id string) entity.Unit {
	return entity.Unit{ID: id, Dice: []entity.Die{{}}}
}

func intentCombat() model.CombatModel {
	return model.CombatModel{
		PlayerUnits: []entity.Unit{intentUnit("A"), intentUnit("H")},
		EnemyUnits:  []entity.Unit{intentUnit("e1"), intentUnit("e2")},
		Phase:       model.CombatActive,
		Round:       1,
		DicePhase:   model.DicePhasePreview,
	}
}

func TestIntentState_LandingFade(t *testing.T) {
	const t0 = int64(1_000_000_000)
	s := newIntentState()
	combat := intentCombat()
	s.observe(1, combat, t0)

	if got := s.strengths(t0)["e1"]; got != 1 {
		t.Errorf("at landing e1 = %v, want 1", got)
	}
	if got := s.strengths(t0 + 666_666_667)["e1"]; math.Abs(float64(got)-0.5) > 0.001 {
		t.Errorf("at 2/3 s e1 = %v, want 0.5", got)
	}
	if got := s.strengths(t0 + intentFadeNanos)["e1"]; got != 0 {
		t.Errorf("at 4/3 s e1 = %v, want 0", got)
	}

	s.observe(1, combat, t0+1_000_000_000)
	if got := s.strengths(t0 + intentFadeNanos)["e1"]; got != 0 {
		t.Errorf("second observation restarted the fade: e1 = %v", got)
	}

	t1 := t0 + 5_000_000_000
	combat.Round = 2
	s.observe(1, combat, t1)
	if got := s.strengths(t1)["e1"]; got != 1 {
		t.Errorf("new round e1 = %v, want 1", got)
	}
}

// A new run restarts FightNumber at 1, so leaving combat must forget the
// (fight, round) seen; a panel close mid-combat must not.
func TestIntentState_LandingFadeAfterLeavingCombat(t *testing.T) {
	const t0, t1 = int64(1_000_000_000), int64(9_000_000_000)
	s := newIntentState()
	combat := intentCombat()
	s.observe(1, combat, t0)

	s.allOff()
	s.observe(1, combat, t0+1)
	if got := s.strengths(t0 + 1)["e1"]; got != 0 {
		t.Errorf("allOff restarted the fade in the same round: e1 = %v", got)
	}

	s.leaveCombat()
	s.observe(1, combat, t1)
	if got := s.strengths(t1)["e1"]; got != 1 {
		t.Errorf("new run fight 1 round 1: e1 = %v, want 1", got)
	}
}

func TestIntentState_LandingFadeSkipsOtherPhases(t *testing.T) {
	s := newIntentState()
	combat := intentCombat()
	combat.DicePhase = model.DicePhasePlayerCommand
	s.observe(1, combat, 10)
	if got := s.strengths(10); len(got) != 0 {
		t.Errorf("strengths = %v, want empty outside preview", got)
	}
}

func TestHoldActive(t *testing.T) {
	tests := []struct {
		name       string
		dicePhase  model.DicePhase
		phase      model.CombatPhase
		confirm    bool
		tab, press bool
		want       bool
	}{
		{"tab in command", model.DicePhasePlayerCommand, model.CombatActive, false, true, false, true},
		{"tab in command, confirm pending", model.DicePhasePlayerCommand, model.CombatActive, true, true, false, true},
		{"tab in preview", model.DicePhasePreview, model.CombatActive, false, true, false, false},
		{"button in execution", model.DicePhaseExecution, model.CombatActive, false, false, true, true},
		{"button while paused", model.DicePhaseExecution, model.CombatPaused, false, false, true, false},
		{"nothing", model.DicePhasePlayerCommand, model.CombatActive, false, false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := intentCombat()
			c.DicePhase = tt.dicePhase
			c.Phase = tt.phase
			c.EndTurnConfirmPending = tt.confirm
			if got := holdActive(c, tt.tab, tt.press); got != tt.want {
				t.Errorf("holdActive = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIntentState_Hold(t *testing.T) {
	s := newIntentState()
	c := intentCombat()
	s.observe(1, c, 0)
	before := s.strengths(0)["e1"]

	s.setHold(true, c)
	got := s.strengths(0)
	if got["A"] != 1 || got["H"] != 1 || got["e1"] != before {
		t.Errorf("hold on: %v (e1 was %v)", got, before)
	}
	s.setHold(false, c)
	got = s.strengths(0)
	if got["A"] != 0 || got["H"] != 0 {
		t.Errorf("hold off: %v", got)
	}
}

func TestIntentState_HoldReleaseClearsHeroPanels(t *testing.T) {
	s := newIntentState()
	c := intentCombat()
	s.on("A")
	s.setHold(true, c)
	s.setHold(false, c)
	if got := s.strengths(0)["A"]; got != 0 {
		t.Errorf("A = %v, want 0", got)
	}
}

func TestIntentState_OnOff(t *testing.T) {
	s := newIntentState()
	s.observe(1, intentCombat(), 0)
	s.on("e1")
	if got := s.strengths(10 * intentFadeNanos)["e1"]; got != 1 {
		t.Errorf("on: e1 = %v, want 1", got)
	}
	s.off("e1")
	if got := s.strengths(0)["e1"]; got != 0 {
		t.Errorf("off: e1 = %v, want 0", got)
	}
	s.allOff()
	if got := s.strengths(0); len(got) != 0 {
		t.Errorf("allOff: %v, want empty", got)
	}
}

func TestTargetRegionAt(t *testing.T) {
	regions := []renderer.HitRegion{
		{Rect: image.Rect(0, 0, 10, 10), Type: "unit"},
		{Rect: image.Rect(20, 20, 40, 40), Type: "target"},
	}
	if !targetRegionAt(regions, image.Pt(25, 25)) {
		t.Error("point on the target region: want true")
	}
	if targetRegionAt(regions, image.Pt(5, 5)) {
		t.Error("point on another region: want false")
	}
	if targetRegionAt(nil, image.Pt(25, 25)) {
		t.Error("no regions: want false")
	}
}

func TestIntentState_AllOffReleasesHold(t *testing.T) {
	s := newIntentState()
	combat := intentCombat()
	s.setHold(true, combat)
	s.allOff()
	s.setHold(true, combat)
	if !s.full["A"] {
		t.Error("hold did not re-trigger after allOff")
	}
}
