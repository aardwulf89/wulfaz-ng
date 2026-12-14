package tea

import (
	"slices"

	"wulfaz/internal/model"
)

// The pause menu (spec P, P3b): one menu on every screen, built here. While
// it or a confirm is up, only its own inputs act.

// MenuRows lists the menu's rows in m, top to bottom: the settings rows,
// then Save and quit to title on the screens of a campaign in progress,
// Abandon expedition when the expedition can be abandoned, and the exit.
func MenuRows(m Model) []model.MenuRow {
	rows := []model.MenuRow{model.MenuRowResolution, model.MenuRowFullscreen, model.MenuRowVSync, model.MenuRowTargetButton}
	switch m.Phase {
	case model.PhaseHub, model.PhaseInterCombat, model.PhaseCombat, model.PhaseExpeditionEnded:
		rows = append(rows, model.MenuRowQuitToTitle)
	case model.PhaseMenu, model.PhaseCampaignWon:
	}
	if m.canAbandon() {
		rows = append(rows, model.MenuRowAbandon)
	}
	return append(rows, model.MenuRowExit)
}

// MenuCursor is the index of the row under the menu's cursor: the cursor
// wrapped into MenuRows, should the rows have shrunk under it. The overlay
// marks it and every input acts on it.
func MenuCursor(m Model) int {
	return wrap(m.Menu.Cursor, len(MenuRows(m)))
}

// menuRow is the row under the cursor (MenuCursor).
func (m Model) menuRow() model.MenuRow {
	return MenuRows(m)[MenuCursor(m)]
}

// wrap is i mod n, in [0, n).
func wrap(i, n int) int {
	return (i%n + n) % n
}

// blockedByMenu reports whether msg waits while the menu or a confirm is up:
// player input other than the menu's own. Results, setup and cheats pass.
func blockedByMenu(m Model, msg model.Msg) bool {
	if model.KindOf(msg) != model.KindInput {
		return false
	}
	switch m.Menu.Confirm {
	case model.ConfirmNone:
	case model.ConfirmAbandon:
		_, abandon := msg.(model.ExpeditionAbandoned)
		_, cancel := msg.(model.ConfirmCanceled)
		return !abandon && !cancel
	case model.ConfirmQuitUnsaved:
		_, leave := msg.(model.CampaignLeft)
		_, cancel := msg.(model.ConfirmCanceled)
		return !leave && !cancel
	case model.ConfirmNewCampaign, model.ConfirmExitUnsaved:
		_, cancel := msg.(model.ConfirmCanceled)
		return !cancel
	}
	if !m.Menu.Open {
		return false
	}
	switch msg.(type) {
	case model.MenuClosed, model.MenuNavigated, model.SettingValueCycled, model.CampaignLeft, model.AbandonRequested,
		model.QuitUnsavedRequested, model.ExitUnsavedRequested:
		return false
	default: // every other Input Msg waits for the menu to close
	}
	return true
}

func (m Model) handleMenuClosed() Model {
	if m.Menu.Open && m.Menu.Confirm == model.ConfirmNone {
		m.Menu = model.Menu{}
	}
	return m
}

func (m Model) handleMenuNavigated(msg model.MenuNavigated) Model {
	if m.Menu.Open && m.Menu.Confirm == model.ConfirmNone {
		m.Menu.Cursor = wrap(m.Menu.Cursor+msg.Delta, len(MenuRows(m)))
	}
	return m
}

// handleCampaignLeft is Save and quit to title: the file already holds the
// state after the last action, and the title writes nothing (P3a). While
// the save is not on file, it is Yes on the quit's confirm instead.
func (m Model) handleCampaignLeft() Model {
	asked := m
	asked.Menu.Confirm = model.ConfirmNone
	confirmed := m.Menu.Confirm == model.ConfirmQuitUnsaved
	if !asked.menuOffers(model.MenuRowQuitToTitle) || m.Unsaved() != confirmed {
		return m
	}
	return m.fresh()
}

// Unsaved reports whether a campaign is in progress whose last write
// failed, so its last state is not on file. Leaving or exiting then loses
// progress, so the menu confirms first (final review Important 2). With no
// SavePath (saving off, the sim, tests) nothing is ever saved, by design.
func (m Model) Unsaved() bool {
	switch m.Phase {
	case model.PhaseHub, model.PhaseInterCombat, model.PhaseCombat, model.PhaseExpeditionEnded:
		return m.SavePath != "" && m.SaveNotice != ""
	case model.PhaseMenu, model.PhaseCampaignWon:
	}
	return false
}

// handleLeaveUnsaved opens the confirm c for the menu's row while the save
// is not on file.
func (m Model) handleLeaveUnsaved(row model.MenuRow, c model.MenuConfirm) Model {
	if m.Unsaved() && m.menuOffers(row) {
		m.Menu.Confirm = c
	}
	return m
}

func (m Model) handleAbandonRequested() Model {
	if m.menuOffers(model.MenuRowAbandon) {
		m.Menu.Confirm = model.ConfirmAbandon
	}
	return m
}

// handleExpeditionAbandoned is yes on the Abandon confirm.
func (m Model) handleExpeditionAbandoned() (Model, model.Cmd) {
	if m.Menu.Confirm != model.ConfirmAbandon || !m.canAbandon() {
		return m, nil
	}
	m.Menu = model.Menu{}
	return m.endExpedition(model.OutcomeAbandoned, "")
}

func (m Model) handleConfirmCanceled() Model {
	m.Menu.Confirm = model.ConfirmNone
	return m
}

// handleNewCampaignRequested opens the New Campaign confirm on the title.
// The app sends it only over a usable save; yes on it is the app's
// CampaignStarted, whose fresh Model clears it.
func (m Model) handleNewCampaignRequested() Model {
	if m.Phase == model.PhaseMenu && m.Menu == (model.Menu{}) {
		m.Menu.Confirm = model.ConfirmNewCampaign
	}
	return m
}

// openMenu handles MenuOpened: the menu opens at its first row on any
// screen, but not over the end-turn prompt or an item drag (Escape clears
// those first), nor outside active combat during a fight.
func (m Model) openMenu() Model {
	switch {
	case m.Menu != (model.Menu{}),
		m.ItemDrag.Active,
		m.Phase == model.PhaseCombat && (m.Combat.Phase != model.CombatActive || m.Combat.EndTurnConfirmPending):
		return m
	}
	m.Menu = model.Menu{Open: true}
	return m
}

// menuOffers reports whether the open menu, with no confirm up, lists row.
func (m Model) menuOffers(row model.MenuRow) bool {
	return m.Menu.Open && m.Menu.Confirm == model.ConfirmNone && slices.Contains(MenuRows(m), row)
}

// cycleSetting handles SettingValueCycled on the settings row under the
// cursor. The app writes settings.kdl when it sees the change (spec J).
func (m Model) cycleSetting(delta int) Model {
	if !m.Menu.Open || m.Menu.Confirm != model.ConfirmNone {
		return m
	}
	settings := m.Settings
	switch m.menuRow() {
	case model.MenuRowResolution:
		n := len(model.ResolutionPresets)
		settings.ResolutionIndex = wrap(settings.ResolutionIndex+delta, n)
	case model.MenuRowFullscreen:
		settings.Fullscreen = !settings.Fullscreen
	case model.MenuRowVSync:
		settings.VSync = !settings.VSync
	case model.MenuRowTargetButton:
		settings.TargetButton = !settings.TargetButton
	case model.MenuRowUnknown, model.MenuRowQuitToTitle, model.MenuRowAbandon, model.MenuRowExit:
		return m
	}
	m.Settings = settings
	return m
}
