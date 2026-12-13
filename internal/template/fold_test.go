package template

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
)

// faces parses "D1 S4 H7 -" into die faces (D damage, S shield, H heal, - blank 0).
func faces(s string) []entity.DieFace {
	var out []entity.DieFace
	for f := range strings.FieldsSeq(s) {
		if f == "-" {
			out = append(out, entity.DieFace{Type: entity.DieBlank})
			continue
		}
		v, _ := strconv.Atoi(f[1:])
		t := map[byte]entity.DieType{'D': entity.DieDamage, 'S': entity.DieShield, 'H': entity.DieHeal}[f[0]]
		out = append(out, entity.DieFace{Type: t, Value: v})
	}
	return out
}

func foldUnit() entity.Unit {
	return entity.Unit{
		ID: "p1", TemplateID: "brawler", Position: 2,
		Attributes: map[string]core.Attribute{
			"health":     {Name: "health", Base: 5, Min: 0},
			"max_health": {Name: "max_health", Base: 8},
		},
		Die: entity.Die{Faces: faces("D1 D2 D2 D3 - -")},
	}
}

func item(id string, effects ...ItemEffect) ItemTemplate {
	return ItemTemplate{ID: id, Name: id, Effects: effects}
}

func TestEffectiveUnit(t *testing.T) {
	items := map[string]ItemTemplate{
		"big_shield":    item("big_shield", ItemEffect{Kind: ItemSetSide, Side: "left", Type: "shield", Value: 4}),
		"castor_root":   item("castor_root", ItemEffect{Kind: ItemSetSide, Match: "blank", Type: "heal", Value: 1}),
		"plus_all":      item("plus_all", ItemEffect{Kind: ItemAddPips, Side: SideAll, Amount: 1}),
		"wooden_armour": item("wooden_armour", ItemEffect{Kind: ItemMaxHP, Amount: 2}, ItemEffect{Kind: ItemAddPips, Side: SideAll, Amount: -1}),
		"citrine_ring":  item("citrine_ring", ItemEffect{Kind: ItemAddPips, Side: "rightmost", Amount: 1}),
		"heart_right":   item("heart_right", ItemEffect{Kind: ItemSetSide, Side: "rightmost", Type: "heal", Value: 7}),
		"shield_plus":   item("shield_plus", ItemEffect{Kind: ItemAddPips, Match: "shield", Amount: 2}),
		"drain":         item("drain", ItemEffect{Kind: ItemMaxHP, Amount: -20}),
	}
	cases := []struct {
		name      string
		slots     [2]string
		wantFaces string
		wantMax   int
	}{
		{"empty slots", [2]string{}, "D1 D2 D2 D3 - -", 8},
		{"big_shield", [2]string{"big_shield", ""}, "D1 S4 D2 D3 - -", 8},
		{"castor_root (match blank)", [2]string{"castor_root", ""}, "D1 D2 D2 D3 H1 H1", 8},
		{"blank ignores add_pips", [2]string{"plus_all", ""}, "D2 D3 D3 D4 - -", 8},
		{"floor at 0 (wooden_armour)", [2]string{"wooden_armour", ""}, "D0 D1 D1 D2 - -", 10},
		{"add after set", [2]string{"big_shield", "plus_all"}, "D2 S5 D3 D4 - -", 8},
		{"later set wins", [2]string{"citrine_ring", "heart_right"}, "D1 D2 D2 D3 H7 -", 8},
		{"match reads current die", [2]string{"big_shield", "shield_plus"}, "D1 S6 D2 D3 - -", 8},
		{"max hp floor 1", [2]string{"drain", ""}, "D1 D2 D2 D3 - -", 1},
		{"unknown item skipped", [2]string{"nope", ""}, "D1 D2 D2 D3 - -", 8},
		{"slot 1 alone", [2]string{"", "big_shield"}, "D1 S4 D2 D3 - -", 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EffectiveUnit(foldUnit(), tc.slots, items)
			if want := faces(tc.wantFaces); !reflect.DeepEqual(got.Die.Faces, want) {
				t.Errorf("faces = %v, want %v", got.Die.Faces, want)
			}
			if got.Attributes["max_health"].Base != tc.wantMax {
				t.Errorf("max_health = %d, want %d", got.Attributes["max_health"].Base, tc.wantMax)
			}
			if got.Attributes["health"].Base != 5 {
				t.Errorf("health = %d, want 5 (the fold leaves health alone)", got.Attributes["health"].Base)
			}
			if got.ID != "p1" || got.TemplateID != "brawler" || got.Position != 2 {
				t.Errorf("identity = (%s, %s, %d), want (p1, brawler, 2)", got.ID, got.TemplateID, got.Position)
			}
		})
	}
}

func TestEffectiveUnit_NoAliasing(t *testing.T) {
	items := map[string]ItemTemplate{
		"big_shield":   item("big_shield", ItemEffect{Kind: ItemSetSide, Side: "left", Type: "shield", Value: 4}),
		"leather_vest": item("leather_vest", ItemEffect{Kind: ItemMaxHP, Amount: 1}),
	}
	in := foldUnit()
	got := EffectiveUnit(in, [2]string{"big_shield", "leather_vest"}, items)
	if !in.Die.Faces[1].Equal(entity.DieFace{Type: entity.DieDamage, Value: 2}) {
		t.Errorf("input face 1 = %v, want D2 (the fold wrote through)", in.Die.Faces[1])
	}
	if in.Attributes["max_health"].Base != 8 {
		t.Errorf("input max_health = %d, want 8", in.Attributes["max_health"].Base)
	}
	got.Die.Faces[0] = entity.DieFace{Type: entity.DieHeal, Value: 99}
	got.Attributes["max_health"] = core.Attribute{Name: "max_health", Base: 99}
	if in.Die.Faces[0].Value != 1 || in.Attributes["max_health"].Base != 8 {
		t.Error("the result shares dice or attributes with the input")
	}
}

// An empty slot never matches an item, even one registered under "".
func TestEffectiveUnit_EmptySlotIgnoresEmptyID(t *testing.T) {
	items := map[string]ItemTemplate{"": item("", ItemEffect{Kind: ItemMaxHP, Amount: 5})}
	if got := EffectiveUnit(foldUnit(), [2]string{}, items); got.Attributes["max_health"].Base != 8 {
		t.Errorf("max_health = %d, want 8 (empty slots apply nothing)", got.Attributes["max_health"].Base)
	}
}

func TestEffectiveUnit_NoDice(t *testing.T) {
	items := map[string]ItemTemplate{
		"big_shield": item("big_shield", ItemEffect{Kind: ItemSetSide, Side: "left", Type: "shield", Value: 4}),
	}
	u := foldUnit()
	u.Die = entity.Die{}
	got := EffectiveUnit(u, [2]string{"big_shield", ""}, items)
	if got.HasDie() {
		t.Errorf("die = %v, want none", got.Die)
	}
}

func TestApplyItemEffect_SkipsStasis(t *testing.T) {
	stasis := entity.DieFace{Type: entity.DieDamage, Value: 3, Keywords: []entity.Keyword{entity.KeywordStasis}}
	u := entity.Unit{Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 2}, stasis}}}

	got := applyItemEffect(entity.Unit{Die: entity.CopyDie(u.Die)}, ItemEffect{Kind: ItemAddPips, Side: SideAll, Amount: 2})
	if !got.Die.Faces[0].Equal(entity.DieFace{Type: entity.DieDamage, Value: 4}) || !got.Die.Faces[1].Equal(stasis) {
		t.Errorf("add_pips: got %+v, want [D4, D3 stasis]", got.Die.Faces)
	}

	got = applyItemEffect(entity.Unit{Die: entity.CopyDie(u.Die)}, ItemEffect{Kind: ItemSetSide, Side: SideAll, Type: "heal", Value: 1})
	if !got.Die.Faces[0].Equal(entity.DieFace{Type: entity.DieHeal, Value: 1}) || !got.Die.Faces[1].Equal(stasis) {
		t.Errorf("set_side: got %+v, want [H1, D3 stasis]", got.Die.Faces)
	}
}
