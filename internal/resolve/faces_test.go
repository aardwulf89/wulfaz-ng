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
