package model

import (
	"wulfaz/internal/entity"
	"wulfaz/internal/template"
)

// RewardOption is one card of a reward screen, fully resolved when drawn so
// applying it is pure (spec G Q4).
type RewardOption struct {
	Kind            string      // KindItem or KindLevelUp
	Label           string      // the sidebar text
	ItemID          string      // item: the item template ID
	TargetUnitID    string      // level_up: the unit to replace
	LevelUpTemplate entity.Unit // level_up: the candidate template (TemplateID set)
}

// Reward option kinds.
const (
	// KindItem adds an item template to the bag (spec G Q4).
	KindItem = "item"
	// KindLevelUp replaces a unit with a template from its role's next-level
	// pool (spec E Q7).
	KindLevelUp = "level_up"
)

// RunResult is how a run ended (spec H): won the route's last fight, or
// lost fight Fight in zone ZoneName to the encounter named LostTo.
type RunResult struct {
	Victory  bool
	Fight    int
	ZoneName string
	LostTo   string
}

// FightOption is the next fight of the route (spec H), drawn when its card
// appears, with its enemies already instantiated.
type FightOption struct {
	EncounterID string
	Name        string // the encounter's name
	ZoneName    string
	Fight       int  // 1-based position in the route
	Boss        bool // the zone's boss fight
	EnemyUnits  []entity.Unit
}

// CampaignStarted begins a run with loaded content and the starting roster.
type CampaignStarted struct {
	Seed    int64 // the run's seed; every draw and roll derives from it
	Content template.Content
	Roster  []entity.Unit
}

func (CampaignStarted) msgKind() Kind { return KindSetup }

// RewardOptionsDrawn carries the options for one reward screen.
// An empty Options means nothing was eligible (the screen is skipped).
type RewardOptionsDrawn struct{ Options []RewardOption }

func (RewardOptionsDrawn) msgKind() Kind { return KindResult }

// NextFightDrawn carries the route's next fight for the fight card (spec H).
type NextFightDrawn struct{ Fight FightOption }

func (NextFightDrawn) msgKind() Kind { return KindResult }
