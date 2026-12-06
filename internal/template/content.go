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

// BoardWidth is the number of board spaces per side.
const BoardWidth = 10

// EncounterTemplate describes an enemy composition. Units are board units in
// board order; Command is the off-board command unit template.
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

// Content is a serializable snapshot of the templates the run needs.
type Content struct {
	Units      map[string]entity.Unit
	Encounters []EncounterTemplate // sorted by ID
	Events     []EventTemplate     // sorted by ID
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

// ValidateContent checks cross-template references and board-width limits.
// Call after all unit, encounter, and event templates are loaded.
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
		width := 0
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
			width += UnitWidth(u)
		}
		if width > BoardWidth {
			errs = append(errs, fmt.Sprintf("encounter %q: board width %d exceeds %d", enc.ID, width, BoardWidth))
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
	if len(errs) > 0 {
		return fmt.Errorf("invalid content: %s", strings.Join(errs, "; "))
	}
	return nil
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
