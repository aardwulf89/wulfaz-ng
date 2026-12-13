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
