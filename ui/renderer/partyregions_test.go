package renderer

import (
	"image"
	"slices"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

func slotLoc(id string, s int) model.ItemLoc {
	return model.ItemLoc{Kind: model.ItemLocSlot, UnitID: id, Slot: s}
}

func bagLoc(i int) model.ItemLoc { return model.ItemLoc{Kind: model.ItemLocBag, BagIndex: i} }

var noneLoc = model.ItemLoc{Kind: model.ItemLocNone}

func TestDropTarget(t *testing.T) {
	// p1's tile spans y 100..200 (center 150); its slot boxes sit at the
	// left; a card above; a bag cell below.
	regions := []HitRegion{
		{Rect: image.Rect(0, 0, 100, 80), Type: "card", Index: 0, DieIndex: -1},
		{Rect: image.Rect(10, 110, 30, 130), Type: "slot", UnitID: "p1", Loc: slotLoc("p1", 0), DieIndex: -1},
		{Rect: image.Rect(10, 170, 30, 190), Type: "slot", UnitID: "p1", Loc: slotLoc("p1", 1), DieIndex: -1},
		{Rect: image.Rect(0, 220, 60, 240), Type: "bag", Loc: bagLoc(4), DieIndex: -1},
		{Rect: image.Rect(0, 100, 100, 200), Type: "unit", UnitID: "p1", DieIndex: -1},
	}
	equipped := map[string][2]string{"p1": {"", ""}}
	for _, tc := range []struct {
		name string
		pt   image.Point
		want model.ItemLoc
	}{
		{"slot 1 box", image.Pt(20, 180), slotLoc("p1", 1)},
		{"slot 0 box", image.Pt(20, 120), slotLoc("p1", 0)},
		{"bag cell", image.Pt(30, 230), bagLoc(4)},
		{"tile upper half", image.Pt(70, 120), slotLoc("p1", 0)},
		{"tile lower half", image.Pt(70, 170), slotLoc("p1", 1)},
		{"beside the tile", image.Pt(150, 120), noneLoc},
		{"card", image.Pt(50, 40), noneLoc},
		{"empty space", image.Pt(500, 500), noneLoc},
	} {
		if got := DropTarget(regions, tc.pt, equipped); got != tc.want {
			t.Errorf("%s: DropTarget(%v) = %+v, want %+v", tc.name, tc.pt, got, tc.want)
		}
	}
}

func partyModel(bagLen int) tea.Model {
	m := tea.Model{
		Phase:      model.PhaseInterCombat,
		ChoiceType: model.ChoiceReward,
		RewardOptions: []model.RewardOption{
			{Kind: model.KindItem, ItemID: "a"}, {Kind: model.KindItem, ItemID: "b"},
		},
		PlayerRoster: partyRoster(),
		Equipped:     map[string][2]string{},
	}
	for _, u := range m.PlayerRoster {
		m.Equipped[u.ID] = [2]string{}
	}
	for range bagLen {
		m.Bag = append(m.Bag, "a")
	}
	return m
}

func TestPartyRegions_Order(t *testing.T) {
	m := partyModel(3)
	p := PartyLayout(image.Rect(224, 30, 896, 590), m.PlayerRoster, 3)
	rs := PartyRegions(p, m, 0)
	if len(rs) < 2 || rs[0].Type != "card" || rs[0].Index != 0 || rs[1].Type != "card" || rs[1].Index != 1 {
		t.Fatalf("first regions = %+v, want cards 0 and 1", rs[:min(2, len(rs))])
	}
	cards, slots, bags, units := 0, 0, 0, 0
	seenUnit := false
	for _, r := range rs {
		switch r.Type {
		case "card":
			cards++
		case "slot":
			slots++
		case "bag":
			bags++
		case "unit":
			units++
			seenUnit = true
			continue
		}
		if seenUnit {
			t.Errorf("%s region after a unit region", r.Type)
		}
	}
	if cards != 2 || slots != 10 || bags != p.BagRows*BagCols || units != 5 {
		t.Errorf("counts card %d slot %d bag %d unit %d", cards, slots, bags, units)
	}
	for _, r := range rs {
		if r.Type == "slot" && (r.Loc.Kind != model.ItemLocSlot || r.Loc.UnitID != r.UnitID) {
			t.Errorf("slot region %+v has wrong Loc", r)
		}
	}
}

func firstBag(rs []HitRegion) HitRegion {
	for _, r := range rs {
		if r.Type == "bag" {
			return r
		}
	}
	return HitRegion{}
}

func TestPartyRegions_BagIndexUsesScroll(t *testing.T) {
	m := partyModel(20)
	p := PartyLayout(image.Rect(224, 30, 896, 590), m.PlayerRoster, 3)
	p.BagRows = 2
	p.BagCells = p.BagCells[:2*BagCols]
	if got := firstBag(PartyRegions(p, m, 1)).Loc; got != bagLoc(6) {
		t.Errorf("scroll 1: first bag Loc %+v, want bag 6", got)
	}
	m = partyModel(7)
	if got := firstBag(PartyRegions(p, m, 5)).Loc; got != bagLoc(0) {
		t.Errorf("scroll 5 of 7 items: first bag Loc %+v, want bag 0", got)
	}
}

func TestPartyRegions_FightCards(t *testing.T) {
	m := partyModel(0)
	m.ChoiceType = model.ChoiceFight
	m.NextFight, m.HasNextFight = model.FightOption{Fight: 1}, true
	p := PartyLayout(image.Rect(224, 30, 896, 590), m.PlayerRoster, 3)
	n := 0
	for _, r := range PartyRegions(p, m, 0) {
		if r.Type == "card" {
			if r.Rect != p.Cards[r.Index] {
				t.Errorf("card %d rect %v, want %v", r.Index, r.Rect, p.Cards[r.Index])
			}
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d fight cards, want 1", n)
	}
	m.HasNextFight = false
	for _, r := range PartyRegions(p, m, 0) {
		if r.Type == "card" {
			t.Error("a card region before the fight card is drawn")
		}
	}
}

// A unit with no Equipped entry gets no slot regions: DropTarget's
// tile rule already rejects such a unit, and a slot drop there would be
// refused by Update every frame (G3 final review, Minor 4).
func TestPartyRegions_NoSlotsWithoutEquippedEntry(t *testing.T) {
	m := partyModel(0)
	gone := m.PlayerRoster[0].ID
	delete(m.Equipped, gone)
	p := PartyLayout(image.Rect(224, 30, 896, 590), m.PlayerRoster, 3)
	slots := 0
	for _, r := range PartyRegions(p, m, 0) {
		if r.Type == "slot" {
			slots++
			if r.UnitID == gone {
				t.Errorf("slot region for %s, which has no Equipped entry", gone)
			}
		}
	}
	if slots != 8 {
		t.Errorf("slot regions = %d, want 8", slots)
	}
}

// A drop on any visible bag cell is a listed action (J1 final review): a cell
// past the last item drops at the end of the bag, as before J1; an unlisted
// target left the drag stuck to the pointer with the button up.
func TestPartyRegions_EveryBagCellIsAListedDrop(t *testing.T) {
	m := partyModel(1)
	m.ItemDrag = model.ItemDragState{Active: true, From: slotLoc("p1", 0)}
	m.Equipped = map[string][2]string{}
	for k := range partyModel(1).Equipped {
		m.Equipped[k] = [2]string{}
	}
	m.Equipped["p1"] = [2]string{"a", ""}
	p := PartyLayout(image.Rect(224, 30, 896, 590), m.PlayerRoster, 3)
	for _, r := range PartyRegions(p, m, 0) {
		if r.Type != "bag" {
			continue
		}
		rt := tea.NewRuntime(m)
		if !rt.DoKey(tea.KeyFor[model.ItemDropped](tea.ActionKey{Loc: r.Loc}), 0) {
			t.Errorf("bag cell drop %+v is not a listed action", r.Loc)
		}
	}
}

// Review Focus 5: a locked zone's card has no hit region.
func TestPartyRegions_HubCardsOnlyOpenZones(t *testing.T) {
	m := partyModel(0)
	m.Phase = model.PhaseHub
	m.Content = campaignContent()
	m.Campaign.Cleared = map[string]bool{}
	p := PartyLayout(image.Rect(224, 30, 896, 590), m.PlayerRoster, StripCards(m))
	var cards []int
	for _, r := range PartyRegions(p, m, 0) {
		if r.Type == "card" {
			cards = append(cards, r.Index)
		}
	}
	if !slices.Equal(cards, []int{0}) {
		t.Errorf("card regions = %v, want only z1's (0)", cards)
	}
	m.Campaign.Cleared = map[string]bool{"z1": true}
	cards = nil
	for _, r := range PartyRegions(p, m, 0) {
		if r.Type == "card" {
			cards = append(cards, r.Index)
		}
	}
	if !slices.Equal(cards, []int{0, 1, 2}) {
		t.Errorf("card regions after z1 = %v, want z1, z2 and any-of (0 1 2)", cards)
	}
}
