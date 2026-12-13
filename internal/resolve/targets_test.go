package resolve_test

import (
	"slices"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

func TestHitTargets(t *testing.T) {
	cl, de := entity.KeywordCleave, entity.KeywordDescend
	tests := []struct {
		name   string
		heroes []int // hp, max 5; 0 is dead
		foes   []int
		source string
		kws    []entity.Keyword
		target string
		want   []string
	}{
		{"hero cleave middle", []int{5}, []int{5, 5, 5}, "h0", []entity.Keyword{cl}, "f1", []string{"f1", "f0", "f2"}},
		{"hero cleave skips a dead foe", []int{5}, []int{5, 0, 5}, "h0", []entity.Keyword{cl}, "f0", []string{"f0", "f2"}},
		{"enemy cleave on top hero", []int{5, 5, 5}, []int{5}, "f0", []entity.Keyword{cl}, "h0", []string{"h0", "h1"}},
		{"enemy cleave keeps a dead slot", []int{5, 0, 5}, []int{5}, "f0", []entity.Keyword{cl}, "h2", []string{"h2", "h1"}},
		{"descend", []int{5}, []int{5, 5, 5}, "h0", []entity.Keyword{de}, "f1", []string{"f1", "f2"}},
		{"descend and cleave", []int{5}, []int{5, 5, 5}, "h0", []entity.Keyword{de, cl}, "f1", []string{"f1", "f0", "f2"}},
		{"plain", []int{5}, []int{5, 5, 5}, "h0", nil, "f1", []string{"f1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line := func(prefix string, hps []int) []entity.Unit {
				var us []entity.Unit
				for i, h := range hps {
					us = append(us, unitWith(prefix+string(rune('0'+i)), h, 5, 0))
				}
				return us
			}
			c := combatWith(line("h", tt.heroes), line("f", tt.foes),
				map[string]entity.RolledDie{tt.source: kwFace(entity.DieDamage, 1, tt.kws...)})
			got := resolve.HitTargets(c, model.Action{SourceUnitID: tt.source, TargetUnitID: tt.target})
			if !slices.Equal(got, tt.want) {
				t.Errorf("hitTargets = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLegalTargets(t *testing.T) {
	el, hv := entity.KeywordEliminate, entity.KeywordHeavy
	line := func(prefix string, hps ...int) []entity.Unit {
		var us []entity.Unit
		for i, h := range hps {
			us = append(us, unitWith(prefix+string(rune('0'+i)), h, 5, 0))
		}
		return us
	}
	tests := []struct {
		name   string
		heroes []entity.Unit
		foes   []entity.Unit
		die    entity.RolledDie
		layers map[string][]model.SideLayer
		want   []string
	}{
		{"damage lists living enemies", line("h", 5), line("f", 3, 0, 5), kwFace(entity.DieDamage, 1), nil, []string{"f0", "f2"}},
		{"eliminate keeps the least hp, ties both", line("h", 5), line("f", 3, 1, 1, 5), kwFace(entity.DieDamage, 1, el), nil, []string{"f1", "f2"}},
		{"heavy keeps the most", line("h", 5), line("f", 3, 5, 1, 5), kwFace(entity.DieDamage, 1, hv), nil, []string{"f1", "f3"}},
		{"heal lists living heroes", line("h", 5, 0, 2), line("f", 5), kwFace(entity.DieHeal, 1), nil, []string{"h0", "h2"}},
		{
			"a decayed 0-pip face lists nothing", line("h", 5), line("f", 5), kwFace(entity.DieDamage, 1),
			map[string][]model.SideLayer{"h0": {{Face: 0, Delta: -1}}},
			nil,
		},
		{"a dead source lists nothing", line("h", 0), line("f", 5), kwFace(entity.DieDamage, 1), nil, nil},
		{"a mana face lists nothing", line("h", 5), line("f", 5), kwFace(entity.DieMana, 2), nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := combatWith(tt.heroes, tt.foes, map[string]entity.RolledDie{"h0": tt.die})
			c.SideLayers = tt.layers
			if got := resolve.LegalTargets(c, "h0"); !slices.Equal(got, tt.want) {
				t.Errorf("LegalTargets = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUsable(t *testing.T) {
	c := combatWith([]entity.Unit{unitWith("h0", 5, 5, 0), unitWith("h1", 5, 5, 0), unitWith("h2", 5, 5, 0)},
		[]entity.Unit{unitWith("f0", 5, 5, 0)},
		map[string]entity.RolledDie{
			"h0": kwFace(entity.DieMana, 2),
			"h1": kwFace(entity.DieDamage, 0),
			"h2": kwFace(entity.DieDamage, 2),
		})
	c.ActivatedDice = map[string]bool{"h2": true}
	for id, want := range map[string]bool{"h0": true, "h1": false, "h2": false} {
		if got := resolve.Usable(c, id); got != want {
			t.Errorf("Usable(%s) = %v, want %v", id, got, want)
		}
	}
}

func TestCantripTargets(t *testing.T) {
	heroes := func(hps ...int) []entity.Unit {
		ids := []string{"p1", "h1", "h2", "h3"}
		var out []entity.Unit
		for i, h := range hps {
			out = append(out, unitWith(ids[i], h, 5, 0))
		}
		return out
	}
	threat := func(c model.CombatModel, target string) model.CombatModel {
		c.EnemyUnits = append(slices.Clone(c.EnemyUnits), unitWith("x", 5, 5, 0))
		c.RolledDice["x"] = kwFace(entity.DieDamage, 3)
		c.EnemyTargets = map[string]string{"x": target}
		return c
	}
	for _, tc := range []struct {
		name  string
		build func() model.CombatModel
		want  []string
	}{
		{"damage: every living enemy", func() model.CombatModel {
			return combatWith(heroes(5), []entity.Unit{unitWith("e1", 5, 5, 0), unitWith("e2", 0, 5, 0), unitWith("e3", 5, 5, 0)},
				map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 1, entity.KeywordCantrip)})
		}, []string{"e1", "e3"}},
		{"shield: the threatened", func() model.CombatModel {
			return threat(combatWith(heroes(5, 5, 5), nil, map[string]entity.RolledDie{"p1": kwFace(entity.DieShield, 1, entity.KeywordCantrip)}), "h1")
		}, []string{"h1"}},
		{"shield: nobody threatened", func() model.CombatModel {
			return combatWith(heroes(5, 5, 5), nil, map[string]entity.RolledDie{"p1": kwFace(entity.DieShield, 1, entity.KeywordCantrip)})
		}, []string{"p1", "h1", "h2"}},
		{"heal: the damaged", func() model.CombatModel {
			return combatWith(heroes(5, 3, 5), nil, map[string]entity.RolledDie{"p1": kwFace(entity.DieHeal, 1, entity.KeywordCantrip)})
		}, []string{"h1"}},
		{"heal: nobody damaged", func() model.CombatModel {
			return combatWith(heroes(5, 5), nil, map[string]entity.RolledDie{"p1": kwFace(entity.DieHeal, 1, entity.KeywordCantrip)})
		}, []string{"p1", "h1"}},
		{"heal with mana gain: all", func() model.CombatModel {
			return combatWith(heroes(5, 3, 5), nil, map[string]entity.RolledDie{"p1": kwFace(entity.DieHeal, 1, entity.KeywordCantrip, entity.KeywordManaGain)})
		}, []string{"p1", "h1", "h2"}},
		{"cleave damage: all enemies", func() model.CombatModel {
			return combatWith(heroes(5), []entity.Unit{unitWith("e1", 5, 5, 0), unitWith("e2", 5, 5, 0)},
				map[string]entity.RolledDie{"p1": kwFace(entity.DieDamage, 1, entity.KeywordCantrip, entity.KeywordCleave)})
		}, []string{"e1", "e2"}},
		{"cleave shield adds the neighbors", func() model.CombatModel {
			return threat(combatWith(heroes(5, 5, 5, 5), nil, map[string]entity.RolledDie{"p1": kwFace(entity.DieShield, 1, entity.KeywordCantrip, entity.KeywordCleave)}), "h2")
		}, []string{"h1", "h2", "h3"}},
		{"descend shield adds the unit above", func() model.CombatModel {
			return threat(combatWith(heroes(5, 5, 5, 5), nil, map[string]entity.RolledDie{"p1": kwFace(entity.DieShield, 1, entity.KeywordCantrip, entity.KeywordDescend)}), "h2")
		}, []string{"h1", "h2"}},
		{"mana: self", func() model.CombatModel {
			return combatWith(heroes(5, 5), nil, map[string]entity.RolledDie{"p1": kwFace(entity.DieMana, 1, entity.KeywordCantrip)})
		}, []string{"p1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolve.CantripTargets(tc.build(), "p1"); !slices.Equal(got, tc.want) {
				t.Errorf("CantripTargets = %v, want %v", got, tc.want)
			}
		})
	}
}
