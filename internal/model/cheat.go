package model

// Cheats (spec J): debug-only Msgs, never in tea.Actions. Each only reaches
// a state normal play can reach.

// FightWon wins the current fight as if its last enemy fell: the same
// CombatEnded path, with rewards drawn as usual.
type FightWon struct{}

func (FightWon) msgKind() Kind { return KindCheat }

// HealthSet sets a unit's health in a live fight: any living unit with
// health, clamped to [0, max]; a unit set to 0 dies as if struck. Between
// fights it is refused: every fight starts its units at full health.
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
