package app

import (
	"image"
	"strings"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/ui/renderer"
)

// Card at y 100..212; an unlocked die straddles its top edge (88..112),
// a locked die sits at its center (144..168). The two rects don't overlap.
func lockClickFixture() ([]renderer.HitRegion, model.CombatModel) {
	regions := []renderer.HitRegion{
		{Rect: image.Rect(0, 100, 80, 212), Type: "unit", UnitID: "p1", DieIndex: -1},
		{Rect: image.Rect(28, 88, 52, 112), Type: "die", UnitID: "p1", DieIndex: 0},
		{Rect: image.Rect(200, 100, 280, 212), Type: "unit", UnitID: "e1", DieIndex: -1},
	}
	combat := model.CombatModel{
		PlayerUnits:   []entity.Unit{{ID: "p1"}},
		EnemyUnits:    []entity.Unit{{ID: "e1"}},
		ActivatedDice: map[string]bool{},
	}
	return regions, combat
}

func TestLockToggleTargetDieRegion(t *testing.T) {
	regions, combat := lockClickFixture()
	id, ok := lockToggleTarget(regions, image.Pt(40, 90), combat)
	if !ok || id != "p1" {
		t.Fatalf("got %q,%v; want p1,true", id, ok)
	}
}

// Where a locked die sits (card center) must stay clickable after the die
// has moved out to the top edge, and vice versa.
func TestLockToggleTargetCardBody(t *testing.T) {
	regions, combat := lockClickFixture()
	id, ok := lockToggleTarget(regions, image.Pt(40, 156), combat)
	if !ok || id != "p1" {
		t.Fatalf("got %q,%v; want p1,true", id, ok)
	}
}

func TestLockToggleTargetIgnoresEnemyCard(t *testing.T) {
	regions, combat := lockClickFixture()
	if id, ok := lockToggleTarget(regions, image.Pt(240, 156), combat); ok {
		t.Fatalf("got %q; want no target", id)
	}
}

func TestLockToggleTargetIgnoresActivated(t *testing.T) {
	regions, combat := lockClickFixture()
	combat.ActivatedDice["p1"] = true
	if id, ok := lockToggleTarget(regions, image.Pt(40, 156), combat); ok {
		t.Fatalf("got %q; want no target", id)
	}
}

// The undo line shows the roll pool (rolls available / pool size), never
// the number of assignments made.
// The target line names no backquote: it only reaches a commander, never a target (spec E Q1).
func TestActivationHintUndoShowsRollCounter(t *testing.T) {
	combat := model.CombatModel{
		RerollsRemaining: 0,
		InitialRerolls:   2,
		UndoStack:        make([]model.UndoSnapshot, 4), // 3 assignments made
	}
	got := activationHint(combat)
	want := "LClick or 1-5/` to select\nLClick or 1-5 to target\nBKSP - Undo (0/2 rolls)\nENTER - End turn"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestActivationHintSelectedShowsCancel(t *testing.T) {
	combat := model.CombatModel{
		InitialRerolls: 2,
		UndoStack:      make([]model.UndoSnapshot, 3),
		SelectedUnitID: "a",
	}
	got := activationHint(combat)
	if !strings.Contains(got, "BKSP - Cancel") || strings.Contains(got, "Undo") {
		t.Fatalf("got\n%s\nwant a BKSP - Cancel line and no Undo line", got)
	}
	if !strings.Contains(got, "LShift - Target other side") {
		t.Fatalf("got\n%s\nwant an LShift line while a die is selected", got)
	}
}

func TestCombatHint_RollingNamesKeys(t *testing.T) {
	combat := keyCombat(true)
	combat.DicePhase = model.DicePhasePlayerCommand
	combat.RerollsRemaining = 1
	combat.InitialRerolls = 2
	got := combatHint(combat)
	want := "LClick die or 1-5/` to lock/unlock\nR - Reroll unlocked (1/2)\nENTER - Done Rolling"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestCombatHint_EmptyWhileCombatEndPending(t *testing.T) {
	if got := combatHint(model.CombatModel{DicePhase: model.DicePhaseExecution}); got == "" {
		t.Error("execution hint empty without CombatEndPending")
	}
	for _, dp := range []model.DicePhase{
		model.DicePhaseExecution, model.DicePhasePreview,
		model.DicePhasePlayerCommand, model.DicePhaseRoundEnd,
	} {
		combat := model.CombatModel{DicePhase: dp, CombatEndPending: true}
		if got := combatHint(combat); got != "" {
			t.Errorf("DicePhase %v: hint = %q, want empty", dp, got)
		}
	}
}

func TestLockToggleTargetMiss(t *testing.T) {
	regions, combat := lockClickFixture()
	if id, ok := lockToggleTarget(regions, image.Pt(150, 50), combat); ok {
		t.Fatalf("got %q; want no target", id)
	}
}
