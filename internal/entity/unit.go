package entity

import (
	"wulfaz/internal/core"
)

type Unit struct {
	ID         string
	TemplateID string
	Tags       []core.Tag
	Attributes map[string]core.Attribute
	Parts      map[string]Part // VALUE type
	Triggers   []core.Trigger
	Abilities  []core.Ability
	Die        Die // the unit's one die; no faces means no die
	Pilot      Pilot
	HasPilot   bool
	Position   int // Board position (0-9)
}

// HasDie reports whether the unit has a die: a die with at least one face.
func (u Unit) HasDie() bool {
	return len(u.Die.Faces) > 0
}

// IsAlive returns true if unit has health > 0, or has no health attribute.
// Units without health (e.g., terrain, decorations) are considered alive
// for dispatch purposes.
func (u Unit) IsAlive() bool {
	health, ok := u.Attributes["health"]
	return !ok || health.Base > 0
}
