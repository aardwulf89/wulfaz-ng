package resolve_test

import (
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// queued is a combat with heroes and enemies where each enemy's damage die
// (pips and keywords) is committed to targets[enemy].
func queued(heroes, enemies []entity.Unit, dice map[string]entity.RolledDie, targets map[string]string) model.CombatModel {
	c := combatWith(heroes, enemies, dice)
	c.EnemyTargets = targets
	return c
}

func TestProject(t *testing.T) {
	t.Run("two attacks sum after shields, overkill included", func(t *testing.T) {
		c := queued([]entity.Unit{unitWith("h", 3, 5, 2)},
			[]entity.Unit{unitWith("e1", 5, 5, 0), unitWith("e2", 5, 5, 0)},
			map[string]entity.RolledDie{"e1": kwFace(entity.DieDamage, 3), "e2": kwFace(entity.DieDamage, 4)},
			map[string]string{"e1": "h", "e2": "h"})
		p := resolve.Project(c)
		if p.Loss["h"] != 5 || p.HP["h"] != -2 || !p.Doomed("h") {
			t.Errorf("loss %d hp %d doomed %v, want 5, -2, true", p.Loss["h"], p.HP["h"], p.Doomed("h"))
		}
	})
	t.Run("a dead enemy is skipped", func(t *testing.T) {
		c := queued([]entity.Unit{unitWith("h", 5, 5, 0)},
			[]entity.Unit{unitWith("e1", 0, 5, 0), unitWith("e2", 5, 5, 0)},
			map[string]entity.RolledDie{"e1": kwFace(entity.DieDamage, 3), "e2": kwFace(entity.DieDamage, 1)},
			map[string]string{"e1": "h", "e2": "h"})
		if p := resolve.Project(c); p.Loss["h"] != 1 || p.Doomed("h") {
			t.Errorf("loss %d doomed %v, want 1, false", p.Loss["h"], p.Doomed("h"))
		}
	})
	t.Run("a fired enemy die has already acted", func(t *testing.T) {
		fired := kwFace(entity.DieDamage, 3)
		fired.Fired = true
		c := queued([]entity.Unit{unitWith("h", 5, 5, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
			map[string]entity.RolledDie{"e1": fired}, map[string]string{"e1": "h"})
		if p := resolve.Project(c); p.Loss["h"] != 0 {
			t.Errorf("loss %d, want 0", p.Loss["h"])
		}
	})
	t.Run("a dead committed target still cleaves its slot", func(t *testing.T) {
		c := queued([]entity.Unit{unitWith("h0", 5, 5, 0), unitWith("h1", 0, 5, 0), unitWith("h2", 5, 5, 0)},
			[]entity.Unit{unitWith("e1", 5, 5, 0)},
			map[string]entity.RolledDie{"e1": kwFace(entity.DieDamage, 2, entity.KeywordCleave)},
			map[string]string{"e1": "h1"})
		p := resolve.Project(c)
		if p.Loss["h0"] != 2 || p.Loss["h2"] != 2 || p.Loss["h1"] != 0 {
			t.Errorf("loss %v, want h0 2, h1 0, h2 2", p.Loss)
		}
	})
	t.Run("input untouched", func(t *testing.T) {
		c := queued([]entity.Unit{unitWith("h", 5, 5, 0)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
			map[string]entity.RolledDie{"e1": kwFace(entity.DieDamage, 3)}, map[string]string{"e1": "h"})
		resolve.Project(c)
		if hp(c, "h") != 5 {
			t.Errorf("Project wrote through: hp %d", hp(c, "h"))
		}
	})
}

func TestFacePips_Projection(t *testing.T) {
	base := func(heroHP int, kws ...entity.Keyword) model.CombatModel {
		return queued([]entity.Unit{unitWith("p1", heroHP, 5, 1)}, []entity.Unit{unitWith("e1", 5, 5, 0)},
			map[string]entity.RolledDie{
				"p1": kwFace(entity.DieDamage, 2, kws...),
				"e1": kwFace(entity.DieDamage, 4, kws...),
			},
			map[string]string{"e1": "p1"})
	}
	tests := []struct {
		name   string
		c      model.CombatModel
		source string
		want   int
	}{
		{"deathwish doomed", base(3, entity.KeywordDeathwish), "p1", 4},
		{"deathwish safe", base(5, entity.KeywordDeathwish), "p1", 2},
		{"defy adds loss after shields", base(5, entity.KeywordDefy), "p1", 5},
		{"enemy deathwish reads x1", base(3, entity.KeywordDeathwish), "e1", 4},
		{"enemy defy reads +0", base(3, entity.KeywordDefy), "e1", 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolve.FacePips(tt.c, tt.source, 0); got != tt.want {
				t.Errorf("FacePips = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestResolve_Repel(t *testing.T) {
	heroes := func() []entity.Unit {
		return []entity.Unit{unitWith("h0", 5, 5, 0), unitWith("h1", 5, 5, 0), unitWith("h2", 5, 5, 0), unitWith("h3", 5, 5, 0)}
	}
	c := queued(heroes(),
		[]entity.Unit{unitWith("cl", 9, 9, 0), unitWith("far", 9, 9, 0), unitWith("on", 9, 9, 0)},
		map[string]entity.RolledDie{
			"h1":  kwFace(entity.DieShield, 2, entity.KeywordRepel),
			"cl":  kwFace(entity.DieDamage, 1, entity.KeywordCleave), // on h0, reaches h1
			"far": kwFace(entity.DieDamage, 1),                       // on h3, out of reach
			"on":  kwFace(entity.DieDamage, 1),                       // on h1
		},
		map[string]string{"cl": "h0", "far": "h3", "on": "h1"})
	evs := resolve.Resolve(c, model.Action{SourceUnitID: "h1", TargetUnitID: "h1"})
	want := map[string]bool{"cl": true, "on": true}
	got := map[string]bool{}
	for _, ev := range evs {
		if ev.Kind == model.EventDamaged {
			got[ev.TargetUnitID] = true
			if ev.Value != 2 {
				t.Errorf("repel on %s = %d, want 2", ev.TargetUnitID, ev.Value)
			}
		}
	}
	if len(got) != len(want) || !got["cl"] || !got["on"] {
		t.Errorf("repel hit %v, want cl and on", got)
	}
}

func TestProject_FledSkipped(t *testing.T) {
	c := queued([]entity.Unit{unitWith("h1", 5, 5, 0)}, []entity.Unit{unitWith("m1", 4, 9, 0)},
		map[string]entity.RolledDie{"m1": kwFace(entity.DieDamage, 3)}, map[string]string{"m1": "h1"})
	if p := resolve.Project(c); p.Loss["h1"] != 3 {
		t.Fatalf("loss before the flee = %d, want 3", p.Loss["h1"])
	}
	c = resolve.Apply(c, []model.Event{{Kind: model.EventFled, TargetUnitID: "m1"}})
	if p := resolve.Project(c); p.Loss["h1"] != 0 {
		t.Errorf("loss after the flee = %d, want 0", p.Loss["h1"])
	}
}

func TestProject_Poison(t *testing.T) {
	c := combatWith([]entity.Unit{unitWith("h1", 5, 5, 0), unitWith("h2", 4, 5, 0), unitWith("h3", 5, 5, 0)},
		[]entity.Unit{unitWith("e1", 9, 9, 0)},
		map[string]entity.RolledDie{"e1": kwFace(entity.DieDamage, 1, entity.KeywordPoison)})
	c.EnemyTargets = map[string]string{"e1": "h3"}
	c.Statuses = map[string]model.UnitStatus{"h1": {Poison: 2}, "h2": {Regen: 3}}
	p := resolve.Project(c)
	for id, want := range map[string]int{"h1": 3, "h2": 4, "h3": 3} {
		if p.HP[id] != want {
			t.Errorf("HP[%s] = %d, want %d", id, p.HP[id], want)
		}
	}
	if p.Loss["h1"] != 0 || p.Loss["h3"] != 1 {
		t.Errorf("Loss = %v, want h1 0 (poison excluded), h3 1", p.Loss)
	}
}

func TestFacePips_DeathwishOnPoison(t *testing.T) {
	c := combatWith([]entity.Unit{unitWith("h1", 2, 5, 0)}, []entity.Unit{unitWith("e1", 9, 9, 0)},
		map[string]entity.RolledDie{"h1": kwFace(entity.DieDamage, 2, entity.KeywordDeathwish)})
	c.Statuses = map[string]model.UnitStatus{"h1": {Poison: 2}}
	if got := resolve.FacePips(c, "h1", 0); got != 4 {
		t.Errorf("deathwish pips = %d, want 4 (doomed by upkeep poison)", got)
	}
}
