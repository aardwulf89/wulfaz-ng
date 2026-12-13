package app

import (
	"image"
	"math"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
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
	for _, tc := range []struct {
		name string
		pt   image.Point
		want model.Msg // nil: no action
	}{
		{"card", image.Pt(50, 40), model.ChoiceSelected{Index: 0}},
		{"filled slot", image.Pt(20, 120), model.ItemDragStarted{From: slotAt("p1", 0)}},
		{"empty slot", image.Pt(20, 180), nil},
		{"filled bag cell", image.Pt(30, 230), model.ItemDragStarted{From: bagCell(0)}},
		{"empty bag cell", image.Pt(100, 230), nil},
		{"tile body", image.Pt(70, 150), nil},
	} {
		got, ok := pressAction(regions, tc.pt, m)
		if ok != (tc.want != nil) || (ok && got != tea.KeyOf(tc.want)) {
			t.Errorf("%s: pressAction = %#v,%v, want %#v", tc.name, got, ok, tc.want)
		}
	}
	m.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0)}
	if got, ok := pressAction(regions, image.Pt(50, 40), m); ok {
		t.Errorf("drag active: pressAction = %#v, want none", got)
	}
}

func TestReleaseAction_Drops(t *testing.T) {
	regions, m := partyFixture()
	m.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0)}
	msg, ok := releaseAction(regions, image.Pt(20, 180), m, false)
	if !ok || msg != tea.KeyOf(model.ItemDropped{To: slotAt("p1", 1)}) {
		t.Errorf("over slot 1: %#v, %v", msg, ok)
	}
	msg, ok = releaseAction(regions, image.Pt(500, 500), m, false)
	if !ok || msg != tea.KeyOf(model.ItemDropped{To: model.ItemLoc{Kind: model.ItemLocNone}}) {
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

// Review Focus 4: ESC mid-drag cancels and never quits.
func TestEscapeAction(t *testing.T) {
	_, m := partyFixture()
	if got := escapeAction(m); got != tea.KeyOf(model.ExpeditionAbandoned{}) {
		t.Errorf("no drag: %#v, want ExpeditionAbandoned", got)
	}
	m.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0)}
	if got := escapeAction(m); got != tea.KeyOf(model.ItemDragCancelled{}) {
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

// hubFixture is partyFixture's regions over a hub of a 2-zone route: z1
// open, z2 locked behind it.
func hubFixture() ([]renderer.HitRegion, tea.Model) {
	regions, m := partyFixture()
	m.Phase = model.PhaseHub
	m.Content = template.Content{Route: template.Route{Zones: []template.Zone{
		{ID: "z1", Name: "Zone One", Fights: 2},
		{ID: "z2", Name: "Zone Two", Fights: 2, Requires: []string{"z1"}},
	}}}
	m.Campaign.Cleared = map[string]bool{}
	return regions, m
}

// Review Focus 4: ESC in the hub cancels a drag before it leaves.
func TestEscapeAction_Hub(t *testing.T) {
	_, m := hubFixture()
	if got := escapeAction(m); got != tea.KeyOf(model.CampaignLeft{}) {
		t.Errorf("hub, no drag: %#v, want CampaignLeft", got)
	}
	m.ItemDrag = model.ItemDragState{Active: true, From: bagCell(0)}
	if got := escapeAction(m); got != tea.KeyOf(model.ItemDragCancelled{}) {
		t.Errorf("hub, drag: %#v, want ItemDragCancelled", got)
	}
}

func TestChoiceKey(t *testing.T) {
	_, hub := hubFixture()
	if k, ok := choiceKey(hub, 0); !ok || k != tea.KeyOf(model.ZoneSelected{ZoneID: "z1"}) {
		t.Errorf("hub key 1 = %#v, %v; want ZoneSelected z1", k, ok)
	}
	if k, ok := choiceKey(hub, 1); !ok || k != tea.KeyOf(model.ZoneSelected{ZoneID: "z2"}) {
		t.Errorf("hub key 2 = %#v, %v; want ZoneSelected z2 (Update refuses it while locked)", k, ok)
	}
	if _, ok := choiceKey(hub, 5); ok {
		t.Error("hub key 6 maps past the zones")
	}
	_, between := partyFixture()
	if k, ok := choiceKey(between, 1); !ok || k != tea.KeyOf(model.ChoiceSelected{Index: 1}) {
		t.Errorf("between fights key 2 = %#v, %v; want ChoiceSelected 1", k, ok)
	}
}

func TestPressAction_HubCard(t *testing.T) {
	regions, m := hubFixture()
	if k, ok := pressAction(regions, image.Pt(50, 40), m); !ok || k != tea.KeyOf(model.ZoneSelected{ZoneID: "z1"}) {
		t.Errorf("hub card press = %#v, %v; want ZoneSelected z1", k, ok)
	}
}
