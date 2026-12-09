package app

import (
	"image"
	"math"
	"reflect"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/ui/renderer"
)

func slotAt(id string, s int) model.ItemLoc {
	return model.ItemLoc{Kind: model.ItemLocSlot, UnitID: id, Slot: s}
}

func bagCell(i int) model.ItemLoc { return model.ItemLoc{Kind: model.ItemLocBag, BagIndex: i} }

// partyFixture: card 0 at the top; p1's tile (y 100..200) with slot 0 (filled)
// and slot 1 (empty); bag cells 0 (filled) and 1 (empty) below.
func partyFixture() ([]renderer.HitRegion, tea.Model) {
	regions := []renderer.HitRegion{
		{Rect: image.Rect(0, 0, 100, 80), Type: "card", Index: 0, DieIndex: -1},
		{Rect: image.Rect(10, 110, 30, 130), Type: "slot", UnitID: "p1", Loc: slotAt("p1", 0), DieIndex: -1},
		{Rect: image.Rect(10, 170, 30, 190), Type: "slot", UnitID: "p1", Loc: slotAt("p1", 1), DieIndex: -1},
		{Rect: image.Rect(0, 220, 60, 240), Type: "bag", Loc: bagCell(0), DieIndex: -1},
		{Rect: image.Rect(70, 220, 130, 240), Type: "bag", Loc: bagCell(1), DieIndex: -1},
		{Rect: image.Rect(0, 100, 100, 200), Type: "unit", UnitID: "p1", DieIndex: -1},
	}
	m := tea.Model{
		Phase:    model.PhaseInterCombat,
		Bag:      []string{"a_item"},
		Equipped: map[string][2]string{"p1": {"c_item", ""}},
	}
	return regions, m
}

func TestPressAction(t *testing.T) {
	regions, m := partyFixture()
	drag := func(from model.ItemLoc, pt image.Point) []model.Msg {
		return []model.Msg{model.ItemDragStarted{From: from}, model.ItemDragMoved{X: pt.X, Y: pt.Y}}
	}
	for _, tc := range []struct {
		name string
		pt   image.Point
		want []model.Msg
	}{
		{"card", image.Pt(50, 40), []model.Msg{model.ChoiceSelected{Index: 0}}},
		{"filled slot", image.Pt(20, 120), drag(slotAt("p1", 0), image.Pt(20, 120))},
		{"empty slot", image.Pt(20, 180), nil},
		{"filled bag cell", image.Pt(30, 230), drag(bagCell(0), image.Pt(30, 230))},
		{"empty bag cell", image.Pt(100, 230), nil},
		{"tile body", image.Pt(70, 150), nil},
	} {
		if got := pressAction(regions, tc.pt, m); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: pressAction = %#v, want %#v", tc.name, got, tc.want)
		}
	}
	m.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0)}
	if got := pressAction(regions, image.Pt(50, 40), m); got != nil {
		t.Errorf("drag active: pressAction = %#v, want nil", got)
	}
}

func TestReleaseAction_Drops(t *testing.T) {
	regions, m := partyFixture()
	m.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0)}
	msg, ok := releaseAction(regions, image.Pt(20, 180), m, false)
	if !ok || msg != (model.ItemDropped{To: slotAt("p1", 1)}) {
		t.Errorf("over slot 1: %#v, %v", msg, ok)
	}
	msg, ok = releaseAction(regions, image.Pt(500, 500), m, false)
	if !ok || msg != (model.ItemDropped{To: model.ItemLoc{Kind: model.ItemLocNone}}) {
		t.Errorf("empty space: %#v, %v", msg, ok)
	}
}

// Review Focus 1: a release the app never saw still drops on the next frame
// with the button up.
func TestReleaseAction_ButtonUpWithoutJustReleased(t *testing.T) {
	regions, m := partyFixture()
	m.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0)}
	if _, ok := releaseAction(regions, image.Pt(20, 180), m, false); !ok {
		t.Error("active drag, button up: no drop")
	}
	if _, ok := releaseAction(regions, image.Pt(20, 180), m, true); ok {
		t.Error("active drag, button held: dropped")
	}
	m.ItemDrag = model.ItemDragState{}
	if _, ok := releaseAction(regions, image.Pt(20, 180), m, false); ok {
		t.Error("no drag: dropped")
	}
}

func TestMoveAction(t *testing.T) {
	_, m := partyFixture()
	m.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0), X: 5, Y: 6}
	if _, ok := moveAction(image.Pt(5, 6), m); ok {
		t.Error("same point: moved")
	}
	msg, ok := moveAction(image.Pt(7, 8), m)
	if !ok || msg != (model.ItemDragMoved{X: 7, Y: 8}) {
		t.Errorf("new point: %#v, %v", msg, ok)
	}
	m.ItemDrag = model.ItemDragState{}
	if _, ok := moveAction(image.Pt(7, 8), m); ok {
		t.Error("no drag: moved")
	}
}

// Review Focus 4: ESC mid-drag cancels and never quits.
func TestEscapeAction(t *testing.T) {
	_, m := partyFixture()
	if got := escapeAction(m); got != (model.RunAbandoned{}) {
		t.Errorf("no drag: %#v, want RunAbandoned", got)
	}
	m.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0)}
	if got := escapeAction(m); got != (model.ItemDragCancelled{}) {
		t.Errorf("drag: %#v, want ItemDragCancelled", got)
	}
}

func TestWheelRows(t *testing.T) {
	for _, tc := range []struct {
		acc, yoff float64
		rows      int
		rest      float64
	}{
		{0, 1, 1, 0},
		{0.6, 0.6, 1, 0.2},
		{0, -2.5, -2, -0.5},
		{0, 0.3, 0, 0.3},
	} {
		rows, rest := wheelRows(tc.acc, tc.yoff)
		if rows != tc.rows || math.Abs(rest-tc.rest) > 1e-9 {
			t.Errorf("wheelRows(%v, %v) = %d, %v; want %d, %v", tc.acc, tc.yoff, rows, rest, tc.rows, tc.rest)
		}
	}
}
