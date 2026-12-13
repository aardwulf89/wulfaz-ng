package model

// The event log (spec Q, D7): resolve.Resolve turns an Action into Events,
// and resolve.Apply folds them into the combat. Events are the record of
// what an action did; the presentation and the combat log read them.

import "wulfaz/internal/entity"

// EventKind is what an Event did to its target.
type EventKind int

const (
	// EventInvalid is the zero value: no event. Apply ignores it.
	EventInvalid EventKind = iota
	// EventDamaged: the target took Value damage, ShieldAbsorbed of it on
	// its shields.
	EventDamaged
	// EventShielded: the target gained Value shields.
	EventShielded
	// EventHealed: the target healed Value, up to its max_health.
	EventHealed
	// EventManaGained: the party gained Value mana (negative: lost).
	EventManaGained
	// EventPipsChanged: Face of the target's die changed by Value pips for
	// the rest of the fight.
	EventPipsChanged
	// EventSideBlanked: Face of the target's die became blank for the rest
	// of the fight.
	EventSideBlanked
	// EventDied: the target died; its health becomes at most 0.
	EventDied
	// EventDieReadied: the target's die can be used again this turn.
	EventDieReadied
	// EventDieUsed: the target used its die; Value is its pips at use, Face
	// its face index, Keywords its keywords and ChosenTargetID the chosen
	// target. It feeds the dice-use history and is never presented.
	EventDieUsed
	// EventFled: the target flees, leaving its line. A flee is not a kill.
	EventFled
)

// String returns the kind's word in the combat log: "damage", "shield",
// "heal", "mana", "pips", "blank", "death", "ready", "used", "fled", or "invalid" for
// EventInvalid and unknown kinds.
func (k EventKind) String() string {
	switch k {
	case EventDamaged:
		return "damage"
	case EventShielded:
		return "shield"
	case EventHealed:
		return "heal"
	case EventManaGained:
		return "mana"
	case EventPipsChanged:
		return "pips"
	case EventSideBlanked:
		return "blank"
	case EventDied:
		return "death"
	case EventDieReadied:
		return "ready"
	case EventDieUsed:
		return "used"
	case EventFled:
		return "fled"
	case EventInvalid:
		return "invalid"
	}
	return "invalid"
}

// Presented reports whether events of kind k are played and logged.
// EventDieUsed feeds the history only.
func (k EventKind) Presented() bool { return k != EventDieUsed }

// Event is one effect an action had on one unit.
type Event struct {
	Kind           EventKind
	TargetUnitID   string
	Value          int // pips the effect carried
	ShieldAbsorbed int // EventDamaged: the part of Value the target's shields took
	Face           int // EventPipsChanged, EventSideBlanked, EventDieUsed: face index or AllFaces
	// EventDieUsed: the side's keywords at use, copies included.
	Keywords []entity.Keyword
	// EventDieUsed: the chosen target; "" for an untargeted side.
	ChosenTargetID string
}

// Action is what resolves: a unit's rolled die on a target, or a spell
// cast on a target. Resolve reads the die's face from the combat.
type Action struct {
	SourceUnitID string // the die's owner; "" for a spell
	TargetUnitID string
	Spell        string // a spell id (SpellBurst); "" for a die
}
