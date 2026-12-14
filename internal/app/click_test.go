package app

import (
	"image"
	"strings"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"

	"github.com/hajimehoshi/ebiten/v2"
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
func TestActivationHintUndoShowsRollCounter(t *testing.T) {
	combat := model.CombatModel{
		RerollsRemaining: 0,
		InitialRerolls:   2,
	}
	got := activationHint(combat, 3)
	want := "LClick unit or 1-5 to select\nLClick unit or 1-5 to target\nZ - Undo (0/2 rolls)\nENTER - End turn\nRClick unit - Info"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

// Right-click never unlocks (spec R): the hint offers info, not an unlock.
func TestActivationHint_RightClickIsInfo(t *testing.T) {
	combat := model.CombatModel{
		RerollsRemaining: 1,
		InitialRerolls:   2,
	}
	got := activationHint(combat, 0)
	if strings.Contains(got, "RClick unit to unlock") || !strings.Contains(got, "RClick unit - Info") {
		t.Fatalf("got\n%s\nwant RClick unit - Info and no unlock line", got)
	}
}

func TestActivationHintSelectedShowsCancel(t *testing.T) {
	combat := model.CombatModel{
		InitialRerolls: 2,
		SelectedUnitID: "a",
	}
	// Z undoes first, so with a selection the hint still offers the undo.
	if got := activationHint(combat, 2); !strings.Contains(got, "Z - Undo (0/2 rolls)") || strings.Contains(got, "Cancel") {
		t.Fatalf("got\n%s\nwant a Z - Undo line and no Cancel line", got)
	}
	got := activationHint(combat, 0)
	if !strings.Contains(got, "Z - Cancel") || strings.Contains(got, "BKSP") {
		t.Fatalf("got\n%s\nwant a Z - Cancel line and no BKSP", got)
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
	got := combatHint(combat, 0, 0)
	want := "LClick unit or 1-5 to lock/unlock\nR - Reroll unlocked (1/2)\nENTER - Done Rolling\nRClick unit - Info"
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestCombatHint_EmptyOnceResolved(t *testing.T) {
	if got := combatHint(model.CombatModel{Phase: model.CombatActive, DicePhase: model.DicePhaseExecution}, 0, 0); got == "" {
		t.Error("execution hint empty in an active combat")
	}
	for _, dp := range []model.DicePhase{
		model.DicePhaseExecution, model.DicePhasePreview,
		model.DicePhasePlayerCommand, model.DicePhaseRoundEnd,
	} {
		combat := model.CombatModel{Phase: model.CombatResolved, DicePhase: dp}
		if got := combatHint(combat, 0, 0); got != "" {
			t.Errorf("DicePhase %v: hint = %q, want empty", dp, got)
		}
	}
}

func TestCombatHint_RoundEndWaitsForSchedule(t *testing.T) {
	entry := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 1e9}
	c := model.CombatModel{Phase: model.CombatActive, DicePhase: model.DicePhaseRoundEnd, Schedule: []model.ScheduledAction{entry}}
	if got := combatHint(c, entry.End()-1, 0); got != "" {
		t.Errorf("hint %q while the schedule plays, want empty", got)
	}
	if got := combatHint(c, entry.End(), 0); got == "" {
		t.Error("no hint once the schedule played")
	}
}

func TestLockToggleTargetMiss(t *testing.T) {
	regions, combat := lockClickFixture()
	if id, ok := lockToggleTarget(regions, image.Pt(150, 50), combat); ok {
		t.Fatalf("got %q; want no target", id)
	}
}

// activationFixture: keyCombat(false) (player [a, b], enemy [e1, e2]; a
// damage, b heal; all locked) with every box drawn. Row i (the unit's key,
// from 1) spans y 120(i-1)..120(i-1)+112; player boxes x 0..80 with the locked
// die at the panel center (x 28..52, y +44..+68); enemy boxes x 200..280.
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

func panelPt(row int) image.Point { return image.Pt(40, 120*(row-1)+20) } // player box, off the die
func diePt(row int) image.Point   { return image.Pt(40, 120*(row-1)+56) } // player locked die
func enemyPt(row int) image.Point { return image.Pt(240, 120*(row-1)+20) }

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

// Q3: the selected unit's own box deselects when it can't target itself.
func TestActivationClick_DamageSelectedOwnBoxDeselects(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "a"
	msg, ok := activationClick(regions, diePt(1), combat, testNow)
	assertMsg(t, msg, ok, model.DieDeselected{})
}

// A unit dead in the model but still drawn is neither a target nor selectable.
func TestActivationClick_DeadFriendlyIgnored(t *testing.T) {
	regions, combat := activationFixture()
	combat.SelectedUnitID = "b"
	combat.PlayerUnits[0] = dead("a")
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
	combat.RolledDice["a"] = fired(rolled(true, entity.DieDamage))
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

// TestRightClickAction_NeverUnlocks: with nothing selected, right-click
// sends nothing in any state (spec R); the click falls through to the
// die-panel toggle.
func TestRightClickAction_NeverUnlocks(t *testing.T) {
	tests := []struct {
		name  string
		setup func(c *model.CombatModel)
	}{
		{name: "dice use, rerolls left", setup: func(*model.CombatModel) {}},
		{name: "used die", setup: func(c *model.CombatModel) { c.ActivatedDice["a"] = true }},
		{name: "no rerolls", setup: func(c *model.CombatModel) { c.RerollsRemaining = 0 }},
		{name: "rolling", setup: func(c *model.CombatModel) { *c = keyCombat(true); c.RerollsRemaining = 1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, combat := unlockFixture()
			tt.setup(&combat)
			msg, ok := rightClickAction(combat)
			assertNoMsg(t, msg, ok)
		})
	}
}

func TestRightClickAction_SelectionCancelsFirst(t *testing.T) {
	_, combat := unlockFixture()
	combat.SelectedUnitID = "b"
	msg, ok := rightClickAction(combat)
	assertMsg(t, msg, ok, model.DieDeselected{})
}

// Q4: the whole box unlocks, not just the die.
// The preview hint says a hero click locks (spec P).
func TestCombatHint_Preview(t *testing.T) {
	combat := model.CombatModel{Phase: model.CombatActive, DicePhase: model.DicePhasePreview}
	if got, want := combatHint(combat, 0, 0), "LClick hero or 1-5 to lock\nClick to continue..."; got != want {
		t.Errorf("hint = %q, want %q", got, want)
	}
}

// A hero's die region and its unit region are one click target; other
// units and empty board are not (spec P, The click tracker).
func TestTargetAt(t *testing.T) {
	die := image.Pt(20, 160)
	regions := append([]renderer.HitRegion{
		{Rect: image.Rect(10, 150, 30, 170), Type: "die", UnitID: "H", DieIndex: 0},
	}, panelRegions(nil)...)
	if got, want := targetAt(regions, nil, die, true), targetAt(regions, nil, ptH, true); got != want {
		t.Errorf("die target = %+v, want H's unit target %+v", got, want)
	}
	if targetAt(regions, nil, ptE1, true) == targetAt(regions, nil, ptH, true) {
		t.Error("e1 and H are the same target")
	}
	if got := targetAt(regions, nil, ptEmpty, true); got != (clickTarget{inArea: true}) {
		t.Errorf("empty board = %+v, want empty in area", got)
	}
}

// A click fires on a release over the target the press was on (spec P, The
// click tracker).
func TestClickTracker(t *testing.T) {
	sidebar := image.Pt(900, 900)
	active := clickScope{Phase: model.PhaseCombat, Combat: model.CombatActive}
	paused := clickScope{Phase: model.PhaseCombat, Combat: model.CombatActive, Menu: true}
	regions := append([]renderer.HitRegion{
		{Rect: image.Rect(10, 150, 30, 170), Type: "die", UnitID: "H", DieIndex: 0},
	}, panelRegions(nil)...)
	area := image.Rect(0, 0, 500, 500) // sidebar is outside
	tests := []struct {
		name           string
		button         ebiten.MouseButton
		press, release image.Point
		noPress        bool
		sameFrame      bool
		releaseScope   clickScope
		want           bool
	}{
		{name: "same unit", press: ptH, release: ptH, want: true},
		{name: "die then unit of the same hero", press: image.Pt(20, 160), release: ptH, want: true},
		{name: "other unit", press: ptH, release: ptE1},
		{name: "empty board", press: ptEmpty, release: image.Pt(160, 60), want: true},
		{name: "empty to sidebar", press: ptEmpty, release: sidebar},
		{name: "both outside", press: sidebar, release: sidebar},
		{name: "press and release in one frame", press: ptH, release: ptH, sameFrame: true, want: true},
		{name: "scope changes between press and release", press: ptH, release: ptH, releaseScope: paused},
		{name: "right button", button: ebiten.MouseButtonRight, press: ptE1, release: ptE1, want: true},
		{name: "release without press", release: ptH, noPress: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := newFakeInput()
			inArea := func(x, y int) bool { return image.Pt(x, y).In(area) }
			var c clickTracker
			button := tt.button
			if !tt.noPress {
				in.press(button, tt.press)
				if !tt.sameFrame {
					c.update(in, regions, nil, inArea, active)
					in.frame()
				}
			}
			in.cursor = tt.release
			in.release(button)
			scope := active
			if tt.releaseScope != (clickScope{}) {
				scope = tt.releaseScope
			}
			c.update(in, regions, nil, inArea, scope)
			pt, ok := c.clicked(button)
			if ok != tt.want || ok && pt != tt.release {
				t.Errorf("clicked = %v, %v; want %v, %v", pt, ok, tt.release, tt.want)
			}
			other := ebiten.MouseButtonRight
			if button == ebiten.MouseButtonRight {
				other = ebiten.MouseButtonLeft
			}
			if _, ok := c.clicked(other); ok {
				t.Error("the other button clicked too")
			}
			in.frame()
			c.update(in, regions, nil, inArea, scope)
			if _, ok := c.clicked(button); ok {
				t.Error("click still fired a frame later")
			}
		})
	}
}

// The App steps its tracker over its own hit regions and game area.
func TestTrackClicks(t *testing.T) {
	a, in := inputApp(panelCombat())
	clickAt(a, in, ebiten.MouseButtonLeft, ptE1)
	if pt, ok := a.clicks.clicked(ebiten.MouseButtonLeft); !ok || pt != ptE1 {
		t.Errorf("clicked = %v, %v; want %v, true", pt, ok, ptE1)
	}
	a.gameUI.CenterRect = image.Rect(500, 500, 1000, 1000) // ptEmpty is outside
	clickAt(a, in, ebiten.MouseButtonLeft, ptEmpty)
	if _, ok := a.clicks.clicked(ebiten.MouseButtonLeft); ok {
		t.Error("a click on empty space outside the game area fired")
	}
}

// A panel whose stack index shifts between press and release (a closing
// panel below it is pruned) is still the same target: panels match by unit
// and kind, not by stack index.
func TestClickTracker_PanelIndexShift(t *testing.T) {
	closing := diePanel("H")
	closing.ClosingAt = 1
	before := []renderer.LightPanel{closing, exp("e1")}
	after := []renderer.LightPanel{exp("e1")}
	in := newFakeInput()
	inArea := func(int, int) bool { return true }
	scope := clickScope{Phase: model.PhaseCombat, Combat: model.CombatActive}
	var c clickTracker
	in.press(ebiten.MouseButtonLeft, panelBodyPt(1))
	c.update(in, panelRegions(before), before, inArea, scope)
	in.frame()
	in.cursor = panelBodyPt(0)
	in.release(ebiten.MouseButtonLeft)
	c.update(in, panelRegions(after), after, inArea, scope)
	if _, ok := c.clicked(ebiten.MouseButtonLeft); !ok {
		t.Error("no click on the explanation after the panel below it was pruned")
	}
	// A die panel and its unit's explanation are different targets.
	stack := []renderer.LightPanel{diePanel("H"), exp("H")}
	if targetAt(panelRegions(stack), stack, panelBodyPt(0), true) == targetAt(panelRegions(stack), stack, panelBodyPt(1), true) {
		t.Error("H's die panel and its explanation are the same target")
	}
}

// The App's tracker takes its scope from the shown Model: a press in active
// combat released after the menu opened is no click.
func TestTrackClicks_MenuBetweenPressAndRelease(t *testing.T) {
	a, in := inputApp(panelCombat())
	in.press(ebiten.MouseButtonLeft, ptE1)
	a.trackClicks()
	a.do(tea.KeyFor[model.MenuOpened](tea.ActionKey{}))
	if !a.rt.Model().Menu.Open {
		t.Fatal("the menu did not open")
	}
	in.frame()
	in.release(ebiten.MouseButtonLeft)
	a.trackClicks()
	if _, ok := a.clicks.clicked(ebiten.MouseButtonLeft); ok {
		t.Error("a press made before the menu opened clicked after it")
	}
}

func TestActivationClick_EliminateSkipsIllegalEnemy(t *testing.T) {
	regions, combat := activationFixture()
	combat.EnemyUnits = []entity.Unit{withHP(alive("e1"), 1), withHP(alive("e2"), 5)}
	combat.RolledDice["a"] = entity.RolledDie{
		Faces:  []entity.DieFace{{Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordEliminate}}},
		Locked: true,
	}
	combat.SelectedUnitID = "a"
	msg, ok := activationClick(regions, enemyPt(2), combat, testNow)
	assertNoMsg(t, msg, ok)
	msg, ok = activationClick(regions, enemyPt(1), combat, testNow)
	assertMsg(t, msg, ok, model.DiceActivated{SourceUnitID: "a", TargetUnitID: "e1", Timestamp: testNow})
}

func TestCombatHint_MandatoryUnused(t *testing.T) {
	combat := keyCombat(false)
	combat.Phase, combat.DicePhase = model.CombatActive, model.DicePhasePlayerCommand
	combat.RolledDice["a"] = entity.RolledDie{
		Faces:  []entity.DieFace{{Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordMandatory}}},
		Locked: true,
	}
	if got := combatHint(combat, 0, 0); !strings.Contains(got, "Mandatory unused dice remaining") {
		t.Errorf("hint = %q, want the mandatory notice", got)
	}
}

// The end-turn prompt names its keys: Enter says yes, Backspace no (spec R).
func TestCombatHint_EndTurnPromptNamesKeys(t *testing.T) {
	combat := keyCombat(false)
	combat.DicePhase = model.DicePhasePlayerCommand
	combat.EndTurnConfirmPending = true
	combat.UsableDiceRemaining = 1
	if got, want := combatHint(combat, 0, 0), "End turn and skip 1 die? (ENTER=Yes  BKSP=No)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	combat.UsableDiceRemaining = 0
	if got, want := combatHint(combat, 0, 0), "End turn? (ENTER=Yes  BKSP=No)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
