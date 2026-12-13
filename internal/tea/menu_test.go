package tea

import (
	"reflect"
	"slices"
	"testing"

	"wulfaz/internal/model"
)

// abandonableCombat is commandModel inside an expedition that can be abandoned.
func abandonableCombat() Model {
	m := commandModel()
	m.Content, m.FightNumber = testContent(), 1
	m.Campaign = model.Campaign{ZoneID: "z1", HasSnapshot: true}
	return m
}

// victoryModel is hubModel after the win.
func victoryModel() Model {
	m := hubModel()
	m.Phase = model.PhaseCampaignWon
	return m
}

// menuOpen returns a builder that opens the menu on build's Model, its cursor on row.
func menuOpen(build func() Model, row model.MenuRow) func() Model {
	return func() Model {
		m := build()
		m.Menu = model.Menu{Open: true, Cursor: max(0, slices.Index(MenuRows(m), row))}
		return m
	}
}

func abandonConfirm() Model {
	m := menuOpen(abandonableCombat, model.MenuRowAbandon)()
	m.Menu.Confirm = model.ConfirmAbandon
	return m
}

func newCampaignConfirm() Model {
	m := titleModel()
	m.Menu.Confirm = model.ConfirmNewCampaign
	return m
}

var settingsRows = []model.MenuRow{model.MenuRowResolution, model.MenuRowFullscreen, model.MenuRowVSync, model.MenuRowTargetButton}

func rows(extra ...model.MenuRow) []model.MenuRow {
	return append(slices.Clone(settingsRows), extra...)
}

func TestMenuRows(t *testing.T) {
	tests := []struct {
		name string
		m    Model
		want []model.MenuRow
	}{
		{"hub", hubModel(), rows(model.MenuRowQuitToTitle, model.MenuRowExit)},
		{"between fights", interModel(model.ChoiceReward), rows(model.MenuRowQuitToTitle, model.MenuRowAbandon, model.MenuRowExit)},
		{"combat", abandonableCombat(), rows(model.MenuRowQuitToTitle, model.MenuRowAbandon, model.MenuRowExit)},
		{"boss reward screen", bossRewardModel(), rows(model.MenuRowQuitToTitle, model.MenuRowExit)},
		{"results", resultsModel(), rows(model.MenuRowQuitToTitle, model.MenuRowExit)},
		{"title", titleModel(), rows(model.MenuRowExit)},
		{"victory", victoryModel(), rows(model.MenuRowExit)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MenuRows(tt.m); !slices.Equal(got, tt.want) {
				t.Errorf("MenuRows = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMenuOpened_EveryScreen(t *testing.T) {
	for name, build := range map[string]func() Model{
		"title": titleModel, "hub": hubModel, "between fights": interReward,
		"combat": commandModel, "results": resultsModel, "victory": victoryModel,
	} {
		t.Run(name, func(t *testing.T) {
			got, _ := build().Update(model.MenuOpened{})
			if got.Menu != (model.Menu{Open: true}) {
				t.Errorf("Menu = %+v, want open at row 0", got.Menu)
			}
		})
	}
}

func TestMenuClosed(t *testing.T) {
	got, _ := menuOpen(hubModel, model.MenuRowExit)().Update(model.MenuClosed{})
	if got.Menu != (model.Menu{}) {
		t.Errorf("Menu = %+v, want closed", got.Menu)
	}
}

func TestMenuNavigated_Wraps(t *testing.T) {
	m := menuOpen(hubModel, model.MenuRowExit)() // cursor 5 of 6
	got, _ := m.Update(model.MenuNavigated{Delta: 1})
	if got.Menu.Cursor != 0 {
		t.Errorf("cursor = %d, want 0", got.Menu.Cursor)
	}
	got, _ = got.Update(model.MenuNavigated{Delta: -1})
	if got.Menu.Cursor != 5 {
		t.Errorf("cursor = %d, want 5", got.Menu.Cursor)
	}
}

func TestMenuNavigated_RowsShrank(t *testing.T) {
	m := hubModel()
	m.Menu = model.Menu{Open: true, Cursor: 7} // the hub has 6 rows
	got, _ := m.Update(model.MenuNavigated{Delta: 1})
	if got.Menu.Cursor != 2 {
		t.Errorf("cursor = %d, want 2", got.Menu.Cursor)
	}
}

func TestSettingValueCycled_OnlySettingsRows(t *testing.T) {
	got, _ := menuOpen(hubModel, model.MenuRowResolution)().Update(model.SettingValueCycled{Delta: 1})
	if got.Settings.ResolutionIndex != 1 {
		t.Errorf("ResolutionIndex = %d, want 1", got.Settings.ResolutionIndex)
	}
	if Accepts(menuOpen(hubModel, model.MenuRowQuitToTitle)(), model.SettingValueCycled{Delta: 1}) {
		t.Error("SettingValueCycled accepted on the Quit to title row")
	}
}

func TestCampaignLeft_FromMenu(t *testing.T) {
	for name, build := range map[string]func() Model{
		"hub": hubModel, "between fights": interReward, "combat": abandonableCombat, "results": resultsModel,
	} {
		t.Run(name, func(t *testing.T) {
			m := menuOpen(build, model.MenuRowQuitToTitle)()
			got, _ := m.Update(model.CampaignLeft{})
			if !reflect.DeepEqual(got, m.fresh()) {
				t.Errorf("CampaignLeft = phase %d menu %+v, want the fresh title", got.Phase, got.Menu)
			}
		})
	}
}

func TestAbandon_NeedsConfirm(t *testing.T) {
	m, _ := menuOpen(abandonableCombat, model.MenuRowAbandon)().Update(model.AbandonRequested{})
	if !m.Menu.Open || m.Menu.Confirm != model.ConfirmAbandon {
		t.Fatalf("Menu = %+v, want open with the Abandon confirm", m.Menu)
	}
	got, _ := m.Update(model.ExpeditionAbandoned{})
	if got.Phase != model.PhaseExpeditionEnded || got.Expedition.Outcome != model.OutcomeAbandoned {
		t.Errorf("phase %d outcome %d, want results after an abandon", got.Phase, got.Expedition.Outcome)
	}
	if got.Menu != (model.Menu{}) {
		t.Errorf("Menu = %+v, want closed", got.Menu)
	}
}

func TestConfirmCanceled(t *testing.T) {
	got, _ := abandonConfirm().Update(model.ConfirmCanceled{})
	if got.Menu.Confirm != model.ConfirmNone || !got.Menu.Open {
		t.Errorf("Menu = %+v, want open with no confirm", got.Menu)
	}
	got, _ = newCampaignConfirm().Update(model.ConfirmCanceled{})
	if got.Menu != (model.Menu{}) {
		t.Errorf("Menu = %+v, want closed", got.Menu)
	}
}

func TestNewCampaignRequested(t *testing.T) {
	m, _ := titleModel().Update(model.NewCampaignRequested{})
	if m.Menu.Confirm != model.ConfirmNewCampaign || m.Menu.Open {
		t.Fatalf("Menu = %+v, want the New Campaign confirm with the menu closed", m.Menu)
	}
	got, _ := m.Update(model.CampaignStarted{Seed: 1, Content: testContent(), Roster: damagedRoster()})
	if got.Phase != model.PhaseHub || got.Menu != (model.Menu{}) {
		t.Errorf("phase %d menu %+v, want the hub with no menu", got.Phase, got.Menu)
	}
}

func TestMenu_BlocksPlay(t *testing.T) {
	for name, build := range map[string]func() Model{
		"menu open":  menuOpen(commandModel, model.MenuRowResolution),
		"confirm up": abandonConfirm,
	} {
		t.Run(name, func(t *testing.T) {
			if Accepts(build(), model.DieLockToggled{UnitID: "A"}) {
				t.Error("DieLockToggled accepted")
			}
		})
	}
}

// Results and cheats are not player input: they land with the menu open.
func TestMenu_PassesResultsAndCheats(t *testing.T) {
	m := menuOpen(commandModel, model.MenuRowResolution)()
	for _, msg := range []model.Msg{model.FightWon{}, model.HealthSet{UnitID: "A", HP: 1}} {
		if !Accepts(m, msg) {
			t.Errorf("%T refused with the menu open", msg)
		}
	}
}

func actionKeys(m Model) []string {
	var out []string
	for _, a := range Actions(m, 0) {
		out = append(out, a.Label())
	}
	return out
}

func TestActions_Menu(t *testing.T) {
	tests := []struct {
		name string
		m    Model
		want []string
	}{
		{"abandon confirm", abandonConfirm(), []string{"ConfirmCanceled", "ExpeditionAbandoned"}},
		{"new campaign confirm", newCampaignConfirm(), []string{"ConfirmCanceled"}},
		{
			"menu on a setting", menuOpen(abandonableCombat, model.MenuRowVSync)(),
			[]string{"MenuClosed", "MenuNavigated -1", "MenuNavigated +1", "SettingValueCycled -1", "SettingValueCycled +1", "CampaignLeft", "AbandonRequested"},
		},
		{
			"menu on an action row", menuOpen(abandonableCombat, model.MenuRowExit)(),
			[]string{"MenuClosed", "MenuNavigated -1", "MenuNavigated +1", "CampaignLeft", "AbandonRequested"},
		},
		{"title", titleModel(), []string{"MenuOpened", "NewCampaignRequested"}},
		{"victory", victoryModel(), []string{"TitleReturned", "MenuOpened"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := actionKeys(tt.m); !slices.Equal(got, tt.want) {
				t.Errorf("Actions = %v, want %v", got, tt.want)
			}
		})
	}
	hub := actionKeys(hubModel())
	if !slices.Contains(hub, "MenuOpened") || slices.Contains(hub, "CampaignLeft") {
		t.Errorf("hub Actions = %v, want MenuOpened and no CampaignLeft", hub)
	}
	if slices.Contains(actionKeys(interReward()), "ExpeditionAbandoned") {
		t.Error("between fights lists ExpeditionAbandoned with no confirm")
	}
}

// Final review Important 2: while the last save failed, Save and quit to
// title confirms the loss first. With saving off (no SavePath) nothing is
// on file by design, and it leaves at once.
func TestCampaignLeft_UnsavedConfirms(t *testing.T) {
	saved := hubModel()
	saved.SavePath = "/p"
	saved.Menu = model.Menu{Open: true}
	failing := saved
	failing.SaveNotice = "Could not save the campaign: disk full"
	off := saved
	off.SavePath = ""
	for name, m := range map[string]Model{"saved": saved, "off": off} {
		if !Accepts(m, model.CampaignLeft{}) || Accepts(m, model.QuitUnsavedRequested{}) || Accepts(m, model.ExitUnsavedRequested{}) {
			t.Errorf("%s: want CampaignLeft at once and no unsaved confirm", name)
		}
	}
	off.SaveNotice = failing.SaveNotice // a notice without a file: still nothing to lose
	if !Accepts(off, model.CampaignLeft{}) {
		t.Error("off with a notice: CampaignLeft refused")
	}
	{
		m := failing
		t.Run("failing", func(t *testing.T) {
			if Accepts(m, model.CampaignLeft{}) {
				t.Fatal("CampaignLeft taken without a confirm")
			}
			m, _ = m.Update(model.QuitUnsavedRequested{})
			if m.Menu.Confirm != model.ConfirmQuitUnsaved {
				t.Fatalf("Confirm = %v, want ConfirmQuitUnsaved", m.Menu.Confirm)
			}
			if m, _ = m.Update(model.CampaignLeft{}); m.Phase != model.PhaseMenu {
				t.Errorf("phase %d after Yes, want the title", m.Phase)
			}
		})
	}
	m, _ := failing.Update(model.ExitUnsavedRequested{})
	if m.Menu.Confirm != model.ConfirmExitUnsaved || Accepts(m, model.CampaignLeft{}) {
		t.Errorf("exit confirm %v; CampaignLeft must wait", m.Menu.Confirm)
	}
}
