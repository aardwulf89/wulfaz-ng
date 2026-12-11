package renderer

import (
	"image"
	"testing"
)

func TestSpellBarLayout_StrikesPipsOverMax(t *testing.T) {
	center := image.Rect(0, 0, 800, 600)
	bar := SpellBarLayout(center, 5)
	if len(bar.Pips) != 5 || len(bar.Struck) != 5 {
		t.Fatalf("pips/struck = %d/%d, want 5/5", len(bar.Pips), len(bar.Struck))
	}
	for i, struck := range bar.Struck {
		if want := i >= 3; struck != want {
			t.Errorf("pip %d struck = %v, want %v", i, struck, want)
		}
	}
	if len(bar.Cost) != 2 {
		t.Errorf("cost pips = %d, want 2", len(bar.Cost))
	}
}

func TestSpellBarLayout_InsideCenterBottom(t *testing.T) {
	center := image.Rect(100, 50, 900, 650)
	bar := SpellBarLayout(center, 2)
	if !bar.Button.In(center) {
		t.Errorf("button %v outside center %v", bar.Button, center)
	}
	if bar.Button.Max.Y < center.Max.Y-60 {
		t.Errorf("button %v not at the bottom of %v", bar.Button, center)
	}
	for i, p := range bar.Pips {
		if !p.In(center) || p.Overlaps(bar.Button) {
			t.Errorf("pip %d %v outside center or over the button", i, p)
		}
	}
}

func TestSpellBarLayout_NoManaNoPips(t *testing.T) {
	if bar := SpellBarLayout(image.Rect(0, 0, 800, 600), 0); len(bar.Pips) != 0 {
		t.Errorf("pips = %d, want 0", len(bar.Pips))
	}
}
