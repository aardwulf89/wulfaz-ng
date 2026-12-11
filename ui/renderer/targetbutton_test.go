package renderer

import (
	"image"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func TestTargetButtonShown(t *testing.T) {
	alive := func(id string) entity.Unit { return entity.Unit{ID: id, Dice: []entity.Die{{}}} }
	dead := func(id string) entity.Unit {
		u := alive(id)
		u.Attributes = map[string]core.Attribute{"health": {Base: 0}}
		return u
	}
	tests := []struct {
		name     string
		units    []entity.Unit
		settings model.Settings
		want     bool
	}{
		{"two heroes", []entity.Unit{alive("a"), alive("b")}, model.Settings{}, true},
		{"one hero", []entity.Unit{alive("a")}, model.Settings{}, false},
		{"one hero, setting on", []entity.Unit{alive("a")}, model.Settings{TargetButton: true}, true},
		{"two heroes, one dead", []entity.Unit{alive("a"), dead("b")}, model.Settings{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := model.CombatModel{PlayerUnits: tt.units}
			if got := TargetButtonShown(combat, tt.settings); got != tt.want {
				t.Errorf("TargetButtonShown = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTargetButtonLayout(t *testing.T) {
	center := image.Rect(100, 20, 1180, 700)
	got := TargetButtonLayout(center, 4)
	want := image.Rect(616, 28, 664, 76)
	if got != want {
		t.Errorf("TargetButtonLayout = %v, want %v", got, want)
	}
}
