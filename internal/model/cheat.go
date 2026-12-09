package model

// Cheats (spec J): debug-only Msgs, never in tea.Actions. Each only reaches
// a state normal play can reach.

// FightWon wins the current fight as if its last enemy fell: the same
// CombatEnded path, with rewards drawn as usual.
type FightWon struct{}

func (FightWon) msgKind() Kind { return KindCheat }
