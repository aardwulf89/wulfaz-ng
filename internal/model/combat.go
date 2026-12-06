package model

import "wulfaz/internal/entity"

type CombatPhase int

const (
	CombatSetup CombatPhase = iota
	CombatActive
	CombatPaused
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

// UndoSnapshot stores state at an undo point during DicePhasePlayerCommand.
type UndoSnapshot struct {
	RolledDice       map[string][]entity.RolledDie
	RerollsRemaining int
	ActivatedDice    map[string]bool
	PlayerTargets    map[string]string
	SelectedUnitID   string
	PlayerUnits      []entity.Unit
	Log              []LogLine
	FloatingTexts    []FloatingText
	ActiveArrows     []TargetingArrow

	EnemyUnits          []entity.Unit
	EnemyTargets        map[string]string
	EnemyDefenseTargets map[string]string

	Schedule     []ScheduledAction
	ScheduleTail int64
}

type CombatModel struct {
	// Existing fields
	PlayerUnits []entity.Unit
	EnemyUnits  []entity.Unit
	Phase       CombatPhase
	Log         []LogLine
	Victor      string // "player", "enemy", "draw", or ""

	// Dice phase fields
	Round               int                           // Current round number (1-indexed)
	DicePhase           DicePhase                     // Current dice phase
	RolledDice          map[string][]entity.RolledDie // UnitID -> rolled dice slice
	RerollsRemaining    int                           // Player's rerolls left this round
	SelectedUnitID      string                        // Unit whose die is selected (empty if none)
	ActivatedDice       map[string]bool               // UnitID -> whether die has been activated
	PlayerTargets       map[string]string             // SourceUnitID -> TargetUnitID (player's assignments)
	EnemyTargets        map[string]string             // SourceUnitID -> TargetUnitID (AI's assignments)
	EnemyDefenseTargets map[string]string             // SourceUnitID -> AllyTargetID (AI shield/heal assignments)

	// End turn confirmation state
	EndTurnConfirmPending bool // True when waiting for y/n response
	UsableDiceRemaining   int  // Cached count for display during confirmation

	// Visualization state (Wave 7)
	ActiveArrows  []TargetingArrow // Arrows to render
	FloatingTexts []FloatingText   // Combat text to render

	// Action presentation schedule (C1)
	Schedule      []ScheduledAction // Presented actions this round, slotted by PlayAt
	ScheduleTail  int64             // End() of the last scheduled action; 0 when idle
	NextActionSeq int               // Last assigned Seq; increases per fight, never restored by undo

	// CombatEndPending is set when a victor is decided while the schedule is
	// still playing. Game input is frozen until PresentationFinished ends combat.
	CombatEndPending bool

	// Undo system
	UndoStack      []UndoSnapshot // Snapshots for undo, cleared on phase exit
	InitialRerolls int            // RerollsRemaining at phase entry (for display)

	// Settings menu cursor (0=Resolution, 1=Fullscreen, 2=VSync, 3=Quit)
	PauseMenuCursor int
}

// TargetingArrow represents a line from attacker to target
type TargetingArrow struct {
	SourceUnitID string
	TargetUnitID string
	EffectType   entity.DieType // damage/shield/heal for coloring
	IsDashed     bool           // true for enemy preview arrows
}

// CopyArrows copies a slice of TargetingArrow (all value fields, shallow copy sufficient).
func CopyArrows(arrows []TargetingArrow) []TargetingArrow {
	if arrows == nil {
		return nil
	}
	out := make([]TargetingArrow, len(arrows))
	copy(out, arrows)
	return out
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
