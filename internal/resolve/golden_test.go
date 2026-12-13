package resolve_test

import (
	"reflect"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// kwFace is a rolled die showing one face of type t, v pips and keywords ks.
func kwFace(t entity.DieType, v int, ks ...entity.Keyword) entity.RolledDie {
	return entity.RolledDie{Faces: []entity.DieFace{{Type: t, Value: v, Keywords: ks}}}
}

// hp is unit id's health in c.
func hp(c model.CombatModel, id string) int {
	a, _ := attr(c, id, "health")
	return a.Base
}

// eventsOn returns the events in evs whose target is id, in order.
func eventsOn(evs []model.Event, id string) []model.Event {
	var out []model.Event
	for _, ev := range evs {
		if ev.TargetUnitID == id {
			out = append(out, ev)
		}
	}
	return out
}

// countKind counts the events of kind k.
func countKind(evs []model.Event, k model.EventKind) int {
	n := 0
	for _, ev := range evs {
		if ev.Kind == k {
			n++
		}
	}
	return n
}

func TestResolve_Golden(t *testing.T) {
	t.Run("E1", func(t *testing.T) {
		// B and A at full, C damaged; the line is B, A, C so A has two neighbors.
		side := kwFace(entity.DieDamage, 1, entity.KeywordCleave, entity.KeywordBloodlust)
		c := combatWith(
			[]entity.Unit{unitWith("p1", 5, 5, 0), unitWith("p2", 5, 5, 0)},
			[]entity.Unit{unitWith("B", 5, 5, 0), unitWith("A", 5, 5, 0), unitWith("C", 3, 5, 0)},
			map[string]entity.RolledDie{"p1": side, "p2": entity.CopyRolledDie(side)},
		)
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "A"}))
		want := []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "A", Value: 2},
			{Kind: model.EventDamaged, TargetUnitID: "B", Value: 2},
			{Kind: model.EventDamaged, TargetUnitID: "C", Value: 2},
		}
		if !reflect.DeepEqual(evs, want) {
			t.Fatalf("events = %+v, want %+v", evs, want)
		}
		after := resolve.Apply(c, evs)
		if _, pips := resolve.CurrentPips(after, "p2"); pips != 4 {
			t.Errorf("second die pips = %d, want 4", pips)
		}
	})

	t.Run("E9", func(t *testing.T) {
		for _, row := range []struct {
			name           string
			shieldsBefore2 int
			want1, want2   int
			hpAfter2       int
			wantDeadAfter3 bool
		}{
			{"plain", 0, 2, 5, 3, true},
			{"shield absorbs the second die", 3, 2, 3, 8, false},
		} {
			t.Run(row.name, func(t *testing.T) {
				c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0), unitWith("p2", 5, 5, 0), unitWith("p3", 5, 5, 0)},
					[]entity.Unit{unitWith("M", 10, 10, 0)},
					map[string]entity.RolledDie{
						"p1": kwFace(entity.DieDamage, 2, entity.KeywordVulnerable),
						"p2": kwFace(entity.DieDamage, 3),
						"p3": kwFace(entity.DieDamage, 2),
					})
				use := func(id string) []model.Event {
					evs := resolve.Resolve(c, model.Action{SourceUnitID: id, TargetUnitID: "M"})
					c = resolve.Apply(c, evs)
					return evs
				}
				use("p1")
				if hp(c, "M") != 8 || c.Statuses["M"].Total(model.StatusVulnerable) != 2 {
					t.Fatalf("after die 1: hp %d vulnerable %d, want 8 and 2", hp(c, "M"), c.Statuses["M"].Total(model.StatusVulnerable))
				}
				if row.shieldsBefore2 > 0 {
					c = resolve.Apply(c, []model.Event{{Kind: model.EventShielded, TargetUnitID: "M", Value: row.shieldsBefore2}})
				}
				use("p2")
				if hp(c, "M") != row.hpAfter2 {
					t.Fatalf("after die 2: hp %d, want %d", hp(c, "M"), row.hpAfter2)
				}
				evs := use("p3")
				if got := countKind(evs, model.EventDied) == 1; got != row.wantDeadAfter3 {
					t.Errorf("die 3 kills: %v, want %v (events %+v)", got, row.wantDeadAfter3, evs)
				}
			})
		}
	})

	t.Run("E4", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
			map[string]entity.RolledDie{"p1": kwFace(entity.DieShield, 1, entity.KeywordManaGain, entity.KeywordGrowth)})
		wantUse, wantTotal := []int{1, 2, 3}, []int{1, 3, 6}
		for i := range 3 {
			evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "p1"}))
			gained := 0
			for _, ev := range evs {
				if ev.Kind == model.EventManaGained {
					gained += ev.Value
				}
			}
			c = resolve.Apply(c, evs)
			if gained != wantUse[i] || c.Mana != wantTotal[i] {
				t.Errorf("use %d: mana +%d (total %d), want +%d (total %d)", i+1, gained, c.Mana, wantUse[i], wantTotal[i])
			}
		}
	})

	t.Run("E7", func(t *testing.T) {
		side := kwFace(entity.DieDamage, 2, entity.KeywordCleave, entity.KeywordEngage, entity.KeywordSelfHeal)
		for _, row := range []struct {
			name           string
			l, t, r        int // starting hp of left, chosen, right (max 10)
			dl, dt, dr, sh int
		}{
			{"chosen full, sides damaged", 8, 10, 8, 2, 4, 2, 2},
			{"chosen damaged, left full", 10, 8, 8, 4, 2, 2, 2},
			{"all full", 10, 10, 10, 4, 4, 4, 4},
		} {
			t.Run(row.name, func(t *testing.T) {
				c := combatWith([]entity.Unit{unitWith("p1", 1, 10, 0)},
					[]entity.Unit{unitWith("L", row.l, 10, 0), unitWith("T", row.t, 10, 0), unitWith("R", row.r, 10, 0)},
					map[string]entity.RolledDie{"p1": side})
				evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "T"}))
				want := []model.Event{
					{Kind: model.EventDamaged, TargetUnitID: "T", Value: row.dt},
					{Kind: model.EventDamaged, TargetUnitID: "L", Value: row.dl},
					{Kind: model.EventDamaged, TargetUnitID: "R", Value: row.dr},
					{Kind: model.EventHealed, TargetUnitID: "p1", Value: row.sh},
				}
				if !reflect.DeepEqual(evs, want) {
					t.Errorf("events = %+v, want %+v", evs, want)
				}
			})
		}
	})

	t.Run("E10", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 50, 50, 0)},
			map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 30, entity.KeywordPain, entity.KeywordSelfHeal)})
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "e1"}))
		want := []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "p1", Value: 30},
			{Kind: model.EventHealed, TargetUnitID: "p1", Value: 30},
		}
		if got := eventsOn(evs, "p1"); !reflect.DeepEqual(got, want) {
			t.Errorf("source events = %+v, want %+v", got, want)
		}
		if countKind(evs, model.EventDied) != 0 {
			t.Errorf("a death in %+v", evs)
		}
		if got := hp(resolve.Apply(c, evs), "p1"); got != 5 {
			t.Errorf("hero hp = %d, want 5", got)
		}
	})

	t.Run("E11", func(t *testing.T) {
		c := queued([]entity.Unit{unitWith("p1", 4, 5, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
			map[string]entity.RolledDie{
				"p1": kwFace(entity.DieHeal, 1, entity.KeywordRescue),
				"e1": kwFace(entity.DieDamage, 4),
			},
			map[string]string{"e1": "p1"})
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "p1"}))
		if countKind(evs, model.EventDieReadied) != 1 {
			t.Fatalf("first use events = %+v, want a DieReadied", evs)
		}
		c = resolve.Apply(c, evs)
		if resolve.Project(c).Doomed("p1") {
			t.Error("hero still doomed after the rescue")
		}
		if evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "p1"})); countKind(evs, model.EventDieReadied) != 0 {
			t.Errorf("second use events = %+v, want no DieReadied", evs)
		}
	})

	t.Run("E12", func(t *testing.T) {
		c := queued([]entity.Unit{unitWith("p1", 1, 1, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
			map[string]entity.RolledDie{
				"p1": kwFace(entity.DieShield, 1, entity.KeywordRepel),
				"e1": kwFace(entity.DieDamage, 3),
			},
			map[string]string{"e1": "p1"})
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "p1"}))
		want := []model.Event{
			{Kind: model.EventShielded, TargetUnitID: "p1", Value: 1},
			{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 1},
		}
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
		if got := hp(resolve.Apply(c, evs), "p1"); got != 1 {
			t.Errorf("hero hp = %d, want 1", got)
		}
	})

	t.Run("E14", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)},
			[]entity.Unit{unitWith("A", 5, 5, 0), unitWith("B", 5, 5, 0), unitWith("C", 5, 5, 0)},
			map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 3, entity.KeywordCleave)})
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "B"}))
		if countKind(evs, model.EventDamaged) != 3 || countKind(evs, model.EventDied) != 0 || countKind(evs, model.EventDieReadied) != 0 {
			t.Fatalf("events = %+v, want three hits, no death, no ready", evs)
		}
		after := resolve.Apply(c, evs)
		for _, id := range []string{"A", "B", "C"} {
			if got := hp(after, id); got != 2 {
				t.Errorf("%s hp = %d, want 2", id, got)
			}
		}
	})
}

func TestResolve_NegativeHPDies(t *testing.T) {
	c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 50, 50, 0)},
		map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 30, entity.KeywordPain)})
	evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "e1"}))
	if n := countKind(eventsOn(evs, "p1"), model.EventDied); n != 1 {
		t.Fatalf("source deaths = %d in %+v, want 1", n, evs)
	}
	if got := hp(resolve.Apply(c, evs), "p1"); got != -25 {
		t.Errorf("hero hp = %d, want -25", got)
	}
}

func TestResolve_DeathLoop(t *testing.T) {
	run := func(heroHP, foeHP int, f entity.RolledDie) []model.Event {
		c := combatWith([]entity.Unit{unitWith("p1", heroHP, 5, 0)}, []entity.Unit{unitWith("e1", foeHP, 10, 0)},
			map[string]entity.RolledDie{"p1": f})
		return effects(resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: "e1"}))
	}
	t.Run("death keyword kills the source at full hp", func(t *testing.T) {
		evs := run(5, 10, kwFace(entity.DieDamage, 1, entity.KeywordDeath))
		if countKind(eventsOn(evs, "p1"), model.EventDied) != 1 {
			t.Errorf("events = %+v, want the source to die", evs)
		}
	})
	t.Run("guilt after a kill", func(t *testing.T) {
		evs := run(5, 3, kwFace(entity.DieDamage, 5, entity.KeywordGuilt))
		want := []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 5},
			{Kind: model.EventDied, TargetUnitID: "e1"},
			{Kind: model.EventDied, TargetUnitID: "p1"},
		}
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want %+v", evs, want)
		}
	})
	t.Run("guilt without a kill", func(t *testing.T) {
		evs := run(5, 10, kwFace(entity.DieDamage, 5, entity.KeywordGuilt))
		if countKind(evs, model.EventDied) != 0 {
			t.Errorf("events = %+v, want no death", evs)
		}
	})
	t.Run("rampage after a kill", func(t *testing.T) {
		evs := run(5, 3, kwFace(entity.DieDamage, 5, entity.KeywordRampage))
		if got := evs[len(evs)-1]; !reflect.DeepEqual(got, model.Event{Kind: model.EventDieReadied, TargetUnitID: "p1"}) {
			t.Errorf("last event = %+v, want DieReadied p1", got)
		}
	})
	t.Run("rampage without a kill", func(t *testing.T) {
		if evs := run(5, 10, kwFace(entity.DieDamage, 5, entity.KeywordRampage)); countKind(evs, model.EventDieReadied) != 0 {
			t.Errorf("events = %+v, want no ready", evs)
		}
	})
	t.Run("rampage source killed by its own pain", func(t *testing.T) {
		evs := run(2, 3, kwFace(entity.DieDamage, 5, entity.KeywordPain, entity.KeywordRampage))
		if countKind(evs, model.EventDieReadied) != 0 || countKind(evs, model.EventDied) != 2 {
			t.Errorf("events = %+v, want two deaths and no ready", evs)
		}
	})
	t.Run("a dead target takes nothing", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 0)},
			map[string]entity.RolledDie{"e1": kwFace(entity.DieDamage, 3, entity.KeywordSelfShield)})
		c = resolve.Apply(c, []model.Event{{Kind: model.EventDamaged, TargetUnitID: "p1", Value: 9}})
		evs := effects(resolve.Resolve(c, model.Action{SourceUnitID: "e1", TargetUnitID: "p1"}))
		want := []model.Event{{Kind: model.EventShielded, TargetUnitID: "e1", Value: 3}}
		if !reflect.DeepEqual(evs, want) {
			t.Errorf("events = %+v, want only the self shield", evs)
		}
	})
	t.Run("a dead source is inert", func(t *testing.T) {
		c := combatWith([]entity.Unit{unitWith("p1", 5, 5, 0)}, []entity.Unit{unitWith("e1", 10, 10, 0)},
			map[string]entity.RolledDie{"e1": kwFace(entity.DieDamage, 3)})
		c = resolve.Apply(c, []model.Event{{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 12}})
		if evs := resolve.Resolve(c, model.Action{SourceUnitID: "e1", TargetUnitID: "p1"}); evs != nil {
			t.Errorf("events = %+v, want none", evs)
		}
	})
}

// usesOn resolves len(targets) uses of p1's die in turn, folding each, and
// returns the damage each use dealt to its target.
func usesOn(c model.CombatModel, targets ...string) (model.CombatModel, []int) {
	var hits []int
	for _, tgt := range targets {
		evs := resolve.Resolve(c, model.Action{SourceUnitID: "p1", TargetUnitID: tgt})
		dealt := 0
		for _, ev := range eventsOn(evs, tgt) {
			if ev.Kind == model.EventDamaged {
				dealt += ev.Value
			}
		}
		hits = append(hits, dealt)
		c = resolve.Apply(c, evs)
	}
	return c, hits
}

func TestResolve_GoldenHistory(t *testing.T) {
	t.Run("E2", func(t *testing.T) {
		c := combatWith(
			[]entity.Unit{unitWith("p1", 5, 5, 0)},
			[]entity.Unit{unitWith("A", 5, 5, 0), unitWith("B", 5, 5, 0), unitWith("C", 5, 5, 0)},
			map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 1, entity.KeywordBloodlust, entity.KeywordQuadUse)},
		)
		got, hits := usesOn(c, "A", "A", "B", "C")
		if want := []int{1, 2, 2, 3}; !reflect.DeepEqual(hits, want) {
			t.Errorf("hits = %v, want %v", hits, want)
		}
		if hp(got, "A") != 2 {
			t.Errorf("A hp = %d, want 2 (down 3)", hp(got, "A"))
		}
		if len(got.History) != 4 {
			t.Errorf("History = %d entries, want 4", len(got.History))
		}
	})
	t.Run("E3", func(t *testing.T) {
		c := combatWith(
			[]entity.Unit{unitWith("p1", 5, 5, 0)},
			[]entity.Unit{unitWith("e1", 9, 9, 0)},
			map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 1, entity.KeywordEngage, entity.KeywordDoubleUse)},
		)
		got, hits := usesOn(c, "e1", "e1")
		if want := []int{2, 1}; !reflect.DeepEqual(hits, want) {
			t.Errorf("hits = %v, want %v", hits, want)
		}
		if hp(got, "e1") != 6 {
			t.Errorf("e1 hp = %d, want 6", hp(got, "e1"))
		}
	})
}
