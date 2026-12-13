package model

// The event log (spec Q, D7): resolve.Resolve turns an Action into Events,
// and resolve.Apply folds them into the combat. Events are the record of
// what an action did; the presentation and the combat log read them.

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
)

// String returns the kind's word in the combat log: "damage", "shield",
// "heal", or "invalid" for EventInvalid and unknown kinds.
func (k EventKind) String() string {
	switch k {
	case EventDamaged:
		return "damage"
	case EventShielded:
		return "shield"
	case EventHealed:
		return "heal"
	case EventInvalid:
		return "invalid"
	}
	return "invalid"
}

// Event is one effect an action had on one unit.
type Event struct {
	Kind           EventKind
	TargetUnitID   string
	Value          int // pips the effect carried
	ShieldAbsorbed int // EventDamaged: the part of Value the target's shields took
}

// Action is what resolves: a unit's rolled die on a target, or a spell
// cast on a target. Resolve reads the die's face from the combat.
type Action struct {
	SourceUnitID string // the die's owner; "" for a spell
	TargetUnitID string
	Spell        string // a spell id (SpellBurst); "" for a die
}
