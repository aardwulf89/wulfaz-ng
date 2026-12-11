package renderer

import (
	"image"
	"slices"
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

// The bar sits in the middle gap: it never covers a panel or a die, in or
// out, so it never takes a click meant for a unit (spec K; final review).
func TestSpellBarLayout_ClearOfBoard(t *testing.T) {
	centers := []image.Rectangle{
		minCenter,
		image.Rect(256, 28, 1024, 692), // 768×664: 1280×720, the default
		image.Rect(256, 28, 1024, 772), // 768×744: 1280×800
		bigCenter,
	}
	for _, center := range centers {
		players, enemies := fivePlayers(), fullEnemies()
		l := CombatLayout(center, players, enemies)
		var board []image.Rectangle
		for _, r := range l.Panels {
			board = append(board, r)
		}
		for id, a := range l.Dice {
			for _, u := range append(players, enemies...) {
				if u.ID != id {
					continue
				}
				for i := range u.Dice {
					board = append(board, dieRect(a.At(i, 0)), dieRect(a.At(i, 1)))
				}
			}
		}
		for mana := range 10 {
			bar := SpellBarLayout(center, mana)
			for _, r := range append(slices.Clone(bar.Pips), bar.Button) {
				if !r.In(center) {
					t.Errorf("%v mana %d: %v outside center", center, mana, r)
				}
				for _, b := range board {
					if r.Overlaps(b) {
						t.Errorf("%v mana %d: bar rect %v overlaps board rect %v", center, mana, r, b)
					}
				}
			}
			for i, p := range bar.Pips {
				if i > 0 && p.Overlaps(bar.Pips[i-1]) {
					t.Errorf("%v mana %d: pips %d and %d overlap", center, mana, i-1, i)
				}
			}
		}
	}
}
