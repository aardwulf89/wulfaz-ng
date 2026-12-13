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

// FightOption is the expedition's next fight (specs H, N), drawn when its
// card appears, with its enemies already instantiated.
type FightOption struct {
	EncounterID string
	Name        string // the encounter's name
	ZoneName    string
	Fight       int  // 1-based position in the expedition
	Fights      int  // the zone's length; fight Fights is its boss
	Boss        bool // the zone's boss fight
	EnemyUnits  []entity.Unit
}

// CampaignStarted begins a campaign with loaded content and the starting
// roster, in the hub.
type CampaignStarted struct {
	Seed    int64 // the campaign's seed; every draw and roll derives from it
	Content template.Content
	Roster  []entity.Unit
	// SavePath is where the Runtime saves the Model after each action (spec
	// N, P3a); "" = never save
	SavePath string
}

func (CampaignStarted) msgKind() Kind { return KindSetup }

// RewardOptionsDrawn carries the options for one reward screen.
// An empty Options means nothing was eligible (the screen is skipped).
type RewardOptionsDrawn struct{ Options []RewardOption }

func (RewardOptionsDrawn) msgKind() Kind { return KindResult }

// NextFightDrawn carries the expedition's next fight for the fight card.
type NextFightDrawn struct{ Fight FightOption }

func (NextFightDrawn) msgKind() Kind { return KindResult }
