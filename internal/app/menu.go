package app

import (
	"time"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"

	"github.com/hajimehoshi/ebiten/v2"
)

// The pause menu's input (P3b): Escape opens one menu on every screen; while
// it or a confirm is up, only its keys and clicks act.

// confirmGuard is how long after a confirm appears its Yes is ignored, so a
// double-click can't answer a confirm unseen.
const confirmGuard = int64(400 * time.Millisecond)

// syncConfirm records when the app first sees a confirm appear: the clock of
// confirmGuard. Called before and after the frame's input.
func (a *App) syncConfirm(now int64) {
	c := a.shown().Menu.Confirm
	if c != a.seenConfirm {
		a.seenConfirm, a.confirmAt = c, now
	}
}

// menuUp reports whether the menu or a confirm is up in m.
func menuUp(m tea.Model) bool {
	return m.Menu.Open || m.Menu.Confirm != model.ConfirmNone
}

// escape is Escape on any screen. A confirm backs out; the open menu closes.
// In active combat it closes the panels, else cancels the end-turn prompt,
// else drops a selection; between fights and in the hub it cancels a drag.
// Otherwise it opens the menu. It never exits, leaves or abandons.
func (a *App) escape() {
	m := a.shown()
	switch {
	case m.Menu.Confirm != model.ConfirmNone:
		a.do(tea.KeyFor[model.ConfirmCanceled](tea.ActionKey{}))
		return
	case m.Menu.Open:
		a.do(tea.KeyFor[model.MenuClosed](tea.ActionKey{}))
		return
	}
	switch m.Phase {
	case model.PhaseCombat:
		if m.Combat.Phase == model.CombatActive && a.escapeCombat() {
			return
		}
	case model.PhaseInterCombat, model.PhaseHub:
		if m.ItemDrag.Active {
			a.do(tea.KeyFor[model.ItemDragCancelled](tea.ActionKey{}))
			return
		}
	case model.PhaseMenu, model.PhaseExpeditionEnded, model.PhaseCampaignWon:
	}
	a.do(tea.KeyFor[model.MenuOpened](tea.ActionKey{}))
}

// escapeCombat is Escape in active combat before the menu: it closes open
// panels, else cancels the end-turn prompt, else drops a selected spell or
// die. It reports whether it did any.
func (a *App) escapeCombat() bool {
	if topOpen(a.panels.stack) >= 0 {
		a.closePanels()
		return true
	}
	combat := a.shown().Combat
	if combat.EndTurnConfirmPending {
		return a.do(tea.KeyFor[model.EndTurnCanceled](tea.ActionKey{}))
	}
	if combat.SelectedSpell != "" && a.do(tea.KeyFor[model.SpellDeselected](tea.ActionKey{})) {
		return true
	}
	return combat.SelectedUnitID != "" && a.do(tea.KeyFor[model.DieDeselected](tea.ActionKey{}))
}

// pollMenuInput drives the open menu or a confirm at now: Up/Down move,
// Left/Right cycle a setting, Enter activates an action row; Enter (or
// numpad Enter) and Backspace answer a confirm (spec R). A left click on a
// row moves the cursor there and acts as Right on a setting or Enter on an
// action row; a click on Yes or No answers.
func (a *App) pollMenuInput(now int64) {
	in := a.in()
	if a.shown().Menu.Confirm != model.ConfirmNone {
		switch {
		case in.IsKeyJustPressed(ebiten.KeyEnter) || in.IsKeyJustPressed(ebiten.KeyNumpadEnter):
			a.confirmYes(now)
		case in.IsKeyJustPressed(ebiten.KeyBackspace):
			a.do(tea.KeyFor[model.ConfirmCanceled](tea.ActionKey{}))
		default:
			if i, ok := a.clickedRegion("confirm"); ok && i == 0 {
				a.confirmYes(now)
			} else if ok && i == 1 {
				a.do(tea.KeyFor[model.ConfirmCanceled](tea.ActionKey{}))
			}
		}
		return
	}

	switch {
	case in.IsKeyJustPressed(ebiten.KeyUp):
		a.do(tea.KeyFor[model.MenuNavigated](tea.ActionKey{Delta: -1}))
	case in.IsKeyJustPressed(ebiten.KeyDown):
		a.do(tea.KeyFor[model.MenuNavigated](tea.ActionKey{Delta: 1}))
	case in.IsKeyJustPressed(ebiten.KeyLeft):
		a.do(tea.KeyFor[model.SettingValueCycled](tea.ActionKey{Delta: -1}))
	case in.IsKeyJustPressed(ebiten.KeyRight):
		a.do(tea.KeyFor[model.SettingValueCycled](tea.ActionKey{Delta: 1}))
	case in.IsKeyJustPressed(ebiten.KeyEnter):
		a.activateMenuRow(a.menuRow())
	default:
		if i, ok := a.clickedRegion("menurow"); ok {
			a.clickMenuRow(i)
		}
	}
}

// menuRow is the row under the menu's cursor (tea.MenuCursor).
func (a *App) menuRow() model.MenuRow {
	m := a.shown()
	return tea.MenuRows(m)[tea.MenuCursor(m)]
}

// clickMenuRow moves the cursor to row i, one listed step at a time, then
// cycles a setting forward or activates an action row.
func (a *App) clickMenuRow(i int) {
	step := 1
	if i < a.shown().Menu.Cursor {
		step = -1
	}
	if i < 0 || i >= len(tea.MenuRows(a.shown())) {
		return // a region drawn before the rows changed
	}
	for a.shown().Menu.Cursor != i {
		if !a.do(tea.KeyFor[model.MenuNavigated](tea.ActionKey{Delta: step})) {
			return
		}
	}
	if row := a.menuRow(); row.IsSetting() {
		a.do(tea.KeyFor[model.SettingValueCycled](tea.ActionKey{Delta: 1}))
		return
	}
	a.activateMenuRow(a.menuRow())
}

// activateMenuRow is Enter on row: Save and quit to title, Abandon
// expedition (its confirm opens) or the exit. The game saves after every
// action, so quitting and exiting write nothing more; while the save is not
// on file (tea.Model.Unsaved) they confirm the loss first.
func (a *App) activateMenuRow(row model.MenuRow) {
	unsaved := a.shown().Unsaved()
	switch row {
	case model.MenuRowQuitToTitle:
		if unsaved {
			a.do(tea.KeyFor[model.QuitUnsavedRequested](tea.ActionKey{}))
			return
		}
		a.do(tea.KeyFor[model.CampaignLeft](tea.ActionKey{}))
	case model.MenuRowAbandon:
		a.do(tea.KeyFor[model.AbandonRequested](tea.ActionKey{}))
	case model.MenuRowExit:
		if unsaved {
			a.do(tea.KeyFor[model.ExitUnsavedRequested](tea.ActionKey{}))
			return
		}
		a.exit = true
	case model.MenuRowUnknown, model.MenuRowResolution, model.MenuRowFullscreen, model.MenuRowVSync, model.MenuRowTargetButton:
	}
}

// confirmYes answers the confirm up with Yes, unless it appeared less than
// confirmGuard before now.
func (a *App) confirmYes(now int64) {
	if now-a.confirmAt < confirmGuard {
		return
	}
	switch a.shown().Menu.Confirm {
	case model.ConfirmAbandon:
		a.do(tea.KeyFor[model.ExpeditionAbandoned](tea.ActionKey{}))
	case model.ConfirmNewCampaign:
		a.startCampaign()
	case model.ConfirmQuitUnsaved:
		a.do(tea.KeyFor[model.CampaignLeft](tea.ActionKey{}))
	case model.ConfirmExitUnsaved:
		a.exit = true
	case model.ConfirmNone:
	}
}

// clickedRegion reports the Index of the region of type typ the left
// button clicked this frame.
func (a *App) clickedRegion(typ string) (int, bool) {
	pt, ok := a.clicks.clicked(ebiten.MouseButtonLeft)
	if !ok {
		return 0, false
	}
	for _, r := range a.hitRegions {
		if r.Type == typ && pt.In(r.Rect) {
			return r.Index, true
		}
	}
	return 0, false
}

// menuKeysText is the keys line while the menu or a confirm is up; ok is
// false with neither.
func menuKeysText(menu model.Menu) (string, bool) {
	switch {
	case menu.Confirm != model.ConfirmNone:
		return "ENTER=Yes  BKSP/ESC=No", true
	case menu.Open:
		return "ESC=Close  UP/DN  L/R  ENTER", true
	}
	return "", false
}
