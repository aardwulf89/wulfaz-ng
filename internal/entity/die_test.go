package entity_test

import (
	"testing"

	"wulfaz/internal/entity"
)

func TestRolledDie_Spent(t *testing.T) {
	dmg := []entity.DieFace{{Type: entity.DieDamage, Value: 2}}
	for _, tc := range []struct {
		name string
		rd   entity.RolledDie
		want bool
	}{
		{"zero value (no die)", entity.RolledDie{}, true},
		{"blank face", entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieBlank}}}, true},
		{"unfired damage", entity.RolledDie{Faces: dmg}, false},
		{"fired damage", entity.RolledDie{Faces: dmg, Fired: true}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.rd.Spent(); got != tc.want {
				t.Errorf("Spent() = %v, want %v", got, tc.want)
			}
		})
	}
}
