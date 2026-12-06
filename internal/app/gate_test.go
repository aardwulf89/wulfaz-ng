package app

import (
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

func TestShouldFinishPresentation(t *testing.T) {
	entry := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 1e9}
	gated := func(phase model.CombatPhase, schedule []model.ScheduledAction) tea.Model {
		return tea.Model{
			Version: 1,
			Phase:   model.PhaseCombat,
			Combat:  model.CombatModel{Phase: phase, Schedule: schedule},
		}
	}

	tests := []struct {
		name string
		m    tea.Model
		now  int64
		want bool
	}{
		{"empty schedule", gated(model.CombatActive, nil), entry.End(), false},
		{"before end", gated(model.CombatActive, []model.ScheduledAction{entry}), entry.End() - 1, false},
		{"paused", gated(model.CombatPaused, []model.ScheduledAction{entry}), entry.End(), false},
		{"not in combat", tea.Model{Version: 1, Phase: model.PhaseInterCombat,
			Combat: model.CombatModel{Phase: model.CombatActive, Schedule: []model.ScheduledAction{entry}}}, entry.End(), false},
		{"at end", gated(model.CombatActive, []model.ScheduledAction{entry}), entry.End(), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldFinishPresentation(tt.m, tt.now); got != tt.want {
				t.Errorf("shouldFinishPresentation = %v, want %v", got, tt.want)
			}
		})
	}
}
