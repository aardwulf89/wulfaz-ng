package template

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"wulfaz/internal/entity"

	"github.com/sblinch/kdl-go/document"
)

// ColumnHeight is the enemy column's height budget: the sum of the
// encounter's combat_width values (spec E Q4).
const ColumnHeight = 10

// EncounterTemplate describes an enemy composition. Units are the
// units in column order, top to bottom.
type EncounterTemplate struct {
	ID    string
	Name  string
	Zone  string // the route zone the encounter belongs to (spec H)
	Boss  bool   // a boss encounter, fought as its zone's last fight
	Units []string
}

// UnitLine places a player role template in its level-up line (spec E Q7).
type UnitLine struct {
	Role  string
	Level int
}

// Content is a serializable snapshot of the templates the run needs.
type Content struct {
	Units      map[string]entity.Unit
	Items      map[string]ItemTemplate // item ID → template (spec G Q10)
	Encounters []EncounterTemplate     // sorted by ID
	Lines      map[string]UnitLine     // template ID → role line; role templates only
	Route      Route                   // the run's zones in order (spec H)
	Keywords   map[entity.Keyword]KeywordText
}

// Pool returns the sorted template IDs of the (role, level) pool, nil when empty.
func (c Content) Pool(role string, level int) []string {
	var ids []string
	for id, l := range c.Lines {
		if l.Role == role && l.Level == level {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// parseUnitLine reads a unit node's role and level props. A node with neither
// has no line; one with only one of them, or level < 1, is an error.
func parseUnitLine(node *document.Node, filename string) (UnitLine, bool, error) {
	_, hasRole := node.Properties["role"]
	_, hasLevel := node.Properties["level"]
	if !hasRole && !hasLevel {
		return UnitLine{}, false, nil
	}
	perr := func(field, msg string) error {
		return &ParseError{File: filename, Node: "unit", Field: field, Message: msg}
	}
	role, err := getStringProp(node, "role")
	if err != nil || role == "" {
		return UnitLine{}, false, perr("role", "a role line needs a non-empty role")
	}
	level, err := getIntProp(node, "level")
	if err != nil || level < 1 {
		return UnitLine{}, false, perr("level", "a role line needs an integer level >= 1")
	}
	return UnitLine{Role: role, Level: level}, true, nil
}

// UnitWidth returns the unit's combat_width, or 0 if absent.
func UnitWidth(u entity.Unit) int {
	return u.Attributes["combat_width"].Base
}

// MissingHPAttribute returns "health" or "max_health" when a unit
// lacks it, else "". A unit without health never dies, so its side
// can never lose (spec L: a fight ends when one side has no living unit).
func MissingHPAttribute(u entity.Unit) string {
	for _, attr := range []string{"health", "max_health"} {
		if _, ok := u.Attributes[attr]; !ok {
			return attr
		}
	}
	return ""
}

func parseEncounter(node *document.Node, filename string) (EncounterTemplate, error) {
	perr := func(field, msg string) error {
		return &ParseError{File: filename, Node: "encounter", Field: field, Message: msg}
	}
	id, err := getStringProp(node, "id")
	if err != nil {
		return EncounterTemplate{}, perr("id", err.Error())
	}
	if _, has := node.Properties["tier"]; has {
		return EncounterTemplate{}, perr("tier", "tier is replaced by zone (spec H)")
	}
	zone := getOptStringProp(node, "zone", "")
	if zone == "" {
		return EncounterTemplate{}, perr("zone", "an encounter needs a zone")
	}
	enc := EncounterTemplate{
		ID:   id,
		Name: getOptStringProp(node, "name", id),
		Zone: zone,
		Boss: getOptBoolProp(node, "boss", false),
	}
	if findChild(node, "command") != nil {
		return EncounterTemplate{}, perr("command", "commanders are removed (spec L)")
	}
	for _, u := range findChildren(node, "unit") {
		tid, err := getStringProp(u, "template")
		if err != nil {
			return EncounterTemplate{}, perr("unit", err.Error())
		}
		enc.Units = append(enc.Units, tid)
	}
	return enc, nil
}

// ValidateContent checks cross-template references, board-width limits, that
// every unit template has exactly one die of exactly 6 faces, and the item
// templates (spec G). Call after all templates are loaded.
func ValidateContent(reg *Registry) error {
	var errs []string
	for _, enc := range sortedValues(reg.encounters) {
		if len(enc.Units) == 0 {
			errs = append(errs, fmt.Sprintf("encounter %q: no board units", enc.ID))
		}
		height := 0
		for _, tid := range enc.Units {
			u, ok := reg.GetUnit(tid)
			if !ok {
				errs = append(errs, fmt.Sprintf("encounter %q: unknown unit template %q", enc.ID, tid))
				continue
			}
			if attr := MissingHPAttribute(u); attr != "" {
				errs = append(errs, fmt.Sprintf("encounter %q: board unit %q has no %s", enc.ID, tid, attr))
			}
			height += UnitWidth(u)
		}
		if height > ColumnHeight {
			errs = append(errs, fmt.Sprintf("encounter %q: column height %d exceeds %d", enc.ID, height, ColumnHeight))
		}
	}
	errs = append(errs, validateRoute(reg)...)
	for _, u := range sortedValues(reg.units) {
		if !u.HasDie() {
			errs = append(errs, fmt.Sprintf("unit template %q: 0 dice, want 1", u.ID))
		} else if n := len(u.Die.Faces); n != 6 {
			errs = append(errs, fmt.Sprintf("unit template %q: die has %d faces, want 6", u.ID, n))
		}
		errs = append(errs, validateFaceKeywords(u)...)
	}
	for _, k := range entity.AllKeywords() {
		if t, ok := reg.keywords[k]; !ok || t.Name == "" || t.Text == "" {
			errs = append(errs, fmt.Sprintf("keyword %q: no text", k))
		}
	}
	errs = append(errs, validateLines(reg)...)
	errs = append(errs, validateItems(reg)...)
	if len(errs) > 0 {
		return fmt.Errorf("invalid content: %s", strings.Join(errs, "; "))
	}
	return nil
}

// validateFaceKeywords checks that each face keyword fits its face (oracle
// item 5) and that descend never follows cleave on a side. Faces count from 1.
func validateFaceKeywords(u entity.Unit) []string {
	var errs []string
	for i, f := range u.Die.Faces {
		for j, k := range f.Keywords {
			if !k.Fits(f.Type) {
				errs = append(errs, fmt.Sprintf("unit template %q: face %d: keyword %q does not fit a %s face", u.ID, i+1, k, f.Type))
			}
			if k == entity.KeywordDescend && slices.Contains(f.Keywords[:j], entity.KeywordCleave) {
				errs = append(errs, fmt.Sprintf("unit template %q: face %d: descend cannot be added to a side with cleave", u.ID, i+1))
			}
		}
	}
	return errs
}

// validateLines checks role lines: each is on a unit with HP, and each
// role has a template at every level from 1 to its highest.
func validateLines(reg *Registry) []string {
	var errs []string
	top := map[string]int{}
	has := map[UnitLine]bool{}
	for _, id := range slices.Sorted(maps.Keys(reg.lines)) {
		line := reg.lines[id]
		top[line.Role] = max(top[line.Role], line.Level)
		has[line] = true
		u, ok := reg.GetUnit(id)
		if !ok {
			errs = append(errs, fmt.Sprintf("unit template %q: role line without a unit", id))
			continue
		}
		if attr := MissingHPAttribute(u); attr != "" {
			errs = append(errs, fmt.Sprintf("unit template %q: role-line unit has no %s", id, attr))
		}
	}
	for _, role := range slices.Sorted(maps.Keys(top)) {
		for level := 1; level < top[role]; level++ {
			if !has[UnitLine{Role: role, Level: level}] {
				errs = append(errs, fmt.Sprintf("role %q: no level %d template", role, level))
			}
		}
	}
	return errs
}

// sortedValues returns map values ordered by key.
func sortedValues[V any](m map[string]V) []V {
	keys := slices.Sorted(maps.Keys(m))
	out := make([]V, 0, len(keys))
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out
}
