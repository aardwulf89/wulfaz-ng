package tea

import (
	"reflect"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// P2: preview arrows built from target maps come out in the same order every
// time (found by the J1.7 determinism invariant).
func TestPreviewArrows_StableOrder(t *testing.T) {
	combat := model.CombatModel{
		RolledDice:          map[string][]entity.RolledDie{},
		EnemyTargets:        map[string]string{},
		EnemyDefenseTargets: map[string]string{},
		PlayerTargets:       map[string]string{},
	}
	for _, id := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		dmg := entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 1}}}
		shield := entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 1}}}
		combat.RolledDice[id] = []entity.RolledDie{dmg, shield}
		combat.EnemyTargets[id] = "p1"
		combat.EnemyDefenseTargets[id] = "e1"
		combat.PlayerTargets[id] = "e1"
	}
	want := computeAllPreviewArrows(combat)
	for i := 0; i < 50; i++ {
		if got := computeAllPreviewArrows(combat); !reflect.DeepEqual(got, want) {
			t.Fatalf("call %d: arrows in a different order", i)
		}
	}
}
