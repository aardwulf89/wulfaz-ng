package model

import "wulfaz/internal/entity"

// Campaign is the campaign's progress (spec N): the zones cleared, the
// expeditions taken, and the party the current expedition started with.
type Campaign struct {
	Cleared     map[string]bool // zone ID → its boss beaten at least once
	Expeditions int             // expeditions started; seeds the current one
	ZoneID      string          // the current or last expedition's zone; "" before the first
	Replay      bool            // ZoneID was already cleared when its expedition started
	HasSnapshot bool            // an expedition is under way; Snapshot is the party it started with
	Snapshot    PartySnapshot
}

// PartySnapshot is the party as it left the hub: a defeat or an abandon
// restores it.
type PartySnapshot struct {
	Roster   []entity.Unit
	Bag      []string
	Equipped map[string][2]string
}

// ExpeditionOutcome is how an expedition ended.
type ExpeditionOutcome int

// Expedition outcomes. OutcomeUnknown is the zero value: no result yet.
const (
	OutcomeUnknown ExpeditionOutcome = iota
	OutcomeCleared
	OutcomeDefeated
	OutcomeAbandoned
)

// ExpeditionResult is what the results screen shows after an expedition.
type ExpeditionResult struct {
	Outcome  ExpeditionOutcome
	ZoneID   string
	Fight    int             // the expedition's FightNumber when it ended
	LostTo   string          // OutcomeDefeated: the encounter's name
	Unlocked []string        // OutcomeCleared: zone IDs newly open, in hub order
	LevelUps []LevelUpChange // gained on a clear, undone otherwise; roster order
	Items    []string        // item template IDs found on a clear, lost otherwise; sorted
}

// LevelUpChange is one unit's template change over an expedition.
type LevelUpChange struct {
	UnitID, From, To string // From and To are template IDs
}

// ZoneSelected signals the player chose a zone in the hub: an expedition
// into it starts.
type ZoneSelected struct{ ZoneID string }

func (ZoneSelected) msgKind() Kind { return KindInput }

// ResultsClosed signals the player left the results screen for the hub.
type ResultsClosed struct{}

func (ResultsClosed) msgKind() Kind { return KindInput }

// CampaignLeft signals the player left the hub for the title screen.
type CampaignLeft struct{}

func (CampaignLeft) msgKind() Kind { return KindInput }
