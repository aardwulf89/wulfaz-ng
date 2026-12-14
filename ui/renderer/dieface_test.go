package renderer

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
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

func TestPipsLabel(t *testing.T) {
	tests := []struct {
		name string
		face entity.DieFace
		pips int
		want string
	}{
		{"damage", entity.DieFace{Type: entity.DieDamage, Value: 1}, 3, "D3"},
		{"shield", entity.DieFace{Type: entity.DieShield, Value: 1}, 4, "S4"},
		{"heal", entity.DieFace{Type: entity.DieHeal, Value: 2}, 2, "H2"},
		{"mana", entity.DieFace{Type: entity.DieMana, Value: 2}, 0, "M0"},
		{"blank", entity.DieFace{Type: entity.DieBlank}, 5, "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PipsLabel(tt.face, tt.pips); got != tt.want {
				t.Errorf("PipsLabel = %q, want %q", got, tt.want)
			}
		})
	}
}

// A steel side with 2 shields reads 2 above its face value.
func TestPipsLabel_Steel(t *testing.T) {
	u := unit("A", 1, 1, true)
	u.Attributes["shields"] = core.Attribute{Name: "shields", Base: 2}
	c := model.CombatModel{
		PlayerUnits: []entity.Unit{u},
		RolledDice: map[string]entity.RolledDie{"A": {Faces: []entity.DieFace{
			{Type: entity.DieShield, Value: 1, Keywords: []entity.Keyword{entity.KeywordSteel}},
		}}},
	}
	if got := PipsLabel(resolve.CurrentPips(c, "A")); got != "S3" {
		t.Errorf("label = %q, want S3", got)
	}
}

func TestKeywordMarkers(t *testing.T) {
	face := func(kw ...entity.Keyword) entity.DieFace {
		return entity.DieFace{Type: entity.DieDamage, Value: 2, Keywords: kw}
	}
	tests := []struct {
		name     string
		face     entity.DieFace
		expected []color.RGBA
	}{
		{"no keywords", face(), nil},
		{"targeting is orange", face(entity.KeywordCleave), []color.RGBA{markerTargeting}},
		{"pips is gold", face(entity.KeywordPair), []color.RGBA{markerPips}},
		{"rewrite is gold", face(entity.KeywordEcho), []color.RGBA{markerPips}},
		{"copy is gold", face(entity.KeywordCopycat), []color.RGBA{markerPips}},
		{"hit is magenta", face(entity.KeywordPoison), []color.RGBA{markerHit}},
		{"self is sky", face(entity.KeywordSelfShield), []color.RGBA{markerSelf}},
		{"dice is light gray", face(entity.KeywordDoubleUse), []color.RGBA{markerOther}},
		{"repeat drawn once", face(entity.KeywordPair, entity.KeywordPair, entity.KeywordPoison), []color.RGBA{markerPips, markerHit}},
		{
			"past four not drawn",
			face(entity.KeywordCleave, entity.KeywordPair, entity.KeywordPoison, entity.KeywordSelfShield, entity.KeywordDoubleUse, entity.KeywordEcho),
			[]color.RGBA{markerTargeting, markerPips, markerHit, markerSelf},
		},
		{"blank face draws none", entity.DieFace{Type: entity.DieBlank, Keywords: []entity.Keyword{entity.KeywordStasis}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := KeywordMarkers(tt.face); !slices.Equal(got, tt.expected) {
				t.Errorf("KeywordMarkers = %v, want %v", got, tt.expected)
			}
		})
	}
	if markerTargeting != (color.RGBA{255, 140, 40, 255}) || markerPips != (color.RGBA{255, 215, 60, 255}) ||
		markerHit != (color.RGBA{255, 90, 200, 255}) || markerSelf != (color.RGBA{80, 200, 255, 255}) ||
		markerOther != (color.RGBA{225, 225, 225, 255}) {
		t.Error("marker colors differ from plan Q5's Design table")
	}
}

func TestKeywordMarkerRects(t *testing.T) {
	box := image.Rect(10, 10, 46, 46)
	all := KeywordMarkerRects(box, 4)
	want := []image.Rectangle{
		image.Rect(13, 36, 20, 43), // bottom-left
		image.Rect(13, 13, 20, 20), // top-left
		image.Rect(36, 13, 43, 20), // top-right
		image.Rect(36, 36, 43, 43), // bottom-right
	}
	if !slices.Equal(all, want) {
		t.Fatalf("KeywordMarkerRects(4) = %v, want %v", all, want)
	}
	for _, n := range []int{-1, 0, 1, 6} {
		got := KeywordMarkerRects(box, n)
		if wantN := min(max(n, 0), 4); len(got) != wantN || !slices.Equal(got, want[:wantN]) {
			t.Errorf("KeywordMarkerRects(%d) = %v, want the first %d", n, got, wantN)
		}
	}
	label := image.Rect(box.Min.X, box.Min.Y+DieBoxSize/2-FontSize/2, box.Max.X, box.Min.Y+DieBoxSize/2+FontSize/2)
	for i, r := range all {
		if !r.In(box.Inset(FrameStroke)) {
			t.Errorf("marker %d %v crosses the frame of %v", i, r, box)
		}
		if r.Overlaps(label) {
			t.Errorf("marker %d %v overlaps the label band %v", i, r, label)
		}
		for j := range i {
			if r.Overlaps(all[j]) {
				t.Errorf("markers %d and %d overlap", j, i)
			}
		}
	}
}
