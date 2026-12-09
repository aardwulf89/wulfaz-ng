package app

import (
	"image"
	"strings"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/ui/renderer"
)

// Panel at y 100..212; an unlocked die sits outside it, a locked die at its
// center (144..168). The two die rects don't overlap.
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

// Where a locked die sits (panel center) must stay clickable after the die
// has moved out of the panel, and vice versa.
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
	want := "LClick unit or 1-5/` to select\nLClick unit or 1-5 to target\nBKSP - Undo (0/2 rolls)\nENTER - End turn"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestActivationHintRerollsShowUnlock(t *testing.T) {
	combat := model.CombatModel{
		RerollsRemaining: 1,
		InitialRerolls:   2,
		UndoStack:        make([]model.UndoSnapshot, 1),
	}
	if got := activationHint(combat); !strings.Contains(got, "RClick unit to unlock") {
		t.Fatalf("got\n%s\nwant an RClick unit to unlock line", got)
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
	got := combatHint(combat, 0)
	want := "LClick unit or 1-5/` to lock/unlock\nR - Reroll unlocked (1/2)\nENTER - Done Rolling"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestCombatHint_EmptyOnceResolved(t *testing.T) {
	if got := combatHint(model.CombatModel{Phase: model.CombatActive, DicePhase: model.DicePhaseExecution}, 0); got == "" {
		t.Error("execution hint empty in an active combat")
	}
	for _, dp := range []model.DicePhase{
		model.DicePhaseExecution, model.DicePhasePreview,
		model.DicePhasePlayerCommand, model.DicePhaseRoundEnd,
	} {
		combat := model.CombatModel{Phase: model.CombatResolved, DicePhase: dp}
		if got := combatHint(combat, 0); got != "" {
			t.Errorf("DicePhase %v: hint = %q, want empty", dp, got)
		}
	}
}

func TestCombatHint_RoundEndWaitsForSchedule(t *testing.T) {
	entry := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 1e9}
	c := model.CombatModel{Phase: model.CombatActive, DicePhase: model.DicePhaseRoundEnd, Schedule: []model.ScheduledAction{entry}}
	if got := combatHint(c, entry.End()-1); got != "" {
		t.Errorf("hint %q while the schedule plays, want empty", got)
	}
	if got := combatHint(c, entry.End()); got == "" {
		t.Error("no hint once the schedule played")
	}
}

func TestLockToggleTargetMiss(t *testing.T) {
	regions, combat := lockClickFixture()
	if id, ok := lockToggleTarget(regions, image.Pt(150, 50), combat); ok {
		t.Fatalf("got %q; want no target", id)
	}
}

// activationFixture: keyCombat(false) (player [pcmd, a, b], enemy [ecmd, e1,
// e2]; a damage, b heal, pcmd damage; all locked) with every box drawn.
// Row i spans y 120i..120i+112; player boxes x 0..80 with the locked die at
// the panel center (x 28..52, y +44..+68); enemy boxes x 200..280.
func activationFixture() ([]renderer.HitRegion, model.CombatModel) {
	combat := keyCombat(false)
	var regions []renderer.HitRegion
	for i, u := range combat.PlayerUnits {
		y := 120 * i
		regions = append(regions,
			renderer.HitRegion{Rect: image.Rect(0, y, 80, y+112), Type: "unit", UnitID: u.ID, DieIndex: -1},
			renderer.HitRegion{Rect: image.Rect(28, y+44, 52, y+68), Type: "die", UnitID: u.ID, DieIndex: 0},
		)
	}
	for i, u := range combat.EnemyUnits {
		y := 120 * i
		regions = append(regions,
			renderer.HitRegion{Rect: image.Rect(200, y, 280, y+112), Type: "unit", UnitID: u.ID, DieIndex: -1})
	}
	return regions, combat
}

func panelPt(row int) image.Point { return image.Pt(40, 120*row+20) } // player box, off the die
func diePt(row int) image.Point   { return image.Pt(40, 120*row+56) } // player locked die
func enemyPt(row int) image.Point { return image.Pt(240, 120*row+20) }

func TestActivationClick_NothingSelectedPanelSelects(t *testing.T) {
	regions, combat := activationFixture()
	msg, ok := activationClick(regions, panelPt(1), combat, testNow)
	assertMsg(t, msg, ok, model.DieSelected{UnitID: "a"})
}

func TestActivationClick_NothingSelectedDieSelects(t *testing.T) {
	regions, combat := activationFixture()
	msg, ok := activationClick(regions, diePt(1), combat, testNow)
	assertMsg(t, msg, ok, model.DieSelected{UnitID: "a"})
}

func TestActivationClick_NothingSelectedIgnoresActivated(t *testing.T) {
	regions, combat := activationFixture()
	combat.ActivatedDice["a"] = true
	msg, ok := activationClick(regions, panelPt(1), combat, testNow)
	assertNoMsg(t, msg, ok)
}

// Q1: the die rect inside a friendly box targets too; it no longer re-selects.
func TestActivationClick_HealTargetsFriendlyOnItsDie(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "b"
	msg, ok := activationClick(regions, diePt(1), combat, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "b", TargetUnitID: "a", Timestamp: testNow})
}

func TestActivationClick_HealTargetsSelf(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "b"
	msg, ok := activationClick(regions, panelPt(2), combat, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "b", TargetUnitID: "b", Timestamp: testNow})
}

// A unit whose own dice are spent can still receive a shield or heal.
func TestActivationClick_HealTargetsActivatedFriendly(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "b"
	combat.ActivatedDice["a"] = true
	msg, ok := activationClick(regions, panelPt(1), combat, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "b", TargetUnitID: "a", Timestamp: testNow})
}

// Q2: a friendly box the selected die can't target switches the selection.
func TestActivationClick_DamageSelectedFriendlySwitches(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "a"
	msg, ok := activationClick(regions, panelPt(2), combat, testNow)
	assertMsg(t, msg, ok, model.DieSelected{UnitID: "b"})
}

// Commanders are never targets (spec E Q1), so a heal die switches to one.
func TestActivationClick_HealSelectedCommanderSwitches(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "b"
	msg, ok := activationClick(regions, panelPt(0), combat, testNow)
	assertMsg(t, msg, ok, model.DieSelected{UnitID: "pcmd"})
}

// Q3: the selected unit's own box deselects when it can't target itself.
func TestActivationClick_DamageSelectedOwnBoxDeselects(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "a"
	msg, ok := activationClick(regions, diePt(1), combat, testNow)
	assertMsg(t, msg, ok, model.DieDeselected{})
}

func TestActivationClick_CommanderOwnBoxDeselects(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "pcmd"
	msg, ok := activationClick(regions, panelPt(0), combat, testNow)
	assertMsg(t, msg, ok, model.DieDeselected{})
}

// A unit dead in the model but still drawn is neither a target nor selectable.
func TestActivationClick_DeadFriendlyIgnored(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "b"
	combat.PlayerUnits[1] = dead("a")
	msg, ok := activationClick(regions, panelPt(1), combat, testNow)
	assertNoMsg(t, msg, ok)
}

func TestActivationClick_UnselectableFriendlyKeepsSelection(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "a"
	combat.ActivatedDice["b"] = true
	msg, ok := activationClick(regions, panelPt(2), combat, testNow)
	assertNoMsg(t, msg, ok)
}

func TestActivationClick_UnselectableFriendlyDeselectsWhenSpent(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "a"
	combat.RolledDice["a"] = fired(rolled(true, entity.DieDamage), 0)
	combat.ActivatedDice["b"] = true
	msg, ok := activationClick(regions, panelPt(2), combat, testNow)
	assertMsg(t, msg, ok, model.DieDeselected{})
}

func TestActivationClick_DamageTargetsEnemy(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "a"
	msg, ok := activationClick(regions, enemyPt(1), combat, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "a", TargetUnitID: "e1", Timestamp: testNow})
}

func TestActivationClick_EmptySpaceKeepsUnfiredSelection(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "a"
	msg, ok := activationClick(regions, image.Pt(150, 50), combat, testNow)
	assertNoMsg(t, msg, ok)
}

// An all-blank unit has nothing to use; Update's DieSelected doesn't check, so
// this guard is the only one.
func TestActivationClick_NothingSelectedIgnoresAllBlank(t *testing.T) {
	regions, combat := activationFixture()
	combat.RolledDice["a"] = rolled(true, entity.DieBlank)
	msg, ok := activationClick(regions, panelPt(1), combat, testNow)
	assertNoMsg(t, msg, ok)
}

func TestActivationClick_ShieldTargetsFriendly(t *testing.T) {
	regions, combat := activationFixture()
	combat.RolledDice["b"] = rolled(true, entity.DieShield)
	combat.SelectedUnitID = "b"
	msg, ok := activationClick(regions, panelPt(1), combat, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "b", TargetUnitID: "a", Timestamp: testNow})
}

// A heal-only selection can't reach an enemy; the click is empty space.
func TestActivationClick_HealSelectedEnemyIgnored(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "b"
	msg, ok := activationClick(regions, enemyPt(1), combat, testNow)
	assertNoMsg(t, msg, ok)
}

func TestActivationClick_EmptySpaceDeselectsDicelessSelection(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "a"
	delete(combat.RolledDice, "a")
	msg, ok := activationClick(regions, image.Pt(150, 50), combat, testNow)
	assertMsg(t, msg, ok, model.DieDeselected{})
}

// unlockFixture: activationFixture with a reroll left.
func unlockFixture() ([]renderer.HitRegion, model.CombatModel) {
	regions, combat := activationFixture()
	combat.RerollsRemaining = 1
	return regions, combat
}

func TestRightClickAction_SelectionCancelsFirst(t *testing.T) {
	regions, combat := unlockFixture()
	combat.SelectedUnitID = "b"
	msg, ok := rightClickAction(regions, panelPt(1), combat)
	assertMsg(t, msg, ok, model.DieDeselected{})
}

// Q4: the whole box unlocks, not just the die.
func TestRightClickAction_PanelUnlocks(t *testing.T) {
	regions, combat := unlockFixture()
	msg, ok := rightClickAction(regions, panelPt(1), combat)
	assertMsg(t, msg, ok, model.DieUnlocked{UnitID: "a"})
}

func TestRightClickAction_DieUnlocks(t *testing.T) {
	regions, combat := unlockFixture()
	msg, ok := rightClickAction(regions, diePt(1), combat)
	assertMsg(t, msg, ok, model.DieUnlocked{UnitID: "a"})
}

func TestRightClickAction_NoRerollsNoUnlock(t *testing.T) {
	regions, combat := unlockFixture()
	combat.RerollsRemaining = 0
	msg, ok := rightClickAction(regions, panelPt(1), combat)
	assertNoMsg(t, msg, ok)
}

func TestRightClickAction_ActivatedNoUnlock(t *testing.T) {
	regions, combat := unlockFixture()
	combat.ActivatedDice["a"] = true
	msg, ok := rightClickAction(regions, panelPt(1), combat)
	assertNoMsg(t, msg, ok)
}

func TestRightClickAction_EnemyNoUnlock(t *testing.T) {
	regions, combat := unlockFixture()
	msg, ok := rightClickAction(regions, enemyPt(1), combat)
	assertNoMsg(t, msg, ok)
}

func TestRightClickAction_RollingNoUnlock(t *testing.T) {
	regions, _ := unlockFixture()
	combat := keyCombat(true)
	combat.RerollsRemaining = 1
	msg, ok := rightClickAction(regions, panelPt(1), combat)
	assertNoMsg(t, msg, ok)
}
