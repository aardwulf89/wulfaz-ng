package renderer

import (
	"image/color"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func TestGetDieStateIgnoresLock(t *testing.T) {
	damage := []entity.DieFace{{Type: entity.DieDamage, Value: 3}}
	blank := []entity.DieFace{{Type: entity.DieBlank}}
	tests := []struct {
		name     string
		rolled   entity.RolledDie
		selected string
		want     int
	}{
		{"locked normal", entity.RolledDie{Faces: damage, Locked: true}, "", 0},
		{"locked blank", entity.RolledDie{Faces: blank, Locked: true}, "", 4},
		{"locked selected", entity.RolledDie{Faces: damage, Locked: true}, "p1", 2},
		{"locked fired", entity.RolledDie{Faces: damage, Locked: true, Fired: true}, "", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			combat := model.CombatModel{DicePhase: model.DicePhasePlayerCommand, SelectedUnitID: tt.selected}
			if got := getDieState("p1", tt.rolled, combat, true); got != tt.want {
				t.Errorf("getDieState = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDieFaceLabel(t *testing.T) {
	tests := []struct {
		name string
		face entity.DieFace
		want string
	}{
		{"damage", entity.DieFace{Type: entity.DieDamage, Value: 3}, "D3"},
		{"heal", entity.DieFace{Type: entity.DieHeal, Value: 2}, "H2"},
		{"shield", entity.DieFace{Type: entity.DieShield, Value: 1}, "S1"},
		{"blank", entity.DieFace{Type: entity.DieBlank, Value: 0}, "x"},
		{"mana", entity.DieFace{Type: entity.DieMana, Value: 2}, "M2"},
		{"unknown", entity.DieFace{Type: entity.DieType("weird"), Value: 5}, "?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DieFaceLabel(tt.face); got != tt.want {
				t.Errorf("DieFaceLabel(%+v) = %q, want %q", tt.face, got, tt.want)
			}
		})
	}
}

func TestDieTypeColor(t *testing.T) {
	tests := []struct {
		name string
		typ  entity.DieType
		want color.Color
	}{
		{"damage", entity.DieDamage, color.RGBA{255, 80, 80, 255}},
		{"heal", entity.DieHeal, color.RGBA{80, 255, 140, 255}},
		{"shield", entity.DieShield, color.RGBA{80, 140, 255, 255}},
		{"blank", entity.DieBlank, color.RGBA{100, 100, 100, 255}},
		{"mana", entity.DieMana, color.RGBA{176, 112, 255, 255}},
		{"unknown", entity.DieType("weird"), color.RGBA{100, 100, 100, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DieTypeColor(tt.typ); got != tt.want {
				t.Errorf("DieTypeColor(%v) = %v, want %v", tt.typ, got, tt.want)
			}
		})
	}
}
