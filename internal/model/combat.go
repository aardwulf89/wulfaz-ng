package model

import "wulfaz/internal/entity"

type CombatPhase int

const (
	CombatSetup CombatPhase = iota
	CombatActive
	CombatResolved
)

type DicePhase int

const (
	DicePhaseNone          DicePhase = iota
	DicePhasePreview                 // All dice rolled, player sees AI targets as preview
	DicePhasePlayerCommand           // Player manipulates all player unit dice
	DicePhaseExecution               // Enemy attacks resolve per-unit via Task Pattern
	DicePhaseRoundEnd                // Shields expire, round cleanup
)

// DefaultRerollsPerRound is the number of rerolls the player gets per round.
const DefaultRerollsPerRound = 2

// Mana and spells (spec K, ported from the reference).
const (
	MaxStoredMana = 3       // the pool is cut to this when the player's turn ends
	SpellBurst    = "burst" // the one spell: shield a hero or damage an enemy
	BurstCost     = 2
	BurstValue    = 2
)

// MaxLogEntries bounds combat log size. Display shows last 20 lines.
const MaxLogEntries = 500

// FloatingText represents scrolling combat text above a unit.
// Color is stored as 0xRRGGBBAA to avoid image/color dependency.
type FloatingText struct {
	UnitID    string
	Text      string // "+5", "-3", etc.
	ColorRGBA uint32 // 0xRRGGBBAA format
	StartedAt int64  // Unix nanoseconds (from Msg, not time.Now)
	YOffset   int    // Stack position (0, 1, 2, max 3)
}

// LogLine is a combat log entry. ShowAt is the time (UnixNano) from which the
// UI shows it; 0 means immediately.
type LogLine struct {
	Text   string
	ShowAt int64
}

type CombatModel struct {
	// Existing fields
	PlayerUnits []entity.Unit
	EnemyUnits  []entity.Unit
	Phase       CombatPhase
	Log         []LogLine
	Victor      string // "player", "enemy", "draw", or ""

	// Dice phase fields
	Round               int                         // Current round number (1-indexed)
	DicePhase           DicePhase                   // Current dice phase
	RolledDice          map[string]entity.RolledDie // UnitID -> its one rolled die
	RerollsRemaining    int                         // Player's rerolls left this round
	SelectedUnitID      string                      // Unit whose die is selected (empty if none)
	SelectedSpell       string                      // Spell selected to cast ("" or SpellBurst); excludes SelectedUnitID
	Mana                int                         // Party mana pool (spec K); 0 at fight start
	ActivatedDice       map[string]bool             // UnitID -> whether die has been activated
	PlayerTargets       map[string]string           // SourceUnitID -> TargetUnitID (player's assignments)
	EnemyTargets        map[string]string           // SourceUnitID -> TargetUnitID (AI's assignments)
	EnemyDefenseTargets map[string]string           // SourceUnitID -> AllyTargetID (AI shield/heal assignments)

	// End turn confirmation state
	EndTurnConfirmPending bool // True while the end-turn prompt waits for an answer
	UsableDiceRemaining   int  // Cached count for display during confirmation

	// Visualization state (Wave 7)

	// Action presentation schedule (C1)
	Schedule      []ScheduledAction // Presented actions this round, slotted by PlayAt
	ScheduleTail  int64             // End() of the last scheduled action; 0 when idle
	NextActionSeq int               // Last assigned Seq; increases per fight, never restored by undo

	// Undo system
	InitialRerolls int // RerollsRemaining at phase entry (for display; undo lives on tea.Model)

	// SideLayers are each unit's fight-scoped side changes (growth, decay,
	// groooooowth, single use), keyed by unit id, in the order they were
	// added (spec Q, approach x). A new fight starts with none.
	SideLayers map[string][]SideLayer
	// Statuses are each unit's statuses, keyed by unit id (phase Q4). The
	// turn-scoped side changes derive from them on every read.
	Statuses map[string]UnitStatus

	// History is this turn's dice uses, in order (Ref §1.3): hero, monster
	// and cantrip uses, each use of a multi-use die. Only a new turn clears it.
	History []DieUse
	// Fled is the units that fled this fight, in order.
	Fled []FledUnit
}

// DieUse is one dice-use history entry: the side as it stood just before the
// use (oracle 2026-12-13, item 1).
type DieUse struct {
	UnitID       string
	Face         int
	Pips         int              // after Ref §4.1 steps 1-4, before target multipliers
	Keywords     []entity.Keyword // copies included
	TargetUnitID string           // the chosen target; "" for an untargeted side
}

// FledUnit is a unit that fled: its state when it fled and its index in its
// line then.
type FledUnit struct {
	Unit  entity.Unit
	Index int
	Hero  bool
}

// AllFaces is SideLayer.Face (and Event.Face) for a change to every face.
const AllFaces = -1

// SideLayer is one fight-scoped change to a unit's die: Delta pips on a
// non-blank face, or Blank turns the face blank. resolve.EffectiveFaces
// folds them over the rolled faces.
type SideLayer struct {
	Face  int // face index, or AllFaces
	Delta int
	Blank bool
}

// IsPlayerUnit returns true if unitID belongs to player side.
func (c CombatModel) IsPlayerUnit(unitID string) bool {
	for _, u := range c.PlayerUnits {
		if u.ID == unitID {
			return true
		}
	}
	return false
}

// IsEnemyUnit returns true if unitID belongs to enemy side.
func (c CombatModel) IsEnemyUnit(unitID string) bool {
	for _, u := range c.EnemyUnits {
		if u.ID == unitID {
			return true
		}
	}
	return false
}
