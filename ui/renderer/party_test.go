package renderer

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

func fixedMeasure(s string) int { return 6 * utf8.RuneCountInString(s) }

func TestWrapText_LongDescription(t *testing.T) {
	s := "Left side becomes Shield 4 and all other sides gain plus one"
	lines := wrapText(s, 120, fixedMeasure)
	if len(lines) < 2 {
		t.Fatalf("got %d lines, want a wrap: %q", len(lines), lines)
	}
	for _, l := range lines {
		if fixedMeasure(l) > 120 {
			t.Errorf("line %q measures %d > 120", l, fixedMeasure(l))
		}
	}
	if got := strings.Join(lines, " "); got != s {
		t.Errorf("joined = %q, want %q", got, s)
	}
}

func TestWrapText_LongWordIsCut(t *testing.T) {
	lines := wrapText("Supercalifragilistic", 48, fixedMeasure)
	for _, l := range lines {
		if fixedMeasure(l) > 48 {
			t.Errorf("line %q measures %d > 48", l, fixedMeasure(l))
		}
	}
	if strings.Join(lines, "") != "Supercalifragilistic" {
		t.Errorf("lines %q lose text", lines)
	}
}

func TestFitText_Ellipsis(t *testing.T) {
	got := fitText("Wooden Armour", 48, fixedMeasure)
	if !strings.HasSuffix(got, "…") || fixedMeasure(got) > 48 {
		t.Errorf("fitText = %q (%d), want ellipsized within 48", got, fixedMeasure(got))
	}
	if got := fitText("Vest", 48, fixedMeasure); got != "Vest" {
		t.Errorf("fitText(Vest) = %q, want unchanged", got)
	}
}

func TestItemAbbrev(t *testing.T) {
	for in, want := range map[string]string{"Big Shield": "BS", "Leather Vest": "LV", "Castor": "CA", "": ""} {
		if got := itemAbbrev(in); got != want {
			t.Errorf("itemAbbrev(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDisplayName(t *testing.T) {
	if got := DisplayName("small_mech"); got != "Small Mech" {
		t.Errorf("DisplayName = %q, want Small Mech", got)
	}
}

func TestFightCardLines(t *testing.T) {
	opt := model.FightOption{Name: "Goblin Chief", ZoneName: "Borderlands", Fight: 4, Boss: true, EnemyUnits: []entity.Unit{
		{TemplateID: "warchief", Tags: []core.Tag{"command"}},
		{TemplateID: "goblin"},
		{TemplateID: "goblin"},
	}}
	want := []string{"Fight 4/20 — Borderlands", "BOSS", "Goblin Chief", "2× Goblin"}
	if got := fightCardLines(opt, 20); !reflect.DeepEqual(got, want) {
		t.Errorf("fightCardLines = %q, want %q", got, want)
	}
	opt.Boss = false
	if got := fightCardLines(opt, 20); slices.Contains(got, "BOSS") {
		t.Errorf("normal fight lines %q contain BOSS", got)
	}
}

func TestPreviewSlots_Swap(t *testing.T) {
	m := tea.Model{
		Phase:    model.PhaseInterCombat,
		Bag:      []string{"a"},
		Equipped: map[string][2]string{"p1": {"c", ""}},
	}
	target := slotLoc("p1", 0)
	if got := previewSlots(m, target); !reflect.DeepEqual(got, m.Equipped) {
		t.Errorf("no drag: %v, want Equipped", got)
	}
	m.ItemDrag = model.ItemDragState{Active: true, From: bagLoc(0)}
	got := previewSlots(m, target)
	if got["p1"] != [2]string{"a", ""} {
		t.Errorf("drag onto filled slot: p1 = %v, want [a \"\"]", got["p1"])
	}
	if m.Equipped["p1"] != [2]string{"c", ""} {
		t.Error("previewSlots changed m.Equipped")
	}
	if got := previewSlots(m, bagLoc(0)); !reflect.DeepEqual(got, m.Equipped) {
		t.Errorf("bag target: %v, want Equipped", got)
	}
}

// In a cross-unit swap the origin tile previews the displaced item it will
// receive, not only the target tile (G3 final review, Minor 1).
func TestTileSlots_SwapPreviewsBothTiles(t *testing.T) {
	m := tea.Model{
		Phase:    model.PhaseInterCombat,
		Equipped: map[string][2]string{"p1": {"x", ""}, "p2": {"y", ""}, "p3": {"z", ""}},
		ItemDrag: model.ItemDragState{Active: true, From: slotLoc("p1", 0)},
	}
	target := slotLoc("p2", 0)
	eq := previewSlots(m, target)
	cases := []struct {
		id      string
		slots   [2]string
		preview bool
	}{
		{"p1", [2]string{"y", ""}, true},
		{"p2", [2]string{"x", ""}, true},
		{"p3", [2]string{"z", ""}, false},
	}
	for _, c := range cases {
		slots, preview := tileSlots(m, target, eq, c.id)
		if slots != c.slots || preview != c.preview {
			t.Errorf("tileSlots(%s) = %v, %v; want %v, %v", c.id, slots, preview, c.slots, c.preview)
		}
	}
	// A drop that leaves the slot (to the bag) previews nothing on the origin.
	if _, preview := tileSlots(m, bagLoc(0), previewSlots(m, bagLoc(0)), "p1"); preview {
		t.Error("bag target: origin tile previewed")
	}
}

// Lines past a card's room end in an ellipsis on the last line shown
// (G3 final review, Minor 2).
func TestClipLines(t *testing.T) {
	lines := []string{"one", "two", "three"}
	if got := clipLines(lines, 3, 60, fixedMeasure); !reflect.DeepEqual(got, lines) {
		t.Errorf("fits: %q, want unchanged", got)
	}
	got := clipLines(lines, 2, 60, fixedMeasure)
	if len(got) != 2 || got[0] != "one" || got[1] != "two…" {
		t.Errorf("clipped = %q, want [one two…]", got)
	}
	got = clipLines([]string{"abcdefghij", "k"}, 1, 60, fixedMeasure)
	if len(got) != 1 || !strings.HasSuffix(got[0], "…") || fixedMeasure(got[0]) > 60 {
		t.Errorf("full last line = %q, want ellipsized within 60", got)
	}
	if got := clipLines(lines, 0, 60, fixedMeasure); len(got) != 0 {
		t.Errorf("no room: %q, want none", got)
	}
}

// The highlighted bag cell is where the item lands: a cell past the bag's
// end means the end of the bag (G3 final review, Minor 3).
func TestBagLanding(t *testing.T) {
	m := tea.Model{
		Bag:      []string{"a", "b", "c"},
		Equipped: map[string][2]string{"p1": {"x", ""}},
		ItemDrag: model.ItemDragState{Active: true},
	}
	cases := []struct {
		from, target, want model.ItemLoc
	}{
		{slotLoc("p1", 0), bagLoc(1), bagLoc(1)},
		{slotLoc("p1", 0), bagLoc(3), bagLoc(3)},
		{slotLoc("p1", 0), bagLoc(9), bagLoc(3)},
		{bagLoc(0), bagLoc(9), bagLoc(2)},
		{bagLoc(0), bagLoc(1), bagLoc(1)},
		{slotLoc("p1", 0), slotLoc("p1", 1), slotLoc("p1", 1)},
		{slotLoc("p1", 0), noneLoc, noneLoc},
	}
	for _, c := range cases {
		m.ItemDrag.From = c.from
		if got := bagLanding(m, c.target); got != c.want {
			t.Errorf("from %+v to %+v: %+v, want %+v", c.from, c.target, got, c.want)
		}
	}
}
