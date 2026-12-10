package template

import (
	"fmt"

	"wulfaz/internal/entity"

	"github.com/sblinch/kdl-go/document"
)

// Item effect kinds (spec G Q10).
const (
	ItemSetSide = "set_side" // each selected face becomes {Type, Value}
	ItemAddPips = "add_pips" // each selected non-blank face gains Amount
	ItemMaxHP   = "max_hp"   // effective max_health += Amount
)

// SideAll selects all six faces.
const SideAll = "all"

// SideIndex maps a side name to its face index in the dice net: 0 top,
// 1 left, 2 middle, 3 right, 4 rightmost, 5 bottom. SideAll is not in it.
var SideIndex = map[string]int{
	"top": 0, "left": 1, "middle": 2, "right": 3, "rightmost": 4, "bottom": 5,
}

// ItemTemplate is one item: content, with no per-instance state.
type ItemTemplate struct {
	ID          string
	Name        string
	Description string
	Effects     []ItemEffect
}

// ItemEffect is one effect of an item. Side and Match are the selector
// (exactly one, for the side kinds); Type and Value are set_side's face;
// Amount is add_pips' or max_hp's change.
type ItemEffect struct {
	Kind   string
	Side   string
	Match  string
	Type   string
	Value  int
	Amount int
}

// parseItem parses an "item" node. Semantic checks are in ValidateContent.
func parseItem(node *document.Node, filename string) (ItemTemplate, error) {
	id, err := getStringProp(node, "id")
	if err != nil {
		return ItemTemplate{}, &ParseError{File: filename, Node: "item", Field: "id", Message: err.Error()}
	}
	it := ItemTemplate{ID: id, Name: getOptStringProp(node, "name", id)}
	if d := findChild(node, "description"); d != nil {
		if args := getStringArgs(d); len(args) > 0 {
			it.Description = args[0]
		}
	}
	for _, e := range findChildren(node, "effect") {
		it.Effects = append(it.Effects, ItemEffect{
			Kind:   getOptStringProp(e, "kind", ""),
			Side:   getOptStringProp(e, "side", ""),
			Match:  getOptStringProp(e, "match", ""),
			Type:   getOptStringProp(e, "type", ""),
			Value:  getOptIntProp(e, "value", 0),
			Amount: getOptIntProp(e, "amount", 0),
		})
	}
	return it, nil
}

// LoadItemsFromDir loads all .kdl files from dir and registers item templates.
func LoadItemsFromDir(dir string, reg *Registry) error {
	return loadNodesFromDir(dir, "item", func(node *document.Node, filename string) error {
		it, err := parseItem(node, filename)
		if err != nil {
			return err
		}
		if _, dup := reg.GetItem(it.ID); dup {
			return fmt.Errorf("duplicate item id %q", it.ID)
		}
		reg.RegisterItem(it)
		return nil
	})
}

func validFaceType(s string) bool {
	switch entity.DieType(s) {
	case entity.DieDamage, entity.DieShield, entity.DieHeal, entity.DieBlank, entity.DieMana:
		return true
	}
	return false
}

// validateItems checks every item in ID order (spec G Q10), and that at
// least one exists.
func validateItems(reg *Registry) []string {
	if len(reg.items) == 0 {
		return []string{"no items (content needs at least one)"}
	}
	var errs []string
	for _, it := range sortedValues(reg.items) {
		if it.ID == "" {
			errs = append(errs, `item with an empty id ("" means an empty slot)`)
		}
		if len(it.Effects) == 0 {
			errs = append(errs, fmt.Sprintf("item %q: no effects", it.ID))
		}
		for i, e := range it.Effects {
			if msg := effectError(e); msg != "" {
				errs = append(errs, fmt.Sprintf("item %q: effect %d: %s", it.ID, i+1, msg))
			}
		}
	}
	return errs
}

// effectError returns what is wrong with e, or "".
func effectError(e ItemEffect) string {
	switch e.Kind {
	case ItemSetSide, ItemAddPips:
		if (e.Side == "") == (e.Match == "") {
			return e.Kind + " needs exactly one of side or match"
		}
		if _, ok := SideIndex[e.Side]; e.Side != "" && e.Side != SideAll && !ok {
			return fmt.Sprintf("unknown side %q", e.Side)
		}
		if e.Match != "" && !validFaceType(e.Match) {
			return fmt.Sprintf("unknown match %q", e.Match)
		}
	case ItemMaxHP:
		if e.Side != "" || e.Match != "" {
			return "max_hp takes no side or match"
		}
	default:
		return fmt.Sprintf("unknown kind %q", e.Kind)
	}
	// Stray parameters are typos (amount= for value=), not no-ops.
	if e.Kind == ItemSetSide && e.Amount != 0 {
		return "set_side takes no amount"
	}
	if e.Kind != ItemSetSide && (e.Type != "" || e.Value != 0) {
		return e.Kind + " takes no type or value"
	}
	if e.Kind == ItemSetSide {
		if !validFaceType(e.Type) {
			return fmt.Sprintf("unknown face type %q", e.Type)
		}
		if e.Value < 0 {
			return fmt.Sprintf("set_side value %d < 0", e.Value)
		}
		return ""
	}
	if e.Amount == 0 {
		return e.Kind + " amount must not be 0"
	}
	return ""
}
