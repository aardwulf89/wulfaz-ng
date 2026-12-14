package app

import (
	"bytes"
	"image"
	"path/filepath"
	"testing"
	"time"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/layout"
	"wulfaz/ui/renderer"

	"github.com/hajimehoshi/ebiten/v2"
)

// t0 is a frame time; ms(n) is n milliseconds after it.
const t0 = int64(1_000_000_000)

func ms(n int) int64 { return t0 + int64(n)*int64(time.Millisecond) }

// menuRegions are the overlay's n row regions, 20 px apart from y 300.
func menuRegions(n int) []renderer.HitRegion {
	out := make([]renderer.HitRegion, n)
	for i := range out {
		out[i] = renderer.HitRegion{Rect: image.Rect(320, 300+20*i, 680, 320+20*i), Type: "menurow", Index: i, DieIndex: -1}
	}
	return out
}

// rowPt is a point on menu row i of menuRegions.
func rowPt(i int) image.Point { return image.Pt(500, 310+20*i) }

// confirmRegions are a confirm's Yes (0) and No (1) regions.
var confirmRegions = []renderer.HitRegion{
	{Rect: image.Rect(320, 380, 680, 400), Type: "confirm", Index: 0, DieIndex: -1},
	{Rect: image.Rect(320, 400, 680, 420), Type: "confirm", Index: 1, DieIndex: -1},
}

var (
	ptYes = image.Pt(500, 390)
	ptNo  = image.Pt(500, 410)
)

// abandonableCombat is panelCombat in an expedition that can be abandoned.
func abandonableCombat() (*App, *fakeInput) {
	a, in := inputApp(panelCombat())
	m := a.rt.Model()
	m.Campaign = model.Campaign{ZoneID: "z1", HasSnapshot: true}
	a.rt = tea.NewRuntime(m)
	return a, in
}

// screenApp is an App on m with input scripted and no regions.
func screenApp(m tea.Model) (*App, *fakeInput) {
	in := newFakeInput()
	m.Version = 1
	return &App{
		rt:     tea.NewRuntime(m),
		gameUI: &layout.GameUI{CenterRect: image.Rect(0, 0, 1000, 1000)},
		intent: newIntentState(),
		input:  in,
	}, in
}

// press runs one frame at now with key k down.
func press(a *App, in *fakeInput, k ebiten.Key, now int64) {
	in.frame()
	in.key(k)
	a.trackClicks()
	a.pollInput(now)
}

func TestEscape_PerScreen(t *testing.T) {
	_, hub := hubFixture()
	inter := hub
	inter.Phase = model.PhaseInterCombat
	dragging := hub
	dragging.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0)}
	screen := func(phase model.GamePhase) tea.Model { return tea.Model{Phase: phase} }
	combat := func(edit func(*model.CombatModel)) func() (*App, *fakeInput) {
		return func() (*App, *fakeInput) {
			c := panelCombat()
			if edit != nil {
				edit(&c)
			}
			return inputApp(c)
		}
	}
	on := func(m tea.Model) func() (*App, *fakeInput) { return func() (*App, *fakeInput) { return screenApp(m) } }
	tests := []struct {
		name  string
		app   func() (*App, *fakeInput)
		panel bool
		check func(t *testing.T, a *App)
	}{
		{"combat panel open", combat(nil), true, func(t *testing.T, a *App) {
			t.Helper()
			menuIs(t, a, model.Menu{})
			if open := openPanels(&a.panels); len(open) != 0 {
				t.Errorf("open panels %+v, want none", open)
			}
		}},
		{"combat end-turn prompt", combat(func(c *model.CombatModel) { c.EndTurnConfirmPending = true }), false, func(t *testing.T, a *App) {
			t.Helper()
			menuIs(t, a, model.Menu{})
			if a.rt.Model().Combat.EndTurnConfirmPending {
				t.Error("end-turn prompt still up")
			}
		}},
		{"combat selection", combat(func(c *model.CombatModel) { c.SelectedUnitID = "H" }), false, func(t *testing.T, a *App) {
			t.Helper()
			menuIs(t, a, model.Menu{})
			if s := a.rt.Model().Combat.SelectedUnitID; s != "" {
				t.Errorf("selected %q, want none", s)
			}
		}},
		{"plain combat", combat(nil), false, menuOpened},
		{"hub", on(hub), false, menuOpened},
		{"between fights", on(inter), false, menuOpened},
		{"title", on(screen(model.PhaseMenu)), false, menuOpened},
		{"results", on(screen(model.PhaseExpeditionEnded)), false, menuOpened},
		{"victory", on(screen(model.PhaseCampaignWon)), false, menuOpened},
		{"hub dragging", on(dragging), false, func(t *testing.T, a *App) {
			t.Helper()
			menuIs(t, a, model.Menu{})
			if a.rt.Model().ItemDrag.Active {
				t.Error("drag still active")
			}
		}},
		{"menu open", on(withMenu(hub, model.Menu{Open: true, Cursor: 2})), false, func(t *testing.T, a *App) {
			t.Helper()
			menuIs(t, a, model.Menu{})
		}},
		{"abandon confirm", on(withMenu(abandonableInter(inter), model.Menu{Open: true, Confirm: model.ConfirmAbandon})), false, func(t *testing.T, a *App) {
			t.Helper()
			menuIs(t, a, model.Menu{Open: true})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, in := tt.app()
			if tt.panel {
				a.panels.apply(panelAction{Kind: actOpenDie, UnitID: "A"}, a.intent, 0)
			}
			press(a, in, ebiten.KeyEscape, t0)
			tt.check(t, a)
			if a.exit {
				t.Error("Escape exits the game")
			}
		})
	}
}

func withMenu(m tea.Model, menu model.Menu) tea.Model {
	m.Menu = menu
	return m
}

func abandonableInter(m tea.Model) tea.Model {
	m.Campaign.ZoneID, m.Campaign.HasSnapshot = "z1", true
	return m
}

func menuIs(t *testing.T, a *App, want model.Menu) {
	t.Helper()
	if got := a.rt.Model().Menu; got != want {
		t.Errorf("Menu = %+v, want %+v", got, want)
	}
}

func menuOpened(t *testing.T, a *App) {
	t.Helper()
	menuIs(t, a, model.Menu{Open: true})
}

func TestMenu_Keys(t *testing.T) {
	t.Run("quit to title keeps the save", func(t *testing.T) {
		_, hub := hubFixture()
		hub.SavePath = filepath.Join(t.TempDir(), "campaign.json")
		a, in := screenApp(hub)
		press(a, in, ebiten.KeyEscape, ms(0))
		for i := range 4 {
			press(a, in, ebiten.KeyDown, ms(10+i))
		}
		before := fileBytes(t, hub.SavePath)
		press(a, in, ebiten.KeyEnter, ms(20))
		if a.rt.Model().Phase != model.PhaseMenu {
			t.Fatalf("phase %d, want the title", a.rt.Model().Phase)
		}
		if !bytes.Equal(fileBytes(t, hub.SavePath), before) {
			t.Error("Save and quit to title rewrote the save")
		}
	})
	t.Run("abandon confirms", func(t *testing.T) {
		a, in := abandonableCombat()
		press(a, in, ebiten.KeyEscape, ms(0))
		for i := range 5 {
			press(a, in, ebiten.KeyDown, ms(10+i))
		}
		press(a, in, ebiten.KeyEnter, ms(20))
		menuIs(t, a, model.Menu{Open: true, Cursor: 5, Confirm: model.ConfirmAbandon})
		press(a, in, ebiten.KeyEnter, ms(520))
		if a.rt.Model().Phase != model.PhaseExpeditionEnded {
			t.Errorf("phase %d after Enter, want the results", a.rt.Model().Phase)
		}
	})
	t.Run("abandon confirms on numpad enter", func(t *testing.T) {
		a, in := abandonableCombat()
		press(a, in, ebiten.KeyEscape, ms(0))
		for i := range 5 {
			press(a, in, ebiten.KeyDown, ms(10+i))
		}
		press(a, in, ebiten.KeyEnter, ms(20))
		press(a, in, ebiten.KeyNumpadEnter, ms(520))
		if a.rt.Model().Phase != model.PhaseExpeditionEnded {
			t.Errorf("phase %d after numpad Enter, want the results", a.rt.Model().Phase)
		}
	})
	t.Run("exit", func(t *testing.T) {
		a, in := abandonableCombat()
		press(a, in, ebiten.KeyEscape, ms(0))
		press(a, in, ebiten.KeyUp, ms(10)) // wraps to Save and exit game
		press(a, in, ebiten.KeyEnter, ms(20))
		if !a.exit {
			t.Error("Enter on Save and exit game did not exit")
		}
	})
	t.Run("left right cycle resolution", func(t *testing.T) {
		a, in := abandonableCombat()
		press(a, in, ebiten.KeyEscape, ms(0))
		press(a, in, ebiten.KeyRight, ms(10))
		if got := a.rt.Model().Settings.ResolutionIndex; got != 1 {
			t.Errorf("ResolutionIndex %d after Right, want 1", got)
		}
		press(a, in, ebiten.KeyLeft, ms(20))
		if got := a.rt.Model().Settings.ResolutionIndex; got != 0 {
			t.Errorf("ResolutionIndex %d after Left, want 0", got)
		}
	})
}

func TestMenu_ConfirmGuard(t *testing.T) {
	a, in := abandonableCombat()
	press(a, in, ebiten.KeyEscape, ms(0))
	for i := range 5 {
		press(a, in, ebiten.KeyDown, ms(1+i))
	}
	press(a, in, ebiten.KeyEnter, ms(10))
	press(a, in, ebiten.KeyEnter, ms(110))
	if a.rt.Model().Menu.Confirm != model.ConfirmAbandon {
		t.Fatalf("Enter at +100 ms answered the confirm: %+v", a.rt.Model().Menu)
	}
	press(a, in, ebiten.KeyEnter, ms(460))
	if a.rt.Model().Phase != model.PhaseExpeditionEnded {
		t.Errorf("phase %d after Enter at +450 ms, want the results", a.rt.Model().Phase)
	}
}

// Y and N no longer answer a confirm (spec R): Enter and Backspace do.
func TestMenu_ConfirmIgnoresYN(t *testing.T) {
	a, in := abandonableCombat()
	press(a, in, ebiten.KeyEscape, ms(0))
	for i := range 5 {
		press(a, in, ebiten.KeyDown, ms(1+i))
	}
	press(a, in, ebiten.KeyEnter, ms(10))
	press(a, in, ebiten.KeyY, ms(500))
	press(a, in, ebiten.KeyN, ms(520))
	menuIs(t, a, model.Menu{Open: true, Cursor: 5, Confirm: model.ConfirmAbandon})
}

// Review Focus 4: a click on a menu row over a zone card acts only as the row.
func TestMenuClick_DoesNotReachScreen(t *testing.T) {
	_, hub := hubFixture()
	hub.Menu = model.Menu{Open: true}
	card := renderer.HitRegion{Rect: image.Rect(450, 380, 550, 400), Type: "card", Index: 0, DieIndex: -1} // under row 4
	a, in, msgs := partyApp(append(menuRegions(6), card), hub)
	clickAt(a, in, ebiten.MouseButtonLeft, rowPt(4))
	a.pollInput(t0)
	if a.rt.Model().Phase != model.PhaseMenu {
		t.Errorf("phase %d, want the title", a.rt.Model().Phase)
	}
	for _, m := range *msgs {
		if _, ok := m.(model.ZoneSelected); ok {
			t.Error("the click reached the zone card under the menu")
		}
	}
}

func TestMenuClick_SettingsRow(t *testing.T) {
	_, hub := hubFixture()
	hub.Menu = model.Menu{Open: true}
	a, in, _ := partyApp(menuRegions(6), hub)
	clickAt(a, in, ebiten.MouseButtonLeft, rowPt(1))
	a.pollInput(t0)
	m := a.rt.Model()
	if m.Menu.Cursor != 1 || !m.Settings.Fullscreen {
		t.Errorf("cursor %d fullscreen %v, want the Fullscreen row toggled on", m.Menu.Cursor, m.Settings.Fullscreen)
	}
}

// Review Focus 5: a press made before the menu opened never clicks in it.
func TestClickScope_MenuOpenedBetween(t *testing.T) {
	a, in := inputApp(panelCombat())
	a.hitRegions = menuRegions(7) // the same target under the press and the release: only the scope differs
	in.press(ebiten.MouseButtonLeft, rowPt(1))
	a.trackClicks()
	in.frame()
	in.key(ebiten.KeyEscape)
	a.pollInput(t0)
	menuIs(t, a, model.Menu{Open: true})
	in.frame()
	in.release(ebiten.MouseButtonLeft)
	a.trackClicks()
	a.pollInput(ms(10))
	if m := a.rt.Model(); m.Menu.Cursor != 0 || m.Settings.Fullscreen {
		t.Errorf("cursor %d fullscreen %v: the press before Escape clicked a menu row", m.Menu.Cursor, m.Settings.Fullscreen)
	}
}

// Review Focus 3: a double-click on New Campaign can't replace the save.
func TestTitle_NewCampaignConfirmGuard(t *testing.T) {
	setup := func(t *testing.T, save bool) (*App, *fakeInput) {
		t.Helper()
		a := titleApp(t)
		if save {
			writeUsableSave(t, a, 3)
			a.titleLoaded = false
			a.syncTitle()
		}
		in := newFakeInput()
		a.input, a.gameUI, a.hitRegions = in, &layout.GameUI{CenterRect: image.Rect(0, 0, 1000, 1000)}, titleCards
		return a, in
	}
	clickCard := func(a *App, in *fakeInput) {
		clickAt(a, in, ebiten.MouseButtonLeft, image.Pt(250, 50))
		a.pollInput(ms(0))
	}
	t.Run("over a save", func(t *testing.T) {
		a, in := setup(t, true)
		old := fileBytes(t, a.savePath)
		clickCard(a, in)
		menuIs(t, a, model.Menu{Confirm: model.ConfirmNewCampaign})
		a.hitRegions = confirmRegions
		in.frame()
		clickAt(a, in, ebiten.MouseButtonLeft, ptYes)
		a.pollInput(ms(100))
		if a.rt.Model().Phase != model.PhaseMenu || !bytes.Equal(fileBytes(t, a.savePath), old) {
			t.Fatalf("Yes at +100 ms: phase %d; the save must be untouched", a.rt.Model().Phase)
		}
		press(a, in, ebiten.KeyEnter, ms(450))
		if a.rt.Model().Phase != model.PhaseHub {
			t.Errorf("Enter at +450 ms: phase %d, want a new campaign in the hub", a.rt.Model().Phase)
		}
	})
	t.Run("no keeps the save", func(t *testing.T) {
		a, in := setup(t, true)
		clickCard(a, in)
		a.hitRegions = confirmRegions
		in.frame()
		clickAt(a, in, ebiten.MouseButtonLeft, ptNo)
		a.pollInput(ms(500))
		menuIs(t, a, model.Menu{})
		if a.rt.Model().Phase != model.PhaseMenu || !a.title.canContinue {
			t.Errorf("phase %d continue %v, want the title with its save", a.rt.Model().Phase, a.title.canContinue)
		}
	})
	t.Run("backspace keeps the save", func(t *testing.T) {
		a, in := setup(t, true)
		clickCard(a, in)
		press(a, in, ebiten.KeyBackspace, ms(500))
		menuIs(t, a, model.Menu{})
		if a.rt.Model().Phase != model.PhaseMenu || !a.title.canContinue {
			t.Errorf("phase %d continue %v, want the title with its save", a.rt.Model().Phase, a.title.canContinue)
		}
	})
	t.Run("no save starts at once", func(t *testing.T) {
		a, in := setup(t, false)
		clickCard(a, in)
		if a.rt.Model().Phase != model.PhaseHub {
			t.Errorf("phase %d, want the hub", a.rt.Model().Phase)
		}
	})
}

func TestMenuKeysText(t *testing.T) {
	for _, tc := range []struct {
		menu   model.Menu
		want   string
		wantOK bool
	}{
		{model.Menu{}, "", false},
		{model.Menu{Open: true}, "ESC=Close  UP/DN  L/R  ENTER", true},
		{model.Menu{Open: true, Confirm: model.ConfirmAbandon}, "ENTER=Yes  BKSP/ESC=No", true},
		{model.Menu{Confirm: model.ConfirmNewCampaign}, "ENTER=Yes  BKSP/ESC=No", true},
	} {
		if got, ok := menuKeysText(tc.menu); got != tc.want || ok != tc.wantOK {
			t.Errorf("menuKeysText(%+v) = %q %v, want %q %v", tc.menu, got, ok, tc.want, tc.wantOK)
		}
	}
}

// Final review Important 2: Save and exit game while the last save failed
// confirms before the game exits.
func TestMenu_ExitUnsavedConfirms(t *testing.T) {
	_, hub := hubFixture()
	hub.SavePath, hub.SaveNotice = "/p", "Could not save the campaign: disk full"
	a, in := screenApp(hub)
	press(a, in, ebiten.KeyEscape, ms(0))
	press(a, in, ebiten.KeyUp, ms(10)) // wraps to the exit
	press(a, in, ebiten.KeyEnter, ms(20))
	if a.exit || a.rt.Model().Menu.Confirm != model.ConfirmExitUnsaved {
		t.Fatalf("exit %v confirm %v, want the unsaved-exit confirm", a.exit, a.rt.Model().Menu.Confirm)
	}
	press(a, in, ebiten.KeyEnter, ms(520))
	if !a.exit {
		t.Error("Enter on the unsaved-exit confirm did not exit")
	}
}

// Final review minor 3: a click on a row index past the current rows (its
// region drawn before the rows shrank) does nothing and returns.
func TestMenuClick_StaleRowIndex(t *testing.T) {
	_, hub := hubFixture()
	hub.Menu = model.Menu{Open: true}
	a, in, _ := partyApp(menuRegions(9), hub)
	done := make(chan struct{})
	go func() {
		defer close(done)
		clickAt(a, in, ebiten.MouseButtonLeft, rowPt(8))
		a.pollInput(t0)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("a click on a stale row hangs")
	}
	if m := a.rt.Model(); m.Menu != (model.Menu{Open: true}) || m.Phase != model.PhaseHub {
		t.Errorf("menu %+v phase %d, want nothing done", m.Menu, m.Phase)
	}
}

// Final review minor 4: Enter acts on the row a cursor past the rows wraps
// to, the row the overlay marks.
func TestMenu_EnterWrapsCursorPastRows(t *testing.T) {
	_, hub := hubFixture()
	hub.Menu = model.Menu{Open: true, Cursor: 10} // 6 rows: wraps to 4, Save and quit to title
	a, in := screenApp(hub)
	press(a, in, ebiten.KeyEnter, t0)
	if a.rt.Model().Phase != model.PhaseMenu {
		t.Errorf("phase %d, want the title", a.rt.Model().Phase)
	}
}

// Final review minor 5: a double-click on a menu exit does not land its
// second click on the next screen's card.
func TestMenu_LeavingQuietsTheNextScreen(t *testing.T) {
	a, in := abandonableCombat()
	press(a, in, ebiten.KeyEscape, ms(0))
	for i := range 5 {
		press(a, in, ebiten.KeyDown, ms(1+i))
	}
	press(a, in, ebiten.KeyEnter, ms(10))
	press(a, in, ebiten.KeyEnter, ms(500))
	if a.rt.Model().Phase != model.PhaseExpeditionEnded {
		t.Fatalf("phase %d, want the results", a.rt.Model().Phase)
	}
	a.hitRegions = titleCards[:1]
	in.frame()
	clickAt(a, in, ebiten.MouseButtonLeft, image.Pt(50, 50))
	a.pollInput(ms(600))
	if a.rt.Model().Phase != model.PhaseExpeditionEnded {
		t.Fatalf("phase %d: a click 100 ms after Yes closed the results", a.rt.Model().Phase)
	}
	in.frame()
	clickAt(a, in, ebiten.MouseButtonLeft, image.Pt(50, 50))
	a.pollInput(ms(1000))
	if a.rt.Model().Phase != model.PhaseHub {
		t.Errorf("phase %d: a deliberate click did not close the results", a.rt.Model().Phase)
	}
}

// Final review minor 6: no unit is hovered under the menu.
func TestHover_NotUnderMenu(t *testing.T) {
	a, _ := inputApp(panelCombat())
	a.updateHoveredUnit() // the cursor at (0, 0) is over hero A
	if a.hoveredUnitID != "A" {
		t.Fatalf("fixture: hovered %q, want A", a.hoveredUnitID)
	}
	a.do(tea.KeyFor[model.MenuOpened](tea.ActionKey{}))
	a.updateHoveredUnit()
	if a.hoveredUnitID != "" {
		t.Errorf("hovered %q under the menu, want none", a.hoveredUnitID)
	}
}
