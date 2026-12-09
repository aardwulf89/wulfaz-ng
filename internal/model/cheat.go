package model

// Cheats (spec J): debug-only Msgs, never in tea.Actions. Each only reaches
// a state normal play can reach.

// FightWon wins the current fight as if its last enemy fell: the same
// CombatEnded path, with rewards drawn as usual.
type FightWon struct{}

func (FightWon) msgKind() Kind { return KindCheat }

// HealthSet sets a unit's health. In a live fight it takes any unit with
// health that is alive, clamped to [0, max], and a unit set to 0 dies as if
// struck. Between fights it takes a roster unit, clamped to [1, max]: a unit
// only dies in a fight.
type HealthSet struct {
	UnitID string
	HP     int
}

func (HealthSet) msgKind() Kind { return KindCheat }

// ItemGranted puts an item from the reward pool in the bag, as picking it as
// a reward would.
type ItemGranted struct {
	ItemID string
}

func (ItemGranted) msgKind() Kind { return KindCheat }
