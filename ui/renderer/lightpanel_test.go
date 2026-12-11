package renderer

import (
	"image"
	"testing"
	"time"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func TestFaceText(t *testing.T) {
	tests := []struct {
		name   string
		face   entity.DieFace
		target string
		want   string
	}{
		{"damage", entity.DieFace{Type: entity.DieDamage, Value: 3}, "", "Deal 3 damage"},
		{"damage target", entity.DieFace{Type: entity.DieDamage, Value: 3}, "Archer", "Deal 3 damage to Archer"},
		{"shield", entity.DieFace{Type: entity.DieShield, Value: 2}, "", "Shield 2"},
		{"shield target", entity.DieFace{Type: entity.DieShield, Value: 2}, "Goblin", "Shield 2 to Goblin"},
		{"heal", entity.DieFace{Type: entity.DieHeal, Value: 2}, "", "Heal 2"},
		{"heal target", entity.DieFace{Type: entity.DieHeal, Value: 2}, "Goblin", "Heal 2 to Goblin"},
		{"mana", entity.DieFace{Type: entity.DieMana, Value: 1}, "", "Add 1 mana"},
		{"blank", entity.DieFace{Type: entity.DieBlank}, "", "Blank"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FaceText(tt.face, tt.target); got != tt.want {
				t.Errorf("FaceText = %q, want %q", got, tt.want)
			}
		})
	}
}

func panelCombat(face entity.DieFace) model.CombatModel {
	c := intentCombat()
	c.PlayerUnits[0].TemplateID = "archer"
	c.EnemyUnits[1].TemplateID = "goblin_chief"
	c.RolledDice["e1"] = []entity.RolledDie{{
		Faces:     []entity.DieFace{{Type: entity.DieBlank}, face, {Type: entity.DieMana, Value: 1}, {Type: entity.DieBlank}, {Type: entity.DieBlank}, {Type: entity.DieBlank}},
		FaceIndex: 1,
	}}
	c.EnemyDefenseTargets = map[string]string{"e1": "e2"}
	return c
}

func TestPanelTarget(t *testing.T) {
	damage := entity.DieFace{Type: entity.DieDamage, Value: 3}
	shield := entity.DieFace{Type: entity.DieShield, Value: 2}
	tests := []struct {
		name  string
		face  entity.DieFace
		unit  string
		index int
		want  string
	}{
		{"damage current", damage, "e1", -1, "Archer"},
		{"damage explicit current", damage, "e1", 1, "Archer"},
		{"shield current", shield, "e1", -1, "Goblin Chief"},
		{"hero", damage, "A", -1, ""},
		{"not current face", damage, "e1", 2, ""},
		{"unknown unit", damage, "nope", -1, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := panelTarget(panelCombat(tt.face), tt.unit, tt.index); got != tt.want {
				t.Errorf("panelTarget = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPanelRect(t *testing.T) {
	board := image.Rect(0, 0, 1000, 600)
	tests := []struct {
		name   string
		anchor image.Rectangle
		wide   bool
		want   image.Rectangle
	}{
		{"under", image.Rect(100, 100, 200, 140), false, image.Rect(100, 144, 250, 224)},
		{"clamped right", image.Rect(900, 100, 1000, 140), false, image.Rect(850, 144, 1000, 224)},
		{"no room below", image.Rect(100, 540, 200, 580), false, image.Rect(425, 260, 575, 340)},
		{"big enemy", image.Rect(100, 100, 200, 140), true, image.Rect(425, 260, 575, 340)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PanelRect(tt.anchor, board, 150, 80, tt.wide, 4); got != tt.want {
				t.Errorf("PanelRect = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDiePanelFaces(t *testing.T) {
	r := image.Rect(100, 100, 100+84*4, 100+2*FontSize+3*DieBoxSize+6*4)
	faces := DiePanelFaces(r, 6, 4)
	if len(faces) != 6 {
		t.Fatalf("got %d faces, want 6", len(faces))
	}
	for i, f := range faces {
		if !f.In(r) {
			t.Errorf("face %d %v outside %v", i, f, r)
		}
		for j := i + 1; j < len(faces); j++ {
			if f.Overlaps(faces[j]) {
				t.Errorf("faces %d and %d overlap", i, j)
			}
		}
	}
	for i := 1; i < 4; i++ {
		if faces[i].Min.Y != faces[0].Min.Y || faces[i].Min.X <= faces[i-1].Min.X {
			t.Errorf("faces 0-3 not in a row left to right: %v", faces[:4])
		}
	}
	if faces[4].Min.X != faces[1].Min.X || faces[4].Max.Y > faces[1].Min.Y {
		t.Errorf("face 4 %v not above face 1 %v", faces[4], faces[1])
	}
	if faces[5].Min.X != faces[1].Min.X || faces[5].Min.Y < faces[1].Max.Y {
		t.Errorf("face 5 %v not below face 1 %v", faces[5], faces[1])
	}
}

func TestPanelScale(t *testing.T) {
	const t0, t1 = int64(1000), int64(5000000000)
	ms := int64(time.Millisecond)
	tests := []struct {
		name  string
		panel LightPanel
		now   int64
		want  float32
	}{
		{"open start", LightPanel{Kind: PanelDie, OpenedAt: t0}, t0, 0},
		{"open half", LightPanel{Kind: PanelDie, OpenedAt: t0}, t0 + 200*ms, 0.5},
		{"open full", LightPanel{Kind: PanelDie, OpenedAt: t0}, t0 + 400*ms, 1},
		{"open later", LightPanel{Kind: PanelDie, OpenedAt: t0}, t0 + 9000*ms, 1},
		{"closing start", LightPanel{Kind: PanelDie, OpenedAt: t0, ClosingAt: t1}, t1, 1},
		{"closing end", LightPanel{Kind: PanelDie, OpenedAt: t0, ClosingAt: t1}, t1 + 300*ms, 0},
		{"explanation", LightPanel{Kind: PanelExplanation, OpenedAt: t0}, t0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := panelScale(tt.panel, tt.now); got != tt.want {
				t.Errorf("panelScale = %v, want %v", got, tt.want)
			}
		})
	}
}
