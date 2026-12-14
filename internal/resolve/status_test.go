package resolve_test

import (
	"reflect"
	"slices"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// statusesOf is the StatusGained, Cleansed and MaxHealthGained events in evs.
func statusesOf(evs []model.Event) []model.Event {
	var out []model.Event
	for _, ev := range evs {
		if ev.Kind == model.EventStatusGained || ev.Kind == model.EventCleansed || ev.Kind == model.EventMaxHealthGained {
			out = append(out, ev)
		}
	}
	return out
}

func status(id string, k model.StatusKind, v int, skip bool) model.Event {
	return model.Event{Kind: model.EventStatusGained, TargetUnitID: id, Status: k, Value: v, SkipTick: skip}
}

func TestResolve_StatusKeywords(t *testing.T) {
	heroVsEnemy := func(side entity.RolledDie, heroHP, enemyShields int) model.CombatModel {
		return combatWith([]entity.Unit{unitWith("h1", heroHP, 5, 0), unitWith("h2", 5, 5, 0)},
			[]entity.Unit{unitWith("e1", 10, 10, enemyShields), unitWith("e2", 10, 10, 0), unitWith("e3", 10, 10, 0)},
			map[string]entity.RolledDie{"h1": side, "e1": side})
	}
	t.Run("poison per target", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieDamage, 2, entity.KeywordEngage, entity.KeywordPoison), 5, 0)
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"}))
		want := []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 4}, status("e1", model.StatusPoison, 4, false)}
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	t.Run("lands through shields", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieDamage, 2, entity.KeywordPoison), 5, 5)
		got := statusesOf(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"}))
		if want := []model.Event{status("e1", model.StatusPoison, 2, false)}; !reflect.DeepEqual(got, want) {
			t.Errorf("statuses = %+v, want %+v", got, want)
		}
	})
	t.Run("cleave each its own", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieDamage, 2, entity.KeywordCleave, entity.KeywordWeaken), 5, 0)
		got := statusesOf(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e2"}))
		want := []model.Event{
			status("e2", model.StatusWeaken, 2, false), status("e1", model.StatusWeaken, 2, false), status("e3", model.StatusWeaken, 2, false),
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("statuses = %+v, want %+v", got, want)
		}
	})
	t.Run("vitality after heal", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieHeal, 3, entity.KeywordVitality), 4, 0)
		after := resolve.Apply(c, resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "h1"}))
		mh, _ := attr(after, "h1", "max_health")
		if hp(after, "h1") != 5 || mh.Base != 8 {
			t.Errorf("health %d max %d, want 5 and 8", hp(after, "h1"), mh.Base)
		}
	})
	t.Run("cleanse removes", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieHeal, 2, entity.KeywordCleanse), 5, 0)
		c.Statuses = map[string]model.UnitStatus{"h2": {Poison: 3}}
		after := resolve.Apply(c, resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "h2"}))
		if got := after.Statuses["h2"].Poison; got != 1 {
			t.Errorf("poison = %d, want 1", got)
		}
	})
	t.Run("self cleanse first", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieDamage, 2, entity.KeywordSelfCleanse), 5, 0)
		c.Statuses = map[string]model.UnitStatus{"h1": {Timed: []model.TimedStatus{{Kind: model.StatusWeaken, Value: 1}}}}
		c.RolledDice["h1"] = kwFace(entity.DieDamage, 3, entity.KeywordSelfCleanse) // weakened to 2
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"}))
		want := []model.Event{
			{Kind: model.EventCleansed, TargetUnitID: "h1", Value: 2},
			{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 2},
		}
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	monsterOnHero := func(k entity.Keyword) []model.Event {
		c := heroVsEnemy(kwFace(entity.DieDamage, 2, k), 5, 0)
		return statusesOf(resolve.Resolve(c, model.Action{SourceUnitID: "e1", TargetUnitID: "h1"}))
	}
	t.Run("monster weaken skips", func(t *testing.T) {
		if got, want := monsterOnHero(entity.KeywordWeaken), []model.Event{status("h1", model.StatusWeaken, 2, true)}; !reflect.DeepEqual(got, want) {
			t.Errorf("statuses = %+v, want %+v", got, want)
		}
	})
	t.Run("monster inflict skips", func(t *testing.T) {
		if got, want := monsterOnHero(entity.KeywordInflictPain), []model.Event{status("h1", model.StatusInflictPain, 0, true)}; !reflect.DeepEqual(got, want) {
			t.Errorf("statuses = %+v, want %+v", got, want)
		}
	})
	t.Run("monster vulnerable doesn't skip", func(t *testing.T) {
		if got, want := monsterOnHero(entity.KeywordVulnerable), []model.Event{status("h1", model.StatusVulnerable, 2, false)}; !reflect.DeepEqual(got, want) {
			t.Errorf("statuses = %+v, want %+v", got, want)
		}
	})
	t.Run("hero boost doesn't skip", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieHeal, 1, entity.KeywordBoost), 5, 0)
		got := statusesOf(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "h2"}))
		if want := []model.Event{status("h2", model.StatusBoost, 1, false)}; !reflect.DeepEqual(got, want) {
			t.Errorf("statuses = %+v, want %+v", got, want)
		}
	})
	t.Run("exert", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieDamage, 3, entity.KeywordExert), 5, 0)
		got := statusesOf(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"}))
		if want := []model.Event{status("h1", model.StatusExert, 0, true)}; !reflect.DeepEqual(got, want) {
			t.Errorf("statuses = %+v, want %+v", got, want)
		}
	})
	t.Run("exert on a stasis side", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieDamage, 3, entity.KeywordStasis, entity.KeywordExert), 5, 0)
		got := statusesOf(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"}))
		if want := []model.Event{status("h1", model.StatusExert, 0, true)}; !reflect.DeepEqual(got, want) {
			t.Errorf("statuses = %+v, want %+v", got, want)
		}
	})
	t.Run("duplicate", func(t *testing.T) {
		side := kwFace(entity.DieDamage, 2, entity.KeywordDuplicate, entity.KeywordCleave)
		c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0), unitWith("h2", 5, 5, 0), unitWith("h3", 0, 5, 0), unitWith("h4", 5, 5, 0)},
			[]entity.Unit{unitWith("e1", 10, 10, 0)}, map[string]entity.RolledDie{"h1": side})
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"}))
		copyFace := entity.DieFace{Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordDuplicate, entity.KeywordCleave}}
		var want []model.Event
		for _, id := range []string{"h1", "h2", "h4"} {
			ev := status(id, model.StatusDuplicate, 0, false)
			ev.CopyFace = copyFace
			want = append(want, ev)
		}
		want = append(want, model.Event{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 2})
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events =\n%+v\nwant\n%+v", evs, want)
		}
	})
	t.Run("inflict pain on use", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieDamage, 3), 5, 0)
		c.Statuses = map[string]model.UnitStatus{"h1": {Timed: []model.TimedStatus{{Kind: model.StatusInflictPain}}}}
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"}))
		want := []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 3},
			{Kind: model.EventDamaged, TargetUnitID: "h1", Value: 3},
		}
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	t.Run("inflict death kills", func(t *testing.T) {
		c := heroVsEnemy(kwFace(entity.DieDamage, 1, entity.KeywordRampage), 5, 0)
		c.Statuses = map[string]model.UnitStatus{"h1": {Timed: []model.TimedStatus{{Kind: model.StatusInflictDeath}}}}
		evs := resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"})
		if !slices.ContainsFunc(evs, func(ev model.Event) bool { return ev.Kind == model.EventDied && ev.TargetUnitID == "h1" }) {
			t.Errorf("events = %+v, want h1 to die", evs)
		}
	})
}

func TestResolve_Vulnerable(t *testing.T) {
	vuln := func(v int) map[string]model.UnitStatus {
		return map[string]model.UnitStatus{"e1": {Timed: []model.TimedStatus{{Kind: model.StatusVulnerable, Value: v}}}}
	}
	t.Run("bonus after shields", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 1)},
			map[string]entity.RolledDie{"h1": kwFace(entity.DieDamage, 3)})
		c.Statuses = vuln(2)
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"}))
		if want := []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 5, ShieldAbsorbed: 1}}; !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	t.Run("no bonus when absorbed", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 3)},
			map[string]entity.RolledDie{"h1": kwFace(entity.DieDamage, 3)})
		c.Statuses = vuln(2)
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"}))
		if want := []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 3, ShieldAbsorbed: 3}}; !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	t.Run("repel gets it", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0), unitWith("h2", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 0)},
			map[string]entity.RolledDie{"h1": kwFace(entity.DieShield, 1, entity.KeywordRepel), "e1": kwFace(entity.DieDamage, 2)})
		c.EnemyTargets = map[string]string{"e1": "h2"}
		c.Statuses = vuln(2)
		evs := eventsOn(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "h2"}), "e1")
		if want := []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 3}}; !reflect.DeepEqual(evs, want) {
			t.Errorf("events on e1 = %+v, want %+v", evs, want)
		}
	})
	t.Run("not on the placing side's own damage hit", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 0)},
			map[string]entity.RolledDie{"h1": kwFace(entity.DieDamage, 2, entity.KeywordVulnerable, entity.KeywordDamage)})
		evs := eventsOn(effects(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"})), "e1")
		want := []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 2},
			status("e1", model.StatusVulnerable, 2, false),
			{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 2},
		}
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events on e1 = %+v, want %+v", evs, want)
		}
	})
	t.Run("repel skips a blanked attacker", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0), unitWith("h2", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 0)},
			map[string]entity.RolledDie{"h1": kwFace(entity.DieShield, 1, entity.KeywordRepel), "e1": kwFace(entity.DieDamage, 2)})
		c.EnemyTargets = map[string]string{"e1": "h2"}
		c.Statuses = map[string]model.UnitStatus{"e1": {Petrified: []int{0}}}
		if evs := eventsOn(effects(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "h2"})), "e1"); len(evs) != 0 {
			t.Errorf("events on e1 = %+v, want none: its side is blank", evs)
		}
	})
	t.Run("pain doesn't", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 0)},
			map[string]entity.RolledDie{"h1": kwFace(entity.DieDamage, 2, entity.KeywordPain)})
		c.Statuses = map[string]model.UnitStatus{"h1": {Timed: []model.TimedStatus{{Kind: model.StatusVulnerable, Value: 2}}}}
		evs := eventsOn(effects(resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"})), "h1")
		if want := []model.Event{{Kind: model.EventDamaged, TargetUnitID: "h1", Value: 2}}; !reflect.DeepEqual(evs, want) {
			t.Errorf("events on h1 = %+v, want %+v", evs, want)
		}
	})
}

func TestResolve_RecordOnly(t *testing.T) {
	enemyWith := func(side entity.RolledDie, st model.UnitStatus, hpE int) model.CombatModel {
		c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0)}, []entity.Unit{unitWith("e1", hpE, 5, 0)},
			map[string]entity.RolledDie{"e1": side})
		c.Statuses = map[string]model.UnitStatus{"e1": st}
		c.EnemyTargets = map[string]string{"e1": "h1"}
		return c
	}
	weak2 := model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusWeaken, Value: 2}}}
	t.Run("weakened to 0", func(t *testing.T) {
		c := enemyWith(kwFace(entity.DieDamage, 2, entity.KeywordSelfShield), weak2, 5)
		evs := resolve.Resolve(c, resolve.EnemyAction(c, "e1"))
		want := []model.Event{{Kind: model.EventDieUsed, TargetUnitID: "e1", Value: 0, Keywords: []entity.Keyword{entity.KeywordSelfShield}, ChosenTargetID: "h1"}}
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	t.Run("blanked", func(t *testing.T) {
		c := enemyWith(kwFace(entity.DieDamage, 2, entity.KeywordSelfShield), model.UnitStatus{Petrified: []int{0}}, 5)
		evs := resolve.Resolve(c, resolve.EnemyAction(c, "e1"))
		want := []model.Event{{Kind: model.EventDieUsed, TargetUnitID: "e1", ChosenTargetID: "h1"}}
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	t.Run("dead enemy", func(t *testing.T) {
		c := enemyWith(kwFace(entity.DieDamage, 2), weak2, 0)
		if evs := resolve.Resolve(c, resolve.EnemyAction(c, "e1")); len(evs) != 0 {
			t.Errorf("events = %+v, want none", evs)
		}
	})
}

func TestEnemyAction_BlankKeepsCommitment(t *testing.T) {
	c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
		map[string]entity.RolledDie{"e1": kwFace(entity.DieDamage, 2)})
	c.Statuses = map[string]model.UnitStatus{"e1": {Petrified: []int{0}}}
	c.EnemyTargets = map[string]string{"e1": "h1"}
	if got := resolve.EnemyAction(c, "e1"); got.TargetUnitID != "h1" {
		t.Errorf("target = %q, want h1", got.TargetUnitID)
	}
}

// A status event says how much of it the target's cleanse budget withholds,
// and a no-value status that changes nothing says so (Q4 final review 1).
func TestResolve_StatusBlocked(t *testing.T) {
	vs := func(side entity.RolledDie, st model.UnitStatus) model.CombatModel {
		c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 0)},
			map[string]entity.RolledDie{"e1": side})
		c.Statuses = map[string]model.UnitStatus{"h1": st}
		return c
	}
	for _, tc := range []struct {
		name string
		side entity.RolledDie
		st   model.UnitStatus
		want model.Event
	}{
		{
			"poison all blocked", kwFace(entity.DieDamage, 2, entity.KeywordPoison),
			model.UnitStatus{Cleanse: model.CleanseBudget{Poison: 5}},
			model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: model.StatusPoison, Value: 2, Blocked: 2},
		},
		{
			"poison partly blocked", kwFace(entity.DieDamage, 3, entity.KeywordPoison),
			model.UnitStatus{Cleanse: model.CleanseBudget{Poison: 2}},
			model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: model.StatusPoison, Value: 3, Blocked: 2},
		},
		{
			"inflict blocked", kwFace(entity.DieDamage, 2, entity.KeywordInflictPain),
			model.UnitStatus{Cleanse: model.CleanseBudget{Inflict: 1}},
			model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: model.StatusInflictPain, SkipTick: true, Blocked: 1},
		},
		{
			"inflict repeated", kwFace(entity.DieDamage, 2, entity.KeywordInflictPain),
			model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusInflictPain}}},
			model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: model.StatusInflictPain, SkipTick: true, Blocked: 1},
		},
		{
			"weaken lands", kwFace(entity.DieDamage, 2, entity.KeywordWeaken),
			model.UnitStatus{},
			model.Event{Kind: model.EventStatusGained, TargetUnitID: "h1", Status: model.StatusWeaken, Value: 2, SkipTick: true},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := statusesOf(resolve.Resolve(vs(tc.side, tc.st), model.Action{SourceUnitID: "e1", TargetUnitID: "h1"}))
			if len(got) != 1 || !reflect.DeepEqual(got[0], tc.want) {
				t.Errorf("statuses = %+v, want [%+v]", got, tc.want)
			}
		})
	}
}

// Duplicate's copy leaves out the user's own turn-scoped deltas and
// inflicts: each holder applies its own once (Q4 fact 13, final review 2).
func TestResolve_DuplicateCopyWithoutStatuses(t *testing.T) {
	side := kwFace(entity.DieDamage, 2, entity.KeywordDuplicate)
	c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0), unitWith("h2", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 0)},
		map[string]entity.RolledDie{"h1": side, "h2": side})
	c.Statuses = map[string]model.UnitStatus{"h1": {Timed: []model.TimedStatus{
		{Kind: model.StatusBoost, Value: 2}, {Kind: model.StatusInflictPain},
	}}}
	after := resolve.Apply(c, resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "e1"}))
	k := func(ks ...entity.Keyword) []entity.Keyword { return ks }
	for id, want := range map[string]entity.DieFace{
		"h1": {Type: entity.DieDamage, Value: 4, Keywords: k(entity.KeywordDuplicate, entity.KeywordPain)},
		"h2": {Type: entity.DieDamage, Value: 2, Keywords: k(entity.KeywordDuplicate)},
	} {
		got := resolve.EffectiveFaces(after, id)[0]
		if got.Type != want.Type || got.Value != want.Value || !slices.Equal(got.Keywords, want.Keywords) {
			t.Errorf("%s side = %+v, want %+v", id, got, want)
		}
	}
}
