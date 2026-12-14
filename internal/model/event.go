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
	// EventStatusGained: the target gains Status worth Value (nothing for
	// exert, duplicate and the inflicts), with SkipTick; a duplicate
	// carries its side in CopyFace. A debuff first spends the target's
	// cleanse budget.
	EventStatusGained
	// EventCleansed: the target gains Value of cleanse budget, which removes
	// poison, weaken, petrify and inflicts at once and blocks new ones.
	EventCleansed
	// EventMaxHealthGained: the target's max_health rises by Value; its
	// health doesn't change.
	EventMaxHealthGained
	// EventUpkeepTicked: the target's timed statuses tick and its cleanse
	// budget clears. It is never presented.
	EventUpkeepTicked
)

// String returns the kind's word in the combat log: "damage", "shield",
// "heal", "mana", "pips", "blank", "death", "ready", "used", "fled", "status",
// "cleanse", "max hp", "tick", or "invalid" for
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
	case EventStatusGained:
		return "status"
	case EventCleansed:
		return "cleanse"
	case EventMaxHealthGained:
		return "max hp"
	case EventUpkeepTicked:
		return "tick"
	case EventInvalid:
		return "invalid"
	}
	return "invalid"
}

// Presented reports whether events of kind k are played and logged.
// EventDieUsed feeds the history only, and EventUpkeepTicked the timers.
func (k EventKind) Presented() bool { return k != EventDieUsed && k != EventUpkeepTicked }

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
	// EventStatusGained: the status, whether its first tick is skipped,
	// and a duplicate's side.
	Status   StatusKind
	SkipTick bool
	CopyFace entity.DieFace
	// EventStatusGained, for presentation only (the fold re-derives it):
	// how much of Value the target's cleanse budget withholds, or, for a
	// status with no value, 1 when the event changes nothing (blocked,
	// or already held). Q4 final review 1.
	Blocked int
}

// Action is what resolves: a unit's rolled die on a target, or a spell
// cast on a target. Resolve reads the die's face from the combat.
type Action struct {
	SourceUnitID string // the die's owner; "" for a spell
	TargetUnitID string
	Spell        string // a spell id (SpellBurst); "" for a die
}
