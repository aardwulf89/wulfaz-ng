package model

import (
	"wulfaz/internal/entity"
	"wulfaz/internal/template"
)

// EventOption is a fully resolved between-fight option. Random targets are
// decided when the option is drawn, so applying it is pure.
type EventOption struct {
	EventID      string
	Label        string
	Kind         string // template.Effect* kind
	Amount       int
	TargetUnitID string // upgrade_die
	DieIndex     int    // upgrade_die
	FaceIndex    int    // upgrade_die
}

// FaceUpgrade is one face upgrade a unit received (spec E Q9): the die and
// face it raised and by how much. Re-applied to the new template after a level-up.
type FaceUpgrade struct {
	Die    int
	Face   int
	Amount int
}

// FightOption is one offered encounter with its enemies already instantiated.
type FightOption struct {
	EncounterID string
	Label       string
	Tier        string
	Picks       int
	EnemyUnits  []entity.Unit
}

// RunStarted begins a run with loaded content and the starting roster.
type RunStarted struct {
	Content template.Content
	Roster  []entity.Unit
}

func (RunStarted) isMsg() {}

// EventOptionsDrawn carries the options for one event pick screen.
// An empty Options means no event was eligible (the screen is skipped).
type EventOptionsDrawn struct{ Options []EventOption }

func (EventOptionsDrawn) isMsg() {}

// FightOptionsDrawn carries one encounter per tier for the fight choice.
type FightOptionsDrawn struct{ Options []FightOption }

func (FightOptionsDrawn) isMsg() {}
