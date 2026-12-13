package renderer

import (
	"fmt"
	"image"
	"slices"
	"strings"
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
			if got := FaceText(tt.face, tt.face.Value, tt.target); got != tt.want {
				t.Errorf("FaceText = %q, want %q", got, tt.want)
			}
		})
	}
}

func panelCombat(face entity.DieFace) model.CombatModel {
	c := intentCombat()
	c.PlayerUnits[0].TemplateID = "archer"
	c.EnemyUnits[1].TemplateID = "goblin_chief"
	c.RolledDice["e1"] = entity.RolledDie{
		Faces:     []entity.DieFace{{Type: entity.DieBlank}, face, {Type: entity.DieMana, Value: 1}, {Type: entity.DieBlank}, {Type: entity.DieBlank}, {Type: entity.DieBlank}},
		FaceIndex: 1,
	}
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

func TestFaceExplanationRect(t *testing.T) {
	board := image.Rect(0, 0, 1000, 600)
	tests := []struct {
		name string
		die  image.Rectangle
		want image.Rectangle
	}{
		{"above", image.Rect(425, 200, 575, 400), image.Rect(425, 116, 575, 196)},
		{"no room above", image.Rect(425, 50, 575, 250), image.Rect(425, 254, 575, 334)},
		{"clamped right", image.Rect(900, 200, 1000, 400), image.Rect(850, 116, 1000, 196)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FaceExplanationRect(tt.die, board, 150, 80, 4); got != tt.want {
				t.Errorf("FaceExplanationRect = %v, want %v", got, tt.want)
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

// A face explanation never covers the die panel's net (spec M R4: tapping
// another face swaps it), for a normal unit and a big enemy alike.
func TestPlaceLightPanels_FaceExplanationClearsNet(t *testing.T) {
	combat := model.CombatModel{
		PlayerUnits: []entity.Unit{unit("A", 1, 1, true)},
		EnemyUnits:  []entity.Unit{unit("e1", 1, 1, true), unit("big", 3, 1, true)},
	}
	boards := []struct {
		name  string
		board image.Rectangle
		s     int
	}{
		{"min window", minCenter, 3},
		{"big window", bigCenter, 6},
	}
	for _, b := range boards {
		l := CombatLayout(b.board, combat.PlayerUnits, combat.EnemyUnits)
		for _, id := range []string{"A", "e1", "big"} {
			for face := range panelNetFaces {
				t.Run(fmt.Sprintf("%s/%s/face %d", b.name, id, face), func(t *testing.T) {
					panels := []LightPanel{
						{Kind: PanelDie, UnitID: id, FaceIndex: -1},
						{Kind: PanelExplanation, UnitID: id, FaceIndex: face},
					}
					rects := placeLightPanels(panels, combat, l, b.board, b.s)
					die, exp := rects[0], rects[1]
					if !exp.In(b.board) {
						t.Errorf("explanation %v outside board %v", exp, b.board)
					}
					for fi, f := range DiePanelFaces(die, panelNetFaces, b.s) {
						if exp.Overlaps(f) {
							t.Errorf("explanation %v covers face %d %v", exp, fi, f)
						}
					}
				})
			}
		}
	}
}

// An explanation is tall enough for every line of its text, however long the
// target's name, alone or over a die panel.
func TestPlaceLightPanels_ExplanationFitsText(t *testing.T) {
	combat := panelCombat(entity.DieFace{Type: entity.DieDamage, Value: 3})
	combat.PlayerUnits[0].TemplateID = strings.Repeat("ancient_wandering_", 4) + "archer"
	l := CombatLayout(minCenter, combat.PlayerUnits, combat.EnemyUnits)
	const s = 3
	stacks := map[string][]LightPanel{
		"alone":        {{Kind: PanelExplanation, UnitID: "e1", FaceIndex: -1}},
		"on die panel": {{Kind: PanelDie, UnitID: "e1", FaceIndex: -1}, {Kind: PanelExplanation, UnitID: "e1", FaceIndex: 1}},
	}
	for name, panels := range stacks {
		t.Run(name, func(t *testing.T) {
			rects := placeLightPanels(panels, combat, l, minCenter, s)
			top := len(panels) - 1
			exp := rects[top]
			lines := explanationLines(combat, panels[top], exp.Dx(), s)
			if len(lines) <= 2 {
				t.Fatalf("fixture text wraps to %d lines, want more than 2: %q", len(lines), lines)
			}
			if bottom := exp.Min.Y + 2*s + DieBoxSize + len(lines)*FontSize; bottom > exp.Max.Y {
				t.Errorf("%d lines end at y %d, below the explanation %v", len(lines), bottom, exp)
			}
		})
	}
}

// The stack's hit regions: top panel first, each die panel's faces before
// its body, Index the stack entry (a face's Index its face); none for a
// closing panel or one whose unit is gone.
func TestLightPanelRegions(t *testing.T) {
	combat := panelCombat(entity.DieFace{Type: entity.DieDamage, Value: 3})
	l := CombatLayout(minCenter, combat.PlayerUnits, combat.EnemyUnits)
	const s, now = 3, int64(10 * time.Second)
	die := LightPanel{Kind: PanelDie, UnitID: "e1", FaceIndex: -1, OpenedAt: 1}
	closing := die
	closing.ClosingAt = now - 1
	type region struct {
		Type  string
		Index int
	}
	faces := []region{{"panelface", 0}, {"panelface", 1}, {"panelface", 2}, {"panelface", 3}, {"panelface", 4}, {"panelface", 5}}
	tests := []struct {
		name   string
		panels []LightPanel
		want   []region
	}{
		{"enemy explanation", []LightPanel{{Kind: PanelExplanation, UnitID: "e1", FaceIndex: -1}}, []region{{"lightpanel", 0}}},
		{"die panel: faces, then body", []LightPanel{die}, append(faces, region{"lightpanel", 0})},
		{
			name:   "face explanation over its die panel",
			panels: []LightPanel{die, {Kind: PanelExplanation, UnitID: "e1", FaceIndex: 2}},
			want:   append(append([]region{{"lightpanel", 1}}, faces...), region{"lightpanel", 0}),
		},
		{"closing die panel", []LightPanel{closing}, nil},
		{"unit gone", []LightPanel{{Kind: PanelExplanation, UnitID: "nope", FaceIndex: -1}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rects := placeLightPanels(tt.panels, combat, l, minCenter, s)
			var got []region
			for _, r := range lightPanelRegions(tt.panels, combat, rects, s, now) {
				got = append(got, region{r.Type, r.Index})
				if r.UnitID != "e1" || r.DieIndex != -1 {
					t.Errorf("region %+v: want UnitID e1, DieIndex -1", r)
				}
				if r.Type == "lightpanel" && r.Rect != rects[r.Index] {
					t.Errorf("panel %d region %v, want its rect %v", r.Index, r.Rect, rects[r.Index])
				}
				if r.Type == "panelface" && !r.Rect.In(rects[0]) {
					t.Errorf("face %d region %v outside die panel %v", r.Index, r.Rect, rects[0])
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("regions = %v, want %v", got, tt.want)
			}
		})
	}
}

// While a die panel scales, its faces keep their full-size places (the box
// reveals them; nothing spills out of it), and only a face the box shows
// whole takes a click.
func TestLightPanelRegions_AnimatingDiePanel(t *testing.T) {
	combat := panelCombat(entity.DieFace{Type: entity.DieDamage, Value: 3})
	l := CombatLayout(minCenter, combat.PlayerUnits, combat.EnemyUnits)
	const s, t0 = 3, int64(time.Second)
	panels := []LightPanel{{Kind: PanelDie, UnitID: "e1", FaceIndex: -1, OpenedAt: t0}}
	rects := placeLightPanels(panels, combat, l, minCenter, s)
	full := DiePanelFaces(rects[0], 6, s)
	ms := int64(time.Millisecond)
	for _, tt := range []struct {
		name      string
		now       int64
		wantFaces int
	}{
		{"half open", t0 + 200*ms, -1}, // some, not all
		{"open", t0 + 400*ms, 6},
	} {
		t.Run(tt.name, func(t *testing.T) {
			regions := lightPanelRegions(panels, combat, rects, s, tt.now)
			box := regions[len(regions)-1].Rect
			faces := regions[:len(regions)-1]
			for _, r := range faces {
				if r.Rect != full[r.Index] {
					t.Errorf("face %d region %v, want its full-size place %v", r.Index, r.Rect, full[r.Index])
				}
				if !r.Rect.In(box) {
					t.Errorf("face %d region %v not shown whole in box %v", r.Index, r.Rect, box)
				}
			}
			if tt.wantFaces >= 0 && len(faces) != tt.wantFaces {
				t.Errorf("%d face regions, want %d", len(faces), tt.wantFaces)
			}
			if tt.wantFaces < 0 && len(faces) == 6 {
				t.Errorf("all 6 faces clickable in a half-size box %v", box)
			}
		})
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
