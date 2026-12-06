package app

import (
	"image"
	"testing"

	"wulfaz/ui/renderer"
)

// An unlocked die sits in the dice column, outside its unit's panel (spec E,
// E3); hovering it shows that unit's stats, as hovering the panel does.
func TestHoverTarget_DieOutsidePanel(t *testing.T) {
	regions := []renderer.HitRegion{
		{Rect: image.Rect(100, 0, 200, 100), Type: "unit", UnitID: "p1", DieIndex: -1},
		{Rect: image.Rect(210, 40, 234, 64), Type: "die", UnitID: "p1", DieIndex: 0},
	}
	for _, tc := range []struct {
		pt   image.Point
		want string
	}{{image.Pt(150, 50), "p1"}, {image.Pt(220, 50), "p1"}, {image.Pt(300, 50), ""}} {
		if got := hoverTarget(regions, tc.pt); got != tc.want {
			t.Errorf("hoverTarget at %v = %q, want %q", tc.pt, got, tc.want)
		}
	}
}
