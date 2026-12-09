package app

import (
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

func TestFindUnit_PresentedAtGivenNow(t *testing.T) {
	entry := model.ScheduledAction{
		Seq: 1, SourceUnitID: "p1", PlayAt: 1e9,
		Targets: []model.ActionTarget{{UnitID: "e1", HealthBefore: 10}},
	}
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

// J1.13a: the rules end a fight at once; the app keeps showing the resolved
// fight until its schedule has played, then the model's current screen.
func TestPresenting_HoldsResolvedFightUntilScheduleEnds(t *testing.T) {
	entry := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 1e9}
	held := tea.Model{
		Version: 1, Phase: model.PhaseCombat,
		Combat: model.CombatModel{Phase: model.CombatResolved, Schedule: []model.ScheduledAction{entry}},
	}
	after := tea.Model{Version: 1, Phase: model.PhaseInterCombat}
	if got, ok := presenting(held, after, entry.End()-1); !ok || got.Phase != model.PhaseCombat {
		t.Error("before the schedule ends: not holding the fight")
	}
	if got, ok := presenting(held, after, entry.End()); ok || got.Phase != model.PhaseInterCombat {
		t.Error("at the schedule end: still holding")
	}
	next := tea.Model{Version: 1, Phase: model.PhaseCombat}
	if _, ok := presenting(held, next, entry.End()-1); ok {
		t.Error("holding over a combat in progress")
	}
	if _, ok := presenting(tea.Model{}, after, 0); ok {
		t.Error("holding with nothing held")
	}
}

func TestScheduleDone(t *testing.T) {
	entry := model.ScheduledAction{Seq: 1, SourceUnitID: "A", PlayAt: 1e9}
	if !scheduleDone(model.CombatModel{}, 0) {
		t.Error("empty schedule not done")
	}
	c := model.CombatModel{Schedule: []model.ScheduledAction{entry}}
	if scheduleDone(c, entry.End()-1) || !scheduleDone(c, entry.End()) {
		t.Error("done must flip at the last entry's End")
	}
}
