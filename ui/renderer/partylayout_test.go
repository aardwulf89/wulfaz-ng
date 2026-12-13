package renderer

import (
	"image"
	"slices"
	"testing"

	"wulfaz/internal/entity"
)

// partyRoster: the 5 player units.
func partyRoster() []entity.Unit {
	return []entity.Unit{{ID: "p1"}, {ID: "p2"}, {ID: "p3"}, {ID: "p4"}, {ID: "p5"}}
}

func checkPartyInvariants(t *testing.T, center image.Rectangle, p Party) {
	t.Helper()
	in := func(name string, r image.Rectangle) {
		if r.Empty() || !r.In(center) {
			t.Errorf("%s %v is empty or outside center %v", name, r, center)
		}
	}
	var blocks []image.Rectangle
	var names []string
	add := func(name string, r image.Rectangle) {
		in(name, r)
		blocks = append(blocks, r)
		names = append(names, name)
	}
	for i, r := range p.Cards {
		add("card"+string(rune('0'+i)), r)
	}
	for _, id := range p.Order {
		add("tile "+id, p.Tiles[id])
	}
	add("bag header", p.BagHeader)
	add("bag area", p.BagArea)
	for i := range blocks {
		for j := i + 1; j < len(blocks); j++ {
			if blocks[i].Overlaps(blocks[j]) {
				t.Errorf("%s %v overlaps %s %v", names[i], blocks[i], names[j], blocks[j])
			}
		}
	}
	for id, s := range p.Slots {
		for k, r := range s {
			if !r.In(p.Tiles[id]) {
				t.Errorf("slot %s/%d %v outside tile %v", id, k, r, p.Tiles[id])
			}
		}
	}
	if len(p.BagCells) != p.BagRows*BagCols {
		t.Errorf("len(BagCells) = %d, want %d", len(p.BagCells), p.BagRows*BagCols)
	}
	for i, r := range p.BagCells {
		if !r.In(p.BagArea) {
			t.Errorf("bag cell %d %v outside bag area %v", i, r, p.BagArea)
		}
	}
	if want := []string{"p1", "p2", "p3", "p4", "p5"}; !slices.Equal(p.Order, want) {
		t.Errorf("Order = %v, want %v", p.Order, want)
	}
}

func TestPartyLayout_FiveTilesFit(t *testing.T) {
	center := image.Rect(0, 0, 1120, 630)
	p := PartyLayout(center, partyRoster(), 3)
	if want := []string{"p1", "p2", "p3", "p4", "p5"}; !slices.Equal(p.Order, want) {
		t.Fatalf("Order = %v, want %v", p.Order, want)
	}
	// tileW is floored over partyTiles tiles, so up to partyTiles-1 px of the
	// row width can go unused.
	if gap := center.Max.X - boardMargin - p.Tiles["p5"].Max.X; gap < 0 || gap >= partyTiles {
		t.Errorf("last tile ends %d px short of the right margin, want the row filled", gap)
	}
	for i, id := range p.Order {
		r := p.Tiles[id]
		if r.Empty() || !r.In(center) {
			t.Errorf("tile %s %v is empty or outside center %v", id, r, center)
		}
		if _, ok := p.Slots[id]; !ok {
			t.Errorf("tile %s has no slots", id)
		}
		for _, other := range p.Order[i+1:] {
			if r.Overlaps(p.Tiles[other]) {
				t.Errorf("tile %s %v overlaps %s %v", id, r, other, p.Tiles[other])
			}
		}
	}
}

func TestPartyLayout_MinCenter(t *testing.T) {
	center := image.Rect(224, 30, 896, 590) // 672x560
	p := PartyLayout(center, partyRoster(), 3)
	checkPartyInvariants(t, center, p)
	if p.Cell < 16 {
		t.Errorf("Cell = %d, want >= 16", p.Cell)
	}
	if p.BagRows < 3 {
		t.Errorf("BagRows = %d, want >= 3", p.BagRows)
	}
}

func TestPartyLayout_LargeCenter(t *testing.T) {
	center := image.Rect(384, 30, 1536, 1030) // 1152x1000
	p := PartyLayout(center, partyRoster(), 3)
	checkPartyInvariants(t, center, p)
	if p.Cell != 32 {
		t.Errorf("Cell = %d, want 32", p.Cell)
	}
}

func TestPartyLayout_SlotCells(t *testing.T) {
	p := PartyLayout(image.Rect(224, 30, 896, 590), partyRoster(), 3)
	s, ok := p.Slots["p1"]
	if !ok {
		t.Fatal("p1 has no slots")
	}
	if s[0].Min != p.NetOrigin["p1"] {
		t.Errorf("slot 0 at %v, want net origin %v", s[0].Min, p.NetOrigin["p1"])
	}
	if want := p.NetOrigin["p1"].Add(image.Pt(0, 2*p.Cell)); s[1].Min != want {
		t.Errorf("slot 1 at %v, want %v", s[1].Min, want)
	}
	if s[0].Dx() != p.Cell || s[0].Dy() != p.Cell {
		t.Errorf("slot size %v, want %d square", s[0].Size(), p.Cell)
	}
}

func TestClampBagScroll(t *testing.T) {
	for _, tc := range []struct{ scroll, bagLen, rows, want int }{
		{5, 0, 3, 0},
		{5, 13, 2, 1},
		{-1, 20, 2, 0},
		{1, 6, 2, 0},
		{1, 13, 2, 1},
	} {
		if got := ClampBagScroll(tc.scroll, tc.bagLen, tc.rows); got != tc.want {
			t.Errorf("ClampBagScroll(%d, %d, %d) = %d, want %d", tc.scroll, tc.bagLen, tc.rows, got, tc.want)
		}
	}
}

func TestBagRowsHidden(t *testing.T) {
	above, below := BagRowsHidden(1, 25, 2)
	if above != 1 || below != 2 {
		t.Errorf("BagRowsHidden(1, 25, 2) = %d, %d; want 1, 2", above, below)
	}
	above, below = BagRowsHidden(9, 7, 3) // clamped to 0; 2 rows fit
	if above != 0 || below != 0 {
		t.Errorf("BagRowsHidden(9, 7, 3) = %d, %d; want 0, 0", above, below)
	}
}

// The hub's strip holds one card per zone; the rest of the view does not move.
func TestPartyLayout_CardCount(t *testing.T) {
	center := image.Rect(224, 30, 896, 590)
	five, three := PartyLayout(center, partyRoster(), 5), PartyLayout(center, partyRoster(), 3)
	if len(five.Cards) != 5 || len(three.Cards) != 3 {
		t.Fatalf("cards = %d and %d, want 5 and 3", len(five.Cards), len(three.Cards))
	}
	if five.BagArea != three.BagArea || five.Cards[0].Dy() != three.Cards[0].Dy() {
		t.Errorf("bag area %v vs %v: the card count moved the view", five.BagArea, three.BagArea)
	}
	for i := 1; i < len(five.Cards); i++ {
		if five.Cards[i].Min.X <= five.Cards[i-1].Max.X-1 {
			t.Errorf("cards %d and %d overlap", i-1, i)
		}
	}
}
