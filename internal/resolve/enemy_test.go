package resolve_test

import (
	"maps"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// monster is a single-face enemy id with a damage side of v pips and ks.
type monster struct {
	id  string
	v   int
	kws []entity.Keyword
}

// targetingCombat lines up heroes (id, hp; max 5) against monsters. queued
// commits earlier monsters' attacks: monster id → hero id.
func targetingCombat(heroes map[string]int, order []string, monsters []monster, queued map[string]string) model.CombatModel {
	var hs []entity.Unit
	for _, id := range order {
		hs = append(hs, unitWith(id, heroes[id], 5, 0))
	}
	var ms []entity.Unit
	dice := map[string]entity.RolledDie{}
	for _, m := range monsters {
		ms = append(ms, unitWith(m.id, 9, 9, 0))
		dice[m.id] = kwFace(entity.DieDamage, m.v, m.kws...)
	}
	c := combatWith(hs, ms, dice)
	c.EnemyTargets = maps.Clone(queued)
	if c.EnemyTargets == nil {
		c.EnemyTargets = map[string]string{}
	}
	return c
}

func TestChooseEnemyTarget_Golden(t *testing.T) {
	order := []string{"H1", "H2", "H3"}
	t.Run("E17", func(t *testing.T) {
		c := targetingCombat(map[string]int{"H1": 3, "H2": 5, "H3": 5}, order,
			[]monster{{"M1", 4, nil}, {"M2", 3, nil}, {"M3", 3, nil}}, nil)
		steps := []struct {
			id   string
			roll int
			want string
		}{{"M1", 0, "H1"}, {"M2", 0, "H2"}, {"M3", 1, "H3"}}
		for _, s := range steps {
			got := resolve.ChooseEnemyTarget(c, s.id, s.roll)
			if got != s.want {
				t.Fatalf("%s picked %s, want %s", s.id, got, s.want)
			}
			c.EnemyTargets[s.id] = got
		}
		// M3 with roll 0 would take H2, projected at 2: H1 is the only exclusion.
		c.EnemyTargets = map[string]string{"M1": "H1", "M2": "H2"}
		if got := resolve.ChooseEnemyTarget(c, "M3", 0); got != "H2" {
			t.Errorf("M3 roll 0 picked %s, want H2", got)
		}
	})

	t.Run("E18", func(t *testing.T) {
		c := targetingCombat(map[string]int{"H1": 2, "H2": 2, "H3": 2}, order,
			[]monster{{"A", 5, nil}, {"B", 5, nil}, {"C", 5, nil}, {"M", 1, nil}},
			map[string]string{"A": "H1", "B": "H2", "C": "H3"})
		for roll, want := range []string{"H1", "H2", "H3"} {
			if got := resolve.ChooseEnemyTarget(c, "M", roll); got != want {
				t.Errorf("roll %d picked %s, want %s", roll, got, want)
			}
		}
	})

	t.Run("E19", func(t *testing.T) {
		cl := []entity.Keyword{entity.KeywordCleave}
		four := []string{"H1", "H2", "H3", "H4"}
		hp := map[string]int{"H1": 5, "H2": 5, "H3": 5, "H4": 5}
		c := targetingCombat(hp, four, []monster{{"K", 9, nil}, {"M", 1, cl}}, map[string]string{"K": "H1"})
		if got := resolve.ChooseEnemyTarget(c, "M", 7); got != "H3" {
			t.Errorf("pass 1 picked %s, want H3", got)
		}

		dead := map[string]int{"H1": 5, "H2": 5, "H3": 5, "H4": 0}
		c = targetingCombat(dead, four, []monster{{"K", 9, nil}, {"M", 1, cl}}, map[string]string{"K": "H1"})
		if got := resolve.ChooseEnemyTarget(c, "M", 7); got != "H2" {
			t.Errorf("H4 dead: pass 2 picked %s, want H2", got)
		}

		c = targetingCombat(hp, four, []monster{{"K", 9, nil}, {"J", 9, nil}, {"M", 1, cl}},
			map[string]string{"K": "H1", "J": "H4"})
		for roll, want := range []string{"H2", "H3"} {
			if got := resolve.ChooseEnemyTarget(c, "M", roll); got != want {
				t.Errorf("H4 projected dead, roll %d: pass 2 picked %s, want %s (ruling 10)", roll, got, want)
			}
		}

		two := map[string]int{"H1": 0, "H2": 5, "H3": 5}
		c = targetingCombat(two, order, []monster{{"M", 1, cl}}, nil)
		for roll, want := range []string{"H2", "H3"} {
			if got := resolve.ChooseEnemyTarget(c, "M", roll); got != want {
				t.Errorf("two living, roll %d: pass 3 picked %s, want %s", roll, got, want)
			}
		}
	})

	t.Run("E20", func(t *testing.T) {
		el := []entity.Keyword{entity.KeywordEliminate}
		c := targetingCombat(map[string]int{"H1": 5, "H2": 4, "H3": 5}, order,
			[]monster{{"M", 1, el}}, nil)
		c.PlayerUnits[2] = unitWith("H3", 6, 6, 0)
		c.Statuses = map[string]model.UnitStatus{"H1": {Poison: 2}, "H2": {Regen: 3}}
		if got := resolve.ChooseEnemyTarget(c, "M", 0); got != "H1" {
			t.Errorf("eliminate picked %s, want H1 (projected 3 after poison; H2 4, regen excluded)", got)
		}

		c = targetingCombat(map[string]int{"H1": 5, "H2": 4, "H3": 5}, order,
			[]monster{{"P", 6, nil}, {"M", 1, el}}, map[string]string{"P": "H2"})
		if got := resolve.ChooseEnemyTarget(c, "M", 0); got != "H2" {
			t.Errorf("eliminate picked %s, want H2 (projected -2)", got)
		}
	})
}

func TestChooseEnemyTarget_Heavy(t *testing.T) {
	c := targetingCombat(map[string]int{"H1": 5, "H2": 3, "H3": 5}, []string{"H1", "H2", "H3"},
		[]monster{{"M", 1, []entity.Keyword{entity.KeywordHeavy}}}, nil)
	for roll, want := range []string{"H1", "H3"} {
		if got := resolve.ChooseEnemyTarget(c, "M", roll); got != want {
			t.Errorf("roll %d picked %s, want %s", roll, got, want)
		}
	}
}

func TestChooseEnemyTarget_NoLivingHero(t *testing.T) {
	c := targetingCombat(map[string]int{"H1": 0}, []string{"H1"}, []monster{{"M", 1, nil}}, nil)
	if got := resolve.ChooseEnemyTarget(c, "M", 0); got != "" {
		t.Errorf("picked %q, want none", got)
	}
}
