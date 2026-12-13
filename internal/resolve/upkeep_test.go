package resolve_test

import (
	"reflect"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

func TestUpkeep(t *testing.T) {
	tick := func(id string) model.Event { return model.Event{Kind: model.EventUpkeepTicked, TargetUnitID: id} }
	dmg := func(id string, v int) model.Event {
		return model.Event{Kind: model.EventDamaged, TargetUnitID: id, Value: v}
	}
	one := func(u entity.Unit, st model.UnitStatus) model.CombatModel {
		c := combatWith([]entity.Unit{u}, nil, nil)
		c.Statuses = map[string]model.UnitStatus{u.ID: st}
		return c
	}
	t.Run("poison ignores shields", func(t *testing.T) {
		c := one(unitWith("h1", 5, 5, 3), model.UnitStatus{Poison: 2})
		evs := resolve.Upkeep(c)
		if want := []model.Event{dmg("h1", 2), tick("h1")}; !reflect.DeepEqual(evs, want) {
			t.Fatalf("events = %+v, want %+v", evs, want)
		}
		after := resolve.Apply(c, evs)
		if s, _ := attr(after, "h1", "shields"); hp(after, "h1") != 3 || s.Base != 3 {
			t.Errorf("hp %d shields %d, want 3 and 3", hp(after, "h1"), s.Base)
		}
	})
	t.Run("net regen heals", func(t *testing.T) {
		evs := resolve.Upkeep(one(unitWith("h1", 4, 8, 0), model.UnitStatus{Poison: 1, Regen: 3}))
		if want := []model.Event{{Kind: model.EventHealed, TargetUnitID: "h1", Value: 2}, tick("h1")}; !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	t.Run("net zero", func(t *testing.T) {
		evs := resolve.Upkeep(one(unitWith("h1", 4, 8, 0), model.UnitStatus{Poison: 2, Regen: 2}))
		if want := []model.Event{tick("h1")}; !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	t.Run("vulnerable doesn't add", func(t *testing.T) {
		st := model.UnitStatus{Poison: 2, Timed: []model.TimedStatus{{Kind: model.StatusVulnerable, Value: 3}}}
		evs := resolve.Upkeep(one(unitWith("h1", 5, 5, 0), st))
		if want := []model.Event{dmg("h1", 2), tick("h1")}; !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	t.Run("monsters first, deaths after all units", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("h1", 1, 5, 0), unitWith("h2", 5, 5, 0)},
			[]entity.Unit{unitWith("e1", 2, 5, 0), unitWith("e2", 5, 5, 0)}, nil)
		c.Statuses = map[string]model.UnitStatus{"h1": {Poison: 1}, "e1": {Poison: 3}}
		evs := resolve.Upkeep(c)
		want := []model.Event{
			dmg("e1", 3), tick("e1"), tick("e2"), dmg("h1", 1), tick("h1"), tick("h2"),
			{Kind: model.EventDied, TargetUnitID: "h1"},
			{Kind: model.EventDied, TargetUnitID: "e1"},
		}
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events =\n%+v\nwant\n%+v", evs, want)
		}
	})
	t.Run("dead units skipped", func(t *testing.T) {
		if evs := resolve.Upkeep(one(unitWith("h1", 0, 5, 0), model.UnitStatus{Poison: 2})); len(evs) != 0 {
			t.Errorf("events = %+v, want none", evs)
		}
	})
}
