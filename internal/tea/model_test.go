package tea

import (
	"fmt"
	"testing"

	"wulfaz/internal/model"
)

func TestUpdate_CombatEnded_PlayerLoses(t *testing.T) {
	m := combatModel(1) // mid-expedition: a fall-through would open a reward screen

	newModel, cmd := m.Update(model.CombatEnded{Victor: model.VictorEnemy})

	if newModel.Phase != model.PhaseExpeditionEnded || newModel.Expedition.Outcome != model.OutcomeDefeated {
		t.Errorf("expected a defeated expedition, got phase %d outcome %d", newModel.Phase, newModel.Expedition.Outcome)
	}
	if cmd != nil {
		t.Error("expected nil command")
	}
}

func TestUpdate_CombatStarted(t *testing.T) {
	m := Model{
		Version:     1,
		Phase:       model.PhaseInterCombat,
		FightNumber: 1,
	}

	combat := model.CombatModel{
		Phase: model.CombatActive,
		Log:   []model.LogLine{{Text: "Fight 2 started"}},
	}

	newModel, cmd := m.Update(model.CombatStarted{Combat: combat})

	if newModel.Phase != model.PhaseCombat {
		t.Errorf("expected PhaseCombat, got %d", newModel.Phase)
	}
	if newModel.FightNumber != 2 {
		t.Errorf("expected FightNumber 2, got %d", newModel.FightNumber)
	}
	if newModel.Combat.Phase != model.CombatActive {
		t.Errorf("expected combat phase CombatActive")
	}
	// Wave 3: CombatStarted now returns StartNextRound cmd
	if cmd == nil {
		t.Error("expected StartNextRound command (Wave 3)")
	}
}

func TestAppendLogEntry_Bounded(t *testing.T) {
	// Create log at max capacity
	log := make([]model.LogLine, model.MaxLogEntries)
	for i := range log {
		log[i] = model.LogLine{Text: fmt.Sprintf("entry %d", i)}
	}

	newLog := appendLogEntry(log, "new entry")

	if len(newLog) != model.MaxLogEntries {
		t.Errorf("expected %d entries, got %d", model.MaxLogEntries, len(newLog))
	}
	// First entry should be pruned, last entry should be new
	if newLog[0].Text == "entry 0" {
		t.Error("oldest entry should have been pruned")
	}
	if newLog[len(newLog)-1].Text != "new entry" {
		t.Error("new entry should be at end")
	}
}

func TestAppendLogEntries_Bounded(t *testing.T) {
	log := make([]model.LogLine, model.MaxLogEntries-2)
	for i := range log {
		log[i] = model.LogLine{Text: fmt.Sprintf("entry %d", i)}
	}

	// Add 5 entries when only 2 slots available
	newLog := appendLogEntries(log, []string{"a", "b", "c", "d", "e"})

	if len(newLog) != model.MaxLogEntries {
		t.Errorf("expected %d entries, got %d", model.MaxLogEntries, len(newLog))
	}
	// Should keep most recent entries
	if newLog[len(newLog)-1].Text != "e" {
		t.Error("most recent entry should be 'e'")
	}
}

func TestAppendLogEntry_Immutable(t *testing.T) {
	original := []model.LogLine{{Text: "a"}, {Text: "b"}, {Text: "c"}}
	originalLen := len(original)

	newLog := appendLogEntry(original, "d")

	if len(original) != originalLen {
		t.Error("original slice should not be modified")
	}
	if len(newLog) != 4 {
		t.Errorf("new log should have 4 entries, got %d", len(newLog))
	}
}

func TestAppendLogEntries_Empty(t *testing.T) {
	original := []model.LogLine{{Text: "a"}, {Text: "b"}}
	newLog := appendLogEntries(original, []string{})

	// Should return same slice (optimization)
	if &original[0] != &newLog[0] {
		t.Error("empty entries should return original slice")
	}
}

// ===== Settings Menu Tests =====

func pausedModel() Model {
	return Model{
		Version:  1,
		Phase:    model.PhaseCombat,
		Combat:   model.CombatModel{Phase: model.CombatActive},
		Menu:     model.Menu{Open: true},
		Settings: model.DefaultSettings(),
	}
}

func TestMenuNavigated_Down(t *testing.T) {
	m := pausedModel()
	m, _ = m.Update(model.MenuNavigated{Delta: 1})
	if m.Menu.Cursor != 1 {
		t.Errorf("expected cursor 1, got %d", m.Menu.Cursor)
	}
}

func TestMenuNavigated_WrapDown(t *testing.T) {
	m := pausedModel()
	m.Menu.Cursor = len(MenuRows(m)) - 1
	m, _ = m.Update(model.MenuNavigated{Delta: 1})
	if m.Menu.Cursor != 0 {
		t.Errorf("expected cursor 0 (wrap), got %d", m.Menu.Cursor)
	}
}

func TestMenuNavigated_WrapUp(t *testing.T) {
	m := pausedModel()
	m.Menu.Cursor = 0
	m, _ = m.Update(model.MenuNavigated{Delta: -1})
	if m.Menu.Cursor != len(MenuRows(m))-1 {
		t.Errorf("expected cursor %d (wrap), got %d", len(MenuRows(m))-1, m.Menu.Cursor)
	}
}

func TestSettingValueCycled_ResolutionCycles(t *testing.T) {
	m := pausedModel()
	m.Menu.Cursor = 0
	m.Settings.ResolutionIndex = 0

	m, cmd := m.Update(model.SettingValueCycled{Delta: 1})
	if m.Settings.ResolutionIndex != 1 {
		t.Errorf("expected resolution index 1, got %d", m.Settings.ResolutionIndex)
	}
	if cmd != nil {
		t.Error("Update must not save settings (spec J); the app writes the file")
	}
}

func TestSettingValueCycled_ResolutionWraps(t *testing.T) {
	m := pausedModel()
	m.Menu.Cursor = 0
	m.Settings.ResolutionIndex = len(model.ResolutionPresets) - 1

	m, _ = m.Update(model.SettingValueCycled{Delta: 1})
	if m.Settings.ResolutionIndex != 0 {
		t.Errorf("expected resolution index 0 (wrap), got %d", m.Settings.ResolutionIndex)
	}
}

func TestSettingValueCycled_ResolutionWrapsBackward(t *testing.T) {
	m := pausedModel()
	m.Menu.Cursor = 0
	m.Settings.ResolutionIndex = 0

	m, _ = m.Update(model.SettingValueCycled{Delta: -1})
	if m.Settings.ResolutionIndex != len(model.ResolutionPresets)-1 {
		t.Errorf("expected resolution index %d (wrap), got %d", len(model.ResolutionPresets)-1, m.Settings.ResolutionIndex)
	}
}

func TestSettingValueCycled_FullscreenToggles(t *testing.T) {
	m := pausedModel()
	m.Menu.Cursor = 1
	m.Settings.Fullscreen = false

	m, _ = m.Update(model.SettingValueCycled{Delta: 1})
	if !m.Settings.Fullscreen {
		t.Error("expected fullscreen to be true")
	}

	m, _ = m.Update(model.SettingValueCycled{Delta: 1})
	if m.Settings.Fullscreen {
		t.Error("expected fullscreen to be false after second toggle")
	}
}

func TestSettingValueCycled_VSyncToggles(t *testing.T) {
	m := pausedModel()
	m.Menu.Cursor = 2

	orig := m.Settings.VSync
	m, _ = m.Update(model.SettingValueCycled{Delta: 1})
	if m.Settings.VSync == orig {
		t.Error("expected VSync to toggle")
	}
}

func TestSettingValueCycled_TargetButtonToggles(t *testing.T) {
	m := pausedModel()
	m.Menu.Cursor = 3

	for _, want := range []bool{true, false} {
		m, _ = m.Update(model.SettingValueCycled{Delta: 1})
		if m.Settings.TargetButton != want {
			t.Errorf("TargetButton = %v, want %v", m.Settings.TargetButton, want)
		}
	}
}

func TestEventLogLine(t *testing.T) {
	tests := []struct {
		name string
		ev   model.Event
		want string
	}{
		{"damage", model.Event{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 3}, "A -> e1: damage 3"},
		{"mana", model.Event{Kind: model.EventManaGained, TargetUnitID: "A", Value: 2}, "A +2 mana"},
		{"pips one side", model.Event{Kind: model.EventPipsChanged, TargetUnitID: "A", Face: 1, Value: 1}, "A side 2 +1"},
		{"pips all sides", model.Event{Kind: model.EventPipsChanged, TargetUnitID: "A", Face: model.AllFaces, Value: -1}, "A all sides -1"},
		{"blanked", model.Event{Kind: model.EventSideBlanked, TargetUnitID: "A", Face: 0}, "A side 1 blanked"},
		{"died", model.Event{Kind: model.EventDied, TargetUnitID: "e1"}, "e1 dies"},
		{"readied", model.Event{Kind: model.EventDieReadied, TargetUnitID: "A"}, "A's die is ready again"},
		{"status", model.Event{Kind: model.EventStatusGained, TargetUnitID: "e1", Status: model.StatusPoison, Value: 2}, "e1 gains poison 2"},
		{"status without a value", model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: model.StatusExert}, "h1 gains exert"},
		{"cleansed", model.Event{Kind: model.EventCleansed, TargetUnitID: "h1", Value: 2}, "h1 cleansed 2"},
		{"max hp", model.Event{Kind: model.EventMaxHealthGained, TargetUnitID: "h1", Value: 3}, "h1 +3 max hp"},
		{"status all blocked", model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: model.StatusPoison, Value: 2, Blocked: 2}, "h1's cleanse stops poison 2"},
		{"status partly blocked", model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: model.StatusPoison, Value: 3, Blocked: 2}, "h1 gains poison 1"},
		{"no-value status changes nothing", model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: model.StatusInflictPain, Blocked: 1}, "h1: inflict pain has no effect"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := eventLogLine("A", tt.ev); got != tt.want {
				t.Errorf("eventLogLine = %q, want %q", got, tt.want)
			}
		})
	}
}
