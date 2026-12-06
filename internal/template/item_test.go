package template

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseItem(t *testing.T) {
	src := `item id="big_shield" name="Big Shield" {
    description "Left side becomes Shield 4"
    effect kind="set_side" side="left" type="shield" value=4
}
item id="wooden_armour" name="Wooden Armour" {
    description "+2 max HP, all sides -1"
    effect kind="max_hp" amount=2
    effect kind="add_pips" side="all" amount=-1
}`
	want := []ItemTemplate{
		{ID: "big_shield", Name: "Big Shield", Description: "Left side becomes Shield 4",
			Effects: []ItemEffect{{Kind: "set_side", Side: "left", Type: "shield", Value: 4}}},
		{ID: "wooden_armour", Name: "Wooden Armour", Description: "+2 max HP, all sides -1",
			Effects: []ItemEffect{{Kind: "max_hp", Amount: 2}, {Kind: "add_pips", Side: "all", Amount: -1}}},
	}
	for i, chunk := range strings.SplitAfter(src, "\n}") {
		if strings.TrimSpace(chunk) == "" {
			continue
		}
		got, err := parseItem(parseFirstNode(t, chunk), "test.kdl")
		if err != nil {
			t.Fatalf("parseItem: %v", err)
		}
		if !reflect.DeepEqual(got, want[i]) {
			t.Errorf("item %d:\n got %+v\nwant %+v", i, got, want[i])
		}
	}
}

func TestParseItem_MissingID(t *testing.T) {
	_, err := parseItem(parseFirstNode(t, `item name="X" {
    effect kind="max_hp" amount=1
}`), "test.kdl")
	var pe *ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *ParseError, got %v", err)
	}
}

func TestValidateContent_Items(t *testing.T) {
	cases := map[string]struct {
		effects []ItemEffect
		want    string
	}{
		"no effects":        {nil, `item "x": no effects`},
		"unknown kind":      {[]ItemEffect{{Kind: "explode"}}, `item "x": effect 1: unknown kind "explode"`},
		"set_side no sel":   {[]ItemEffect{{Kind: "set_side", Type: "shield", Value: 1}}, `item "x": effect 1: set_side needs exactly one of side or match`},
		"add_pips two sels": {[]ItemEffect{{Kind: "add_pips", Side: "left", Match: "blank", Amount: 1}}, `item "x": effect 1: add_pips needs exactly one of side or match`},
		"max_hp with sel":   {[]ItemEffect{{Kind: "max_hp", Side: "left", Amount: 1}}, `item "x": effect 1: max_hp takes no side or match`},
		"unknown side":      {[]ItemEffect{{Kind: "add_pips", Side: "up", Amount: 1}}, `item "x": effect 1: unknown side "up"`},
		"unknown match":     {[]ItemEffect{{Kind: "add_pips", Match: "fire", Amount: 1}}, `item "x": effect 1: unknown match "fire"`},
		"unknown face type": {[]ItemEffect{{Kind: "set_side", Side: "top", Type: "fire", Value: 1}}, `item "x": effect 1: unknown face type "fire"`},
		"negative value":    {[]ItemEffect{{Kind: "set_side", Side: "top", Type: "shield", Value: -1}}, `item "x": effect 1: set_side value -1 < 0`},
		"zero add_pips":     {[]ItemEffect{{Kind: "add_pips", Side: "all", Amount: 0}}, `item "x": effect 1: add_pips amount must not be 0`},
		"zero max_hp":       {[]ItemEffect{{Kind: "max_hp", Amount: 0}}, `item "x": effect 1: max_hp amount must not be 0`},
		"second effect bad": {[]ItemEffect{{Kind: "max_hp", Amount: 1}, {Kind: "explode"}}, `item "x": effect 2: unknown kind "explode"`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			reg := validContent()
			if err := ValidateContent(reg); err != nil {
				t.Fatalf("control: validContent() fails: %v", err)
			}
			reg.RegisterItem(ItemTemplate{ID: "x", Name: "X", Effects: tc.effects})
			err := ValidateContent(reg)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestValidateContent_NoItems(t *testing.T) {
	reg := validContent()
	reg.items = map[string]ItemTemplate{}
	err := ValidateContent(reg)
	if err == nil || !strings.Contains(err.Error(), "no items (content needs at least one)") {
		t.Errorf("err = %v, want the no-items error", err)
	}
}

func TestSnapshot_Items(t *testing.T) {
	reg := validContent()
	snap := reg.Snapshot()
	if _, ok := snap.Items["ok_item"]; !ok || len(snap.Items) != 1 {
		t.Errorf("Snapshot().Items = %v, want only ok_item", snap.Items)
	}
}
