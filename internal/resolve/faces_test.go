package resolve_test

import (
	"reflect"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

func TestEffectiveFaces(t *testing.T) {
	stasisS1 := entity.DieFace{Type: entity.DieShield, Value: 1, Keywords: []entity.Keyword{entity.KeywordStasis}}
	baseFaces := func() []entity.DieFace {
		return []entity.DieFace{
			{Type: entity.DieDamage, Value: 2},
			{Type: entity.DieHeal, Value: 3},
			{Type: entity.DieBlank},
			entity.CopyFaces([]entity.DieFace{stasisS1})[0],
		}
	}
	d := func(v int) entity.DieFace { return entity.DieFace{Type: entity.DieDamage, Value: v} }
	h := func(v int) entity.DieFace { return entity.DieFace{Type: entity.DieHeal, Value: v} }
	blank := entity.DieFace{Type: entity.DieBlank}
	tests := []struct {
		name   string
		layers []model.SideLayer
		want   []entity.DieFace
	}{
		{"no layers", nil, []entity.DieFace{d(2), h(3), blank, stasisS1}},
		{"growth on face 0", []model.SideLayer{{Face: 0, Delta: 1}}, []entity.DieFace{d(3), h(3), blank, stasisS1}},
		{"groooooowth", []model.SideLayer{{Face: model.AllFaces, Delta: 1}}, []entity.DieFace{d(3), h(4), blank, stasisS1}},
		{"decay below zero", []model.SideLayer{{Face: 0, Delta: -1}, {Face: 0, Delta: -1}, {Face: 0, Delta: -1}}, []entity.DieFace{d(-1), h(3), blank, stasisS1}},
		{"blank then grow", []model.SideLayer{{Face: 0, Blank: true}, {Face: 0, Delta: 1}}, []entity.DieFace{blank, h(3), blank, stasisS1}},
		{"stasis blocks single use", []model.SideLayer{{Face: 3, Blank: true}}, []entity.DieFace{d(2), h(3), blank, stasisS1}},
		{"stasis blocks growth", []model.SideLayer{{Face: 3, Delta: 1}}, []entity.DieFace{d(2), h(3), blank, stasisS1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := combatWith(nil, nil, map[string]entity.RolledDie{"p1": {Faces: baseFaces()}})
			c.SideLayers = map[string][]model.SideLayer{"p1": tt.layers}
			got := resolve.EffectiveFaces(c, "p1")
			if len(got) != len(tt.want) {
				t.Fatalf("got %d faces, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if !got[i].Equal(tt.want[i]) {
					t.Errorf("face %d = %+v, want %+v", i, got[i], tt.want[i])
				}
			}
			if !reflect.DeepEqual(c.RolledDice["p1"].Faces, baseFaces()) {
				t.Errorf("input faces changed: %+v", c.RolledDice["p1"].Faces)
			}
		})
	}
	t.Run("no die", func(t *testing.T) {
		if got := resolve.EffectiveFaces(combatWith(nil, nil, nil), "p1"); got != nil {
			t.Errorf("got %+v, want nil", got)
		}
	})
}

func TestEffectiveFaces_Statuses(t *testing.T) {
	ks := func(k ...entity.Keyword) []entity.Keyword { return k }
	f := func(ty entity.DieType, v int, k ...entity.Keyword) entity.DieFace {
		return entity.DieFace{Type: ty, Value: v, Keywords: k}
	}
	blank := entity.DieFace{Type: entity.DieBlank}
	heal2s := f(entity.DieHeal, 2, entity.KeywordStasis)
	die := func() []entity.DieFace {
		return []entity.DieFace{
			f(entity.DieDamage, 2), f(entity.DieShield, 2), f(entity.DieHeal, 2, entity.KeywordStasis),
			blank, f(entity.DieMana, 1), f(entity.DieDamage, 3),
		}
	}
	timed := func(k model.StatusKind, v int) model.TimedStatus { return model.TimedStatus{Kind: k, Value: v} }
	cleave4 := f(entity.DieDamage, 4, entity.KeywordCleave)
	dup := model.TimedStatus{Kind: model.StatusDuplicate, Copy: cleave4}
	for _, tc := range []struct {
		name  string
		faces []entity.DieFace
		st    model.UnitStatus
		want  []entity.DieFace
	}{
		{
			"weaken skips blank and stasis", die(),
			model.UnitStatus{Timed: []model.TimedStatus{timed(model.StatusWeaken, 1)}},
			[]entity.DieFace{f(entity.DieDamage, 1), f(entity.DieShield, 1), heal2s, blank, f(entity.DieMana, 0), f(entity.DieDamage, 2)},
		},
		{
			"boost and perma boost add", die(),
			model.UnitStatus{PermaBoost: 2, Timed: []model.TimedStatus{timed(model.StatusBoost, 1)}},
			[]entity.DieFace{f(entity.DieDamage, 5), f(entity.DieShield, 5), heal2s, blank, f(entity.DieMana, 4), f(entity.DieDamage, 6)},
		},
		{
			"smith only damage and shield", die(),
			model.UnitStatus{Timed: []model.TimedStatus{timed(model.StatusSmith, 2)}},
			[]entity.DieFace{f(entity.DieDamage, 4), f(entity.DieShield, 4), heal2s, blank, f(entity.DieMana, 1), f(entity.DieDamage, 5)},
		},
		{
			"smith on a damage keyword",
			[]entity.DieFace{f(entity.DieHeal, 1, entity.KeywordDamage)},
			model.UnitStatus{Timed: []model.TimedStatus{timed(model.StatusSmith, 2)}},
			[]entity.DieFace{f(entity.DieHeal, 3, entity.KeywordDamage)},
		},
		{
			"petrify blanks in order", die(),
			model.UnitStatus{Petrified: []int{0, 2}},
			[]entity.DieFace{blank, f(entity.DieShield, 2), heal2s, blank, f(entity.DieMana, 1), f(entity.DieDamage, 3)},
		},
		{"surplus petrify changes nothing", die(), model.UnitStatus{Petrified: []int{-1}}, die()},
		{
			"exert blanks all but stasis", die(),
			model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusExert}}},
			[]entity.DieFace{blank, blank, heal2s, blank, blank, blank},
		},
		{
			"duplicate copies all but stasis", die(),
			model.UnitStatus{Timed: []model.TimedStatus{dup}},
			[]entity.DieFace{cleave4, cleave4, heal2s, cleave4, cleave4, cleave4},
		},
		{
			"duplicate then petrify", die(),
			model.UnitStatus{Petrified: []int{0}, Timed: []model.TimedStatus{dup}},
			[]entity.DieFace{blank, cleave4, heal2s, cleave4, cleave4, cleave4},
		},
		{
			"inflict adds where it fits",
			[]entity.DieFace{
				f(entity.DieDamage, 2), f(entity.DieShield, 2, entity.KeywordPain), heal2s, blank, f(entity.DieMana, 1),
			},
			model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusInflictPain}}},
			[]entity.DieFace{
				f(entity.DieDamage, 2, entity.KeywordPain), f(entity.DieShield, 2, entity.KeywordPain), heal2s, blank,
				f(entity.DieMana, 1, entity.KeywordPain),
			},
		},
		{
			"inflict slots by priority",
			[]entity.DieFace{f(entity.DieDamage, 2, entity.KeywordEngage)},
			model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusInflictPain}}},
			[]entity.DieFace{{Type: entity.DieDamage, Value: 2, Keywords: ks(entity.KeywordPain, entity.KeywordEngage)}},
		},
		{
			"inflict death fits a mana face",
			[]entity.DieFace{f(entity.DieMana, 1)},
			model.UnitStatus{Timed: []model.TimedStatus{{Kind: model.StatusInflictDeath}}},
			[]entity.DieFace{f(entity.DieMana, 1, entity.KeywordDeath)},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := combatWith(nil, nil, map[string]entity.RolledDie{"p1": {Faces: tc.faces}})
			c.Statuses = map[string]model.UnitStatus{"p1": tc.st}
			if got := resolve.EffectiveFaces(c, "p1"); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("faces =\n%+v\nwant\n%+v", got, tc.want)
			}
		})
	}
}
