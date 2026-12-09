package app

import (
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

func TestFindUnit_PresentedAtGivenNow(t *testing.T) {
	entry := model.ScheduledAction{Seq: 1, SourceUnitID: "p1", PlayAt: 1e9,
		Targets: []model.ActionTarget{{UnitID: "e1", HealthBefore: 10}}}
	a := &App{rt: tea.NewRuntime(tea.Model{Version: 1, Phase: model.PhaseCombat, Combat: model.CombatModel{
		EnemyUnits: []entity.Unit{{ID: "e1", Attributes: map[string]core.Attribute{"health": {Name: "health", Base: 4}}}},
		Schedule:   []model.ScheduledAction{entry},
	}})}
	if got := a.findUnit("e1", entry.Impact()-1).Attributes["health"].Base; got != 10 {
		t.Errorf("before impact health = %d, want 10", got)
	}
	if got := a.findUnit("e1", entry.Impact()).Attributes["health"].Base; got != 4 {
		t.Errorf("at impact health = %d, want 4", got)
	}
	if got := a.rt.Model().Combat.EnemyUnits[0].Attributes["health"].Base; got != 4 {
		t.Errorf("model mutated: health = %d, want 4", got)
	}
}

func TestPresentationDoneGate(t *testing.T) {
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
			if got := tea.PresentationDone(tt.m, tt.now); got != tt.want {
				t.Errorf("PresentationDone = %v, want %v", got, tt.want)
			}
		})
	}
}
