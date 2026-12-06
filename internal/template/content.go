package template

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/sblinch/kdl-go/document"

	"wulfaz/internal/entity"
)

// Encounter tiers.
const (
	TierEasy   = "easy"
	TierMedium = "medium"
	TierHard   = "hard"
)

// Event effect kinds (closed set). Repair and recruit were removed in spec E (Q6).
const (
	EffectUpgradeDie = "upgrade_die"
)

// ColumnHeight is the enemy column's height budget: the sum of the
// encounter's combat_width values (spec E Q4).
const ColumnHeight = 10

// EncounterTemplate describes an enemy composition. Units are the regular
// units in column order, top to bottom; Command is the command unit template,
// drawn beside the column.
type EncounterTemplate struct {
	ID      string
	Name    string
	Tier    string
	Command string
	Units   []string
}

// EventEffect is the single effect an event option applies.
type EventEffect struct {
	Kind   string
	Amount int
}

// EventTemplate is one between-fight option.
type EventTemplate struct {
	ID          string
	Name        string
	Description string
	Effect      EventEffect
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
	Events     []EventTemplate         // sorted by ID
	Lines      map[string]UnitLine     // template ID → role line; role templates only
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

// MissingHPAttribute returns "health" or "max_health" when a regular (board)
// unit lacks it, else "". A regular without health never dies, so its side
// can never lose (spec E: a fight ends when one side's regulars are dead).
func MissingHPAttribute(u entity.Unit) string {
	for _, attr := range []string{"health", "max_health"} {
		if _, ok := u.Attributes[attr]; !ok {
			return attr
		}
	}
	return ""
}

func validTier(s string) bool {
	return s == TierEasy || s == TierMedium || s == TierHard
}

func validEffectKind(s string) bool {
	return s == EffectUpgradeDie
}

func parseEncounter(node *document.Node, filename string) (EncounterTemplate, error) {
	perr := func(field, msg string) error {
		return &ParseError{File: filename, Node: "encounter", Field: field, Message: msg}
	}
	id, err := getStringProp(node, "id")
	if err != nil {
		return EncounterTemplate{}, perr("id", err.Error())
	}
	enc := EncounterTemplate{
		ID:   id,
		Name: getOptStringProp(node, "name", id),
		Tier: getOptStringProp(node, "tier", ""),
	}
	if !validTier(enc.Tier) {
		return EncounterTemplate{}, perr("tier", fmt.Sprintf("unknown tier %q", enc.Tier))
	}
	cmdNode := findChild(node, "command")
	if cmdNode == nil {
		return EncounterTemplate{}, perr("command", "missing command node")
	}
	if enc.Command, err = getStringProp(cmdNode, "template"); err != nil {
		return EncounterTemplate{}, perr("command", err.Error())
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

func parseEvent(node *document.Node, filename string) (EventTemplate, error) {
	perr := func(field, msg string) error {
		return &ParseError{File: filename, Node: "event", Field: field, Message: msg}
	}
	id, err := getStringProp(node, "id")
	if err != nil {
		return EventTemplate{}, perr("id", err.Error())
	}
	ev := EventTemplate{ID: id, Name: getOptStringProp(node, "name", id)}
	if d := findChild(node, "description"); d != nil {
		if args := getStringArgs(d); len(args) > 0 {
			ev.Description = args[0]
		}
	}
	eff := findChild(node, "effect")
	if eff == nil {
		return EventTemplate{}, perr("effect", "missing effect node")
	}
	ev.Effect = EventEffect{
		Kind:   getOptStringProp(eff, "kind", ""),
		Amount: getOptIntProp(eff, "amount", 0),
	}
	if !validEffectKind(ev.Effect.Kind) {
		return EventTemplate{}, perr("effect", fmt.Sprintf("unknown effect kind %q", ev.Effect.Kind))
	}
	return ev, nil
}

// ValidateContent checks cross-template references, board-width limits, that
// every unit template has exactly one die of exactly 6 faces, and the item
// templates (spec G). Call after all templates are loaded.
func ValidateContent(reg *Registry) error {
	var errs []string
	tiers := map[string]int{}
	for _, enc := range sortedValues(reg.encounters) {
		tiers[enc.Tier]++
		if cmd, ok := reg.GetUnit(enc.Command); !ok {
			errs = append(errs, fmt.Sprintf("encounter %q: unknown command template %q", enc.ID, enc.Command))
		} else if !cmd.IsCommand() {
			errs = append(errs, fmt.Sprintf("encounter %q: command template %q lacks the command tag", enc.ID, enc.Command))
		}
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
			if u.IsCommand() {
				errs = append(errs, fmt.Sprintf("encounter %q: board unit %q is a command unit", enc.ID, tid))
			} else if attr := MissingHPAttribute(u); attr != "" {
				errs = append(errs, fmt.Sprintf("encounter %q: board unit %q has no %s", enc.ID, tid, attr))
			}
			height += UnitWidth(u)
		}
		if height > ColumnHeight {
			errs = append(errs, fmt.Sprintf("encounter %q: column height %d exceeds %d", enc.ID, height, ColumnHeight))
		}
	}
	for _, tier := range []string{TierEasy, TierMedium, TierHard} {
		if tiers[tier] == 0 {
			errs = append(errs, fmt.Sprintf("no %s encounter (each tier needs at least one)", tier))
		}
	}
	for _, ev := range sortedValues(reg.events) {
		if ev.Effect.Kind == EffectUpgradeDie && ev.Effect.Amount <= 0 {
			errs = append(errs, fmt.Sprintf("event %q: %s amount must be > 0", ev.ID, ev.Effect.Kind))
		}
	}
	for _, u := range sortedValues(reg.units) {
		if len(u.Dice) != 1 {
			errs = append(errs, fmt.Sprintf("unit template %q: %d dice, want 1", u.ID, len(u.Dice)))
		} else if n := len(u.Dice[0].Faces); n != 6 {
			errs = append(errs, fmt.Sprintf("unit template %q: die has %d faces, want 6", u.ID, n))
		}
	}
	errs = append(errs, validateLines(reg)...)
	errs = append(errs, validateItems(reg)...)
	if len(errs) > 0 {
		return fmt.Errorf("invalid content: %s", strings.Join(errs, "; "))
	}
	return nil
}

// validateLines checks role lines: each is on a regular unit with HP, and each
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
		if u.IsCommand() {
			errs = append(errs, fmt.Sprintf("unit template %q: role line on a command unit", id))
		} else if attr := MissingHPAttribute(u); attr != "" {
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
