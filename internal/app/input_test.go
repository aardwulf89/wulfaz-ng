package app

import (
	"image"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/layout"
	"wulfaz/ui/renderer"

	"github.com/hajimehoshi/ebiten/v2"
)

// fakeInput is a scripted inputSource: set what is down and what went down
// this frame, then call frame to start the next one.
type fakeInput struct {
	keys, keysJust                        map[ebiten.Key]bool
	buttons, buttonsJust, buttonsReleased map[ebiten.MouseButton]bool
	cursor                                image.Point
}

func newFakeInput() *fakeInput {
	return &fakeInput{
		keys: map[ebiten.Key]bool{}, keysJust: map[ebiten.Key]bool{},
		buttons: map[ebiten.MouseButton]bool{}, buttonsJust: map[ebiten.MouseButton]bool{},
		buttonsReleased: map[ebiten.MouseButton]bool{},
	}
}

func (f *fakeInput) IsKeyPressed(k ebiten.Key) bool                     { return f.keys[k] }
func (f *fakeInput) IsKeyJustPressed(k ebiten.Key) bool                 { return f.keysJust[k] }
func (f *fakeInput) IsMouseButtonPressed(b ebiten.MouseButton) bool     { return f.buttons[b] }
func (f *fakeInput) IsMouseButtonJustPressed(b ebiten.MouseButton) bool { return f.buttonsJust[b] }
func (f *fakeInput) CursorPosition() (x, y int)                         { return f.cursor.X, f.cursor.Y }

func (f *fakeInput) IsMouseButtonJustReleased(b ebiten.MouseButton) bool {
	return f.buttonsReleased[b]
}

// press puts button b down at pt this frame.
func (f *fakeInput) press(b ebiten.MouseButton, pt image.Point) {
	f.buttons[b], f.buttonsJust[b], f.cursor = true, true, pt
}

// release lets button b go this frame.
func (f *fakeInput) release(b ebiten.MouseButton) {
	f.buttons[b], f.buttonsReleased[b] = false, true
}

// key puts k down this frame.
func (f *fakeInput) key(k ebiten.Key) { f.keys[k], f.keysJust[k] = true, true }

// frame ends this frame: what is down stays down, nothing is newly down.
func (f *fakeInput) frame() {
	clear(f.keysJust)
	clear(f.buttonsJust)
	clear(f.buttonsReleased)
}

// releaseAll lets every key and button go.
func (f *fakeInput) releaseAll() {
	f.frame()
	clear(f.keys)
	for b, down := range f.buttons {
		if down {
			f.release(b)
		}
	}
}

// inputApp is an App in fight 1 over combat, with panelRegions' boxes as
// last frame's regions, every point in the game area and input scripted.
func inputApp(combat model.CombatModel) (*App, *fakeInput) {
	in := newFakeInput()
	a := &App{
		rt:         tea.NewRuntime(tea.Model{Version: 1, Phase: model.PhaseCombat, FightNumber: 1, Combat: combat}),
		gameUI:     &layout.GameUI{CenterRect: image.Rect(0, 0, 1000, 1000)},
		hitRegions: panelRegions(nil),
		intent:     newIntentState(),
		input:      in,
	}
	// prune has seen this state, as it has in a running game.
	a.panels.fight = 1
	a.panels.round = combat.Round
	a.panels.selUnit, a.panels.selSpell = combat.SelectedUnitID, combat.SelectedSpell
	for _, u := range combat.PlayerUnits {
		if combat.ActivatedDice[u.ID] {
			a.panels.activated++
		}
	}
	return a, in
}

// clickAt clicks button b at pt: a press frame, then a release frame, each
// stepping the click tracker. The release frame stays current, so the test
// can add keys before it runs the input it checks.
func clickAt(a *App, in *fakeInput, b ebiten.MouseButton, pt image.Point) {
	in.press(b, pt)
	a.trackClicks()
	in.frame()
	in.release(b)
	a.trackClicks()
}

var ptTarget = image.Pt(610, 10) // on panelRegions' target button

func assertHeroes(t *testing.T, a *App, now int64, want float32) {
	t.Helper()
	for _, id := range []string{"A", "H"} {
		assertStrength(t, a.intent, now, id, want)
	}
}

func TestSyncIntent_TabHold(t *testing.T) {
	a, in := inputApp(panelCombat())
	in.key(ebiten.KeyTab)
	a.syncIntent(1)
	assertHeroes(t, a, 1, 1)

	in.frame()
	a.syncIntent(2)
	assertHeroes(t, a, 2, 1)

	in.releaseAll()
	a.syncIntent(3)
	assertHeroes(t, a, 3, 0)
}

func TestSyncIntent_TargetButtonHold(t *testing.T) {
	combat := panelCombat()
	combat.DicePhase = model.DicePhaseExecution
	a, in := inputApp(combat)
	in.press(ebiten.MouseButtonLeft, ptTarget)
	a.syncIntent(1)
	assertHeroes(t, a, 1, 1)

	in.frame()
	a.syncIntent(2)
	assertHeroes(t, a, 2, 1)

	in.releaseAll()
	a.syncIntent(3)
	assertHeroes(t, a, 3, 0)
}

func TestSyncIntent_LeavingCombatClearsPanelsAndArrows(t *testing.T) {
	a, _ := inputApp(panelCombat())
	a.panels.apply(panelAction{Kind: actOpenExplanation, UnitID: "e1"}, a.intent, 1)
	a.rt = tea.NewRuntime(tea.Model{Version: 1, Phase: model.PhaseInterCombat})
	a.syncIntent(2)
	if len(a.panels.stack) != 0 {
		t.Errorf("panels = %v, want none", a.panels.stack)
	}
	if got := a.intent.strengths(2); len(got) != 0 {
		t.Errorf("strengths = %v, want none", got)
	}
}

func TestRoutePanelClick(t *testing.T) {
	tests := []struct {
		name         string
		setup        func(c *model.CombatModel)
		button       ebiten.MouseButton
		pt           image.Point
		outside      bool // the point is outside the game area
		wantConsumed bool
		wantPanels   []renderer.LightPanel
	}{
		{name: "left on enemy opens its explanation", button: ebiten.MouseButtonLeft, pt: ptE1, wantConsumed: true, wantPanels: []renderer.LightPanel{exp("e1")}},
		{name: "right on activated hero opens its die panel", button: ebiten.MouseButtonRight, pt: ptA, wantConsumed: true, wantPanels: []renderer.LightPanel{diePanel("A")}},
		{name: "selectable hero is left to selection", button: ebiten.MouseButtonLeft, pt: ptH},
		{name: "outside the game area", button: ebiten.MouseButtonLeft, pt: ptE1, outside: true},
		{name: "no dice phase", setup: func(c *model.CombatModel) { c.DicePhase = model.DicePhaseNone }, button: ebiten.MouseButtonLeft, pt: ptE1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			if tt.setup != nil {
				tt.setup(&combat)
			}
			a, in := inputApp(combat)
			if tt.outside {
				a.gameUI.CenterRect = image.Rect(500, 500, 1000, 1000)
			}
			clickAt(a, in, tt.button, tt.pt)
			if got := a.routePanelClick(combat); got != tt.wantConsumed {
				t.Errorf("consumed = %v, want %v", got, tt.wantConsumed)
			}
			assertPanels(t, &a.panels, tt.wantPanels...)
			for _, p := range tt.wantPanels {
				assertStrength(t, a.intent, 0, p.UnitID, 1)
			}
		})
	}
}

// A click that the panels or the target button take still leaves the
// frame's keys to act: here N answers the end-turn confirm.
func TestPollCombatInput_ConsumedClickKeepsKeys(t *testing.T) {
	tests := []struct {
		name       string
		pt         image.Point
		wantPanels []renderer.LightPanel
	}{
		// Backspace closes every panel on its press (spec P), the one this
		// click opened included.
		{name: "panel click", pt: ptE1},
		{name: "target button click", pt: ptTarget},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			combat.EndTurnConfirmPending = true
			a, in := inputApp(combat)
			clickAt(a, in, ebiten.MouseButtonLeft, tt.pt)
			in.key(ebiten.KeyBackspace)
			a.pollCombatInput()
			assertPanels(t, &a.panels, tt.wantPanels...)
			if a.rt.Model().Combat.EndTurnConfirmPending {
				t.Error("the Backspace key was dropped: end-turn confirm still pending")
			}
		})
	}
}

// A click the panels or the target button take does not also continue the
// preview; a click on empty board with no panel open does.
func TestPollCombatInput_TakenClickReachesNothingElse(t *testing.T) {
	tests := []struct {
		name         string
		pt           image.Point
		wantContinue bool
	}{
		{name: "panel click", pt: ptE1},
		{name: "target button click", pt: ptTarget},
		{name: "empty board", pt: ptEmpty, wantContinue: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			combat.DicePhase = model.DicePhasePreview
			a, in := inputApp(combat)
			clickAt(a, in, ebiten.MouseButtonLeft, tt.pt)
			a.pollCombatInput()
			continued := a.rt.Model().Combat.DicePhase != model.DicePhasePreview
			if continued != tt.wantContinue {
				t.Errorf("preview continued = %v, want %v", continued, tt.wantContinue)
			}
		})
	}
}

// The target button holds only for a press that began on it: dragging onto
// it with the button already down does not.
func TestSyncIntent_DragOntoTargetButtonDoesNotHold(t *testing.T) {
	combat := panelCombat()
	combat.DicePhase = model.DicePhaseExecution
	a, in := inputApp(combat)
	in.press(ebiten.MouseButtonLeft, ptEmpty)
	a.syncIntent(1)
	in.frame()
	in.cursor = ptTarget
	a.syncIntent(2)
	assertHeroes(t, a, 2, 0)

	in.releaseAll()
	a.syncIntent(3)
	in.press(ebiten.MouseButtonLeft, ptTarget)
	a.syncIntent(4)
	assertHeroes(t, a, 4, 1)
}

// A click outside the game area (the sidebar) does nothing on the board
// (spec P, Clicks outside the board).
func TestPollCombatInput_SidebarClick(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(c *model.CombatModel)
		button ebiten.MouseButton
		check  func(t *testing.T, c model.CombatModel)
	}{
		{
			name:   "left in preview",
			setup:  func(c *model.CombatModel) { c.DicePhase = model.DicePhasePreview },
			button: ebiten.MouseButtonLeft,
			check: func(t *testing.T, c model.CombatModel) {
				t.Helper()
				if c.DicePhase != model.DicePhasePreview {
					t.Errorf("dice phase = %v, want preview", c.DicePhase)
				}
			},
		},
		{
			name:   "right with a selection",
			setup:  func(c *model.CombatModel) { c.SelectedUnitID = "H" },
			button: ebiten.MouseButtonRight,
			check: func(t *testing.T, c model.CombatModel) {
				t.Helper()
				if c.SelectedUnitID != "H" {
					t.Errorf("selected = %q, want H", c.SelectedUnitID)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			tt.setup(&combat)
			a, in := inputApp(combat)
			a.gameUI.CenterRect = image.Rect(500, 500, 1000, 1000) // ptEmpty is outside
			clickAt(a, in, tt.button, ptEmpty)
			a.pollCombatInput()
			tt.check(t, a.rt.Model().Combat)
		})
	}
}

// In preview a hero left-click ends preview and toggles that hero's lock in
// the same click (spec P, Hero clicks).
func TestPollCombatInput_PreviewHeroClick(t *testing.T) {
	tests := []struct {
		name      string
		pt        image.Point
		wantPhase model.DicePhase
		wantHLock bool
	}{
		{name: "hero locks", pt: ptH, wantPhase: model.DicePhasePlayerCommand, wantHLock: true},
		{name: "monster opens info", pt: ptE1, wantPhase: model.DicePhasePreview},
		{name: "activated hero only continues", pt: ptA, wantPhase: model.DicePhasePlayerCommand},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			combat.DicePhase = model.DicePhasePreview
			lockPhase(&combat)
			a, in := inputApp(combat)
			clickAt(a, in, ebiten.MouseButtonLeft, tt.pt)
			a.pollCombatInput()
			got := a.rt.Model().Combat
			if got.DicePhase != tt.wantPhase {
				t.Errorf("dice phase = %v, want %v", got.DicePhase, tt.wantPhase)
			}
			if locked := got.RolledDice["H"].Locked; locked != tt.wantHLock {
				t.Errorf("H locked = %v, want %v", locked, tt.wantHLock)
			}
		})
	}
}

// Keys and buttons that act close every panel on the press, whatever their
// action's result (spec P, When panels close).
func TestPollCombatInput_ActingInputsClosePanels(t *testing.T) {
	confirm := func(c *model.CombatModel) { c.EndTurnConfirmPending = true }
	rolling := func(c *model.CombatModel) { lockPhase(c); c.RerollsRemaining = 1 }
	tests := []struct {
		name     string
		setup    func(c *model.CombatModel)
		act      func(a *App, in *fakeInput)
		wantOpen bool
	}{
		{name: "backspace in dice use does nothing", act: func(_ *App, in *fakeInput) { in.key(ebiten.KeyBackspace) }, wantOpen: true},
		{name: "z in dice use with nothing to undo", act: func(_ *App, in *fakeInput) { in.key(ebiten.KeyZ) }},
		{name: "enter in dice use", act: func(_ *App, in *fakeInput) { in.key(ebiten.KeyEnter) }},
		{name: "enter on the confirm", setup: confirm, act: func(_ *App, in *fakeInput) { in.key(ebiten.KeyEnter) }},
		{name: "backspace on the confirm", setup: confirm, act: func(_ *App, in *fakeInput) { in.key(ebiten.KeyBackspace) }},
		{name: "z on the confirm", setup: confirm, act: func(_ *App, in *fakeInput) { in.key(ebiten.KeyZ) }},
		{name: "r while rolling", setup: rolling, act: func(_ *App, in *fakeInput) { in.key(ebiten.KeyR) }, wantOpen: true},
		{name: "backspace while rolling", setup: rolling, act: func(_ *App, in *fakeInput) { in.key(ebiten.KeyBackspace) }, wantOpen: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			if tt.setup != nil {
				tt.setup(&combat)
			}
			a, in := inputApp(combat)
			a.panels.apply(panelAction{Kind: actOpenDie, UnitID: "A"}, a.intent, 0)
			tt.act(a, in)
			a.pollCombatInput()
			if open := len(openPanels(&a.panels)) > 0; open != tt.wantOpen {
				t.Errorf("panel open = %v, want %v", open, tt.wantOpen)
			}
		})
	}
}

// A right-click on an unused locked hero in dice use, with rerolls left and
// nothing selected, opens its die panel and leaves the die locked: right-click
// never unlocks (spec R, as in Slice & Dice).
func TestPollCombatInput_RightClickNeverUnlocks(t *testing.T) {
	combat := panelCombat()
	combat.RerollsRemaining = 1
	a, in := inputApp(combat)
	clickAt(a, in, ebiten.MouseButtonRight, ptH)
	a.pollCombatInput()
	if !a.rt.Model().Combat.RolledDice["H"].Locked {
		t.Error("H unlocked by a right-click")
	}
	assertPanels(t, &a.panels, diePanel("H"))
}

// Z alone is undo (spec R): Backspace in dice use, outside a prompt, does
// nothing and leaves the selection and panels as they were; Z acts.
func TestPollCombatInput_ZUndoesBackspaceDoesNot(t *testing.T) {
	combat := panelCombat()
	combat.SelectedUnitID = "H"
	combat.RerollsRemaining = 1
	a, in := inputApp(combat)
	a.panels.apply(panelAction{Kind: actOpenDie, UnitID: "A"}, a.intent, 0)
	in.key(ebiten.KeyBackspace)
	a.pollCombatInput()
	if got := a.rt.Model().Combat; got.SelectedUnitID != "H" || !got.RolledDice["H"].Locked {
		t.Errorf("backspace acted: selected %q, H locked %v", got.SelectedUnitID, got.RolledDice["H"].Locked)
	}
	if len(openPanels(&a.panels)) == 0 {
		t.Error("backspace closed the panels")
	}

	in.frame()
	in.key(ebiten.KeyZ)
	a.pollCombatInput()
	got := a.rt.Model().Combat
	if got.RolledDice["H"].Locked || got.SelectedUnitID != "" {
		t.Errorf("z: H locked %v, selected %q, want back to rolling with nothing selected", got.RolledDice["H"].Locked, got.SelectedUnitID)
	}
}

// Number keys behave like a left-click on that hero with respect to panels
// (spec P, Number keys). Slot 2 is H.
func TestPollCombatInput_SlotKeys(t *testing.T) {
	preview := func(c *model.CombatModel) { c.DicePhase = model.DicePhasePreview; lockPhase(c) }
	tests := []struct {
		name      string
		setup     func(c *model.CombatModel)
		panel     bool
		wantPhase model.DicePhase
		wantHLock bool
		wantSel   string
	}{
		{name: "preview no panel locks", setup: preview, wantPhase: model.DicePhasePlayerCommand, wantHLock: true},
		{name: "preview with panel only closes", setup: preview, panel: true, wantPhase: model.DicePhasePreview},
		{name: "lock phase with panel only closes", setup: lockPhase, panel: true, wantPhase: model.DicePhasePlayerCommand},
		{name: "dice use with panel closes and selects", panel: true, wantPhase: model.DicePhasePlayerCommand, wantHLock: true, wantSel: "H"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			if tt.setup != nil {
				tt.setup(&combat)
			}
			a, in := inputApp(combat)
			if tt.panel {
				a.panels.apply(panelAction{Kind: actOpenExplanation, UnitID: "e1"}, a.intent, 0)
			}
			in.key(ebiten.Key2)
			a.pollCombatInput()
			got := a.rt.Model().Combat
			if got.DicePhase != tt.wantPhase {
				t.Errorf("dice phase = %v, want %v", got.DicePhase, tt.wantPhase)
			}
			if locked := got.RolledDice["H"].Locked; locked != tt.wantHLock {
				t.Errorf("H locked = %v, want %v", locked, tt.wantHLock)
			}
			if got.SelectedUnitID != tt.wantSel {
				t.Errorf("selected = %q, want %q", got.SelectedUnitID, tt.wantSel)
			}
			if open := openPanels(&a.panels); len(open) != 0 {
				t.Errorf("open panels = %+v, want none", open)
			}
		})
	}
}

// In active combat Escape closes open panels, else deselects, else pauses
// (spec P, Escape).
func TestPollInput_Escape(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(c *model.CombatModel)
		panel    bool
		wantMenu bool
		wantSel  string
	}{
		{name: "panel open closes it", panel: true},
		{name: "selection deselects", setup: func(c *model.CombatModel) { c.SelectedUnitID = "H" }},
		{name: "spell deselects", setup: func(c *model.CombatModel) { c.SelectedSpell = model.SpellBurst; c.Mana = model.BurstCost }},
		{name: "nothing opens the menu", wantMenu: true},
		{name: "confirm with panel closes it", setup: func(c *model.CombatModel) { c.EndTurnConfirmPending = true }, panel: true},
		{
			name:    "confirm with selection cancels the confirm",
			setup:   func(c *model.CombatModel) { c.EndTurnConfirmPending = true; c.SelectedUnitID = "H" },
			wantSel: "H",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			if tt.setup != nil {
				tt.setup(&combat)
			}
			a, in := inputApp(combat)
			if tt.panel {
				a.panels.apply(panelAction{Kind: actOpenDie, UnitID: "A"}, a.intent, 0)
			}
			in.key(ebiten.KeyEscape)
			a.pollInput(t0)
			got := a.rt.Model().Combat
			if open := a.rt.Model().Menu.Open; open != tt.wantMenu {
				t.Errorf("menu open = %v, want %v", open, tt.wantMenu)
			}
			if got.EndTurnConfirmPending && !tt.panel {
				t.Error("end-turn prompt still up")
			}
			if got.SelectedUnitID != tt.wantSel {
				t.Errorf("selected = %q, want %q", got.SelectedUnitID, tt.wantSel)
			}
			if got.SelectedSpell != "" {
				t.Errorf("spell = %q, want none", got.SelectedSpell)
			}
			if open := openPanels(&a.panels); len(open) != 0 {
				t.Errorf("open panels = %+v, want none", open)
			}
		})
	}
}

// A right-click on a living unit with a selection deselects and opens that
// unit's die panel in one click (spec P, Right-click with a selection).
func TestPollCombatInput_RightClickWithSelection(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(c *model.CombatModel)
		pt         image.Point
		wantPanels []renderer.LightPanel
	}{
		{name: "on a monster", pt: ptE1, wantPanels: []renderer.LightPanel{diePanel("e1")}},
		{name: "on a hero", pt: ptA, wantPanels: []renderer.LightPanel{diePanel("A")}},
		{name: "on empty board", pt: ptEmpty},
		{name: "on a dead monster", setup: func(c *model.CombatModel) { c.EnemyUnits[0] = dead("e1") }, pt: ptE1},
		{
			name: "spell selected, on a monster",
			setup: func(c *model.CombatModel) {
				c.SelectedUnitID = ""
				c.SelectedSpell = model.SpellBurst
				c.Mana = model.BurstCost
			},
			pt:         ptE1,
			wantPanels: []renderer.LightPanel{diePanel("e1")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			combat.SelectedUnitID = "H"
			if tt.setup != nil {
				tt.setup(&combat)
			}
			a, in := inputApp(combat)
			clickAt(a, in, ebiten.MouseButtonRight, tt.pt)
			a.pollCombatInput()
			a.syncIntent(0)
			if sel := a.rt.Model().Combat.SelectedUnitID; sel != "" {
				t.Errorf("selected = %q, want none", sel)
			}
			assertPanels(t, &a.panels, tt.wantPanels...)
		})
	}
}

// In preview, as in player command, a number key preempts a click in the
// same frame: clicking H while pressing 2 locks H and does nothing else
// (acting twice would lock H by the click, then select it by the key).
func TestPollCombatInput_PreviewSlotKeyPreemptsClick(t *testing.T) {
	combat := panelCombat()
	combat.DicePhase = model.DicePhasePreview
	lockPhase(&combat)
	a, in := inputApp(combat)
	clickAt(a, in, ebiten.MouseButtonLeft, ptH)
	in.key(ebiten.Key2)
	a.pollCombatInput()
	got := a.rt.Model().Combat
	if !got.RolledDice["H"].Locked {
		t.Error("H unlocked, want locked")
	}
	if got.SelectedUnitID != "" {
		t.Errorf("selected = %q, want none (one action per frame)", got.SelectedUnitID)
	}
}

// A press with no release acts on nothing (spec P, Click on release).
func TestPollCombatInput_PressAloneDoesNothing(t *testing.T) {
	combat := panelCombat()
	combat.DicePhase = model.DicePhasePreview
	lockPhase(&combat)
	a, in := inputApp(combat)
	in.press(ebiten.MouseButtonLeft, ptH)
	a.trackClicks()
	a.pollCombatInput()
	if got := a.rt.Model().Combat.DicePhase; got != model.DicePhasePreview {
		t.Errorf("dice phase = %v, want preview", got)
	}
	if open := openPanels(&a.panels); len(open) != 0 {
		t.Errorf("open panels = %+v, want none", open)
	}
}

// A release over another target than the press is no click (spec P, Click on
// release).
func TestPollCombatInput_ReleaseElsewhere(t *testing.T) {
	tests := []struct {
		name           string
		setup          func(c *model.CombatModel)
		area           image.Rectangle
		press, release image.Point
		check          func(t *testing.T, a *App)
	}{
		{
			name:    "hero to monster in lock phase",
			setup:   lockPhase,
			area:    image.Rect(0, 0, 1000, 1000),
			press:   ptH,
			release: ptE1,
			check: func(t *testing.T, a *App) {
				t.Helper()
				if a.rt.Model().Combat.RolledDice["H"].Locked {
					t.Error("H locked, want unlocked")
				}
			},
		},
		{
			name:    "empty to sidebar in preview",
			setup:   func(c *model.CombatModel) { c.DicePhase = model.DicePhasePreview },
			area:    image.Rect(0, 0, 200, 1000),
			press:   ptEmpty,
			release: image.Pt(900, 900),
			check: func(t *testing.T, a *App) {
				t.Helper()
				if got := a.rt.Model().Combat.DicePhase; got != model.DicePhasePreview {
					t.Errorf("dice phase = %v, want preview", got)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			tt.setup(&combat)
			a, in := inputApp(combat)
			a.gameUI.CenterRect = tt.area
			in.press(ebiten.MouseButtonLeft, tt.press)
			a.trackClicks()
			a.pollCombatInput()
			in.frame()
			in.cursor = tt.release
			in.release(ebiten.MouseButtonLeft)
			a.trackClicks()
			a.pollCombatInput()
			tt.check(t, a)
			if open := openPanels(&a.panels); len(open) != 0 {
				t.Errorf("open panels = %+v, want none", open)
			}
		})
	}
}

// Under the end-turn prompt Enter and numpad Enter end the turn, Backspace
// cancels, and Z goes back to rolling or else just closes the prompt; Y and
// N do nothing (spec R).
func TestPollCombatInput_EndTurnPromptKeys(t *testing.T) {
	tests := []struct {
		name       string
		key        ebiten.Key
		rerolls    int
		wantPrompt bool
		wantEnded  bool
		wantHLock  bool
	}{
		{name: "enter ends the turn", key: ebiten.KeyEnter, wantEnded: true, wantHLock: true},
		{name: "numpad enter ends the turn", key: ebiten.KeyNumpadEnter, wantEnded: true, wantHLock: true},
		{name: "backspace cancels", key: ebiten.KeyBackspace, wantHLock: true},
		{name: "y does nothing", key: ebiten.KeyY, wantPrompt: true, wantHLock: true},
		{name: "n does nothing", key: ebiten.KeyN, wantPrompt: true, wantHLock: true},
		{name: "z goes back to rolling", key: ebiten.KeyZ, rerolls: 1},
		{name: "z with nothing to undo or reroll cancels", key: ebiten.KeyZ, wantHLock: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := panelCombat()
			combat.EndTurnConfirmPending = true
			combat.RerollsRemaining = tt.rerolls
			a, in := inputApp(combat)
			in.key(tt.key)
			a.pollCombatInput()
			got := a.rt.Model().Combat
			if got.EndTurnConfirmPending != tt.wantPrompt {
				t.Errorf("prompt = %v, want %v", got.EndTurnConfirmPending, tt.wantPrompt)
			}
			if ended := got.DicePhase != model.DicePhasePlayerCommand; ended != tt.wantEnded {
				t.Errorf("turn ended = %v (phase %v), want %v", ended, got.DicePhase, tt.wantEnded)
			}
			if !tt.wantEnded && got.RolledDice["H"].Locked != tt.wantHLock {
				t.Errorf("H locked = %v, want %v", got.RolledDice["H"].Locked, tt.wantHLock)
			}
		})
	}
}

// Z under the end-turn prompt, after a die use, undoes it and the prompt
// goes (spec R).
func TestPollCombatInput_ZUndoesUnderPrompt(t *testing.T) {
	combat := panelCombat()
	delete(combat.ActivatedDice, "A")
	combat.RolledDice["A"] = rolled(true, entity.DieDamage)
	m := tea.Model{Version: 1, Phase: model.PhaseCombat, FightNumber: 1, Combat: combat, HasUndo: true, UndoBase: combat}
	m, _ = m.Update(model.DieSelected{UnitID: "A"})
	m, _ = m.Update(model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1"})
	m, _ = m.Update(model.EndTurnRequested{UsableDiceCount: 1})
	if tea.UndoDepth(m) != 1 || !m.Combat.EndTurnConfirmPending {
		t.Fatalf("fixture: undo depth %d, prompt %v; want 1 and up", tea.UndoDepth(m), m.Combat.EndTurnConfirmPending)
	}
	a, in := inputApp(m.Combat)
	a.rt = tea.NewRuntime(m)
	in.key(ebiten.KeyZ)
	a.pollCombatInput()
	got := a.rt.Model()
	if got.Combat.EndTurnConfirmPending {
		t.Error("the prompt is still up")
	}
	if tea.UndoDepth(got) != 0 || got.Combat.ActivatedDice["A"] {
		t.Errorf("undo depth %d, A used %v: want the use undone", tea.UndoDepth(got), got.Combat.ActivatedDice["A"])
	}
}

// The Enter that asks to end the turn with usable dice left opens the
// prompt and does not also answer it, on that frame or the next.
func TestPollCombatInput_EnterOpensPromptOnly(t *testing.T) {
	a, in := inputApp(panelCombat())
	in.key(ebiten.KeyEnter)
	a.pollCombatInput()
	in.frame()
	a.pollCombatInput()
	got := a.rt.Model().Combat
	if !got.EndTurnConfirmPending || got.DicePhase != model.DicePhasePlayerCommand {
		t.Errorf("prompt %v, phase %v: want the prompt up and the turn on", got.EndTurnConfirmPending, got.DicePhase)
	}
}

// Enter and Z in one frame act once: the Enter that opens the end-turn
// prompt ends the frame, so Z does not also undo under the prompt it just
// raised (R1 final review).
func TestPollCombatInput_EnterAndZActOnce(t *testing.T) {
	combat := panelCombat()
	delete(combat.ActivatedDice, "A")
	combat.RolledDice["A"] = rolled(true, entity.DieDamage)
	m := tea.Model{Version: 1, Phase: model.PhaseCombat, FightNumber: 1, Combat: combat, HasUndo: true, UndoBase: combat}
	m, _ = m.Update(model.DieSelected{UnitID: "A"})
	m, _ = m.Update(model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1"})
	a, in := inputApp(m.Combat)
	a.rt = tea.NewRuntime(m)
	in.key(ebiten.KeyEnter)
	in.key(ebiten.KeyZ)
	a.pollCombatInput()
	got := a.rt.Model()
	if !got.Combat.EndTurnConfirmPending || tea.UndoDepth(got) != 1 {
		t.Errorf("prompt %v, undo depth %d: want only the prompt opened", got.Combat.EndTurnConfirmPending, tea.UndoDepth(got))
	}
}
