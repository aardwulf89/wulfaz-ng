package model

import (
	"wulfaz/internal/core"
	"wulfaz/internal/entity"
)

type Cmd func() Msg

func None() Cmd { return nil }

func Batch(cmds ...Cmd) Cmd {
	if len(cmds) == 0 {
		return nil
	}
	return func() Msg {
		var msgs []Msg
		for _, cmd := range cmds {
			if cmd != nil {
				if msg := cmd(); msg != nil {
					msgs = append(msgs, msg)
				}
			}
		}
		switch len(msgs) {
		case 0:
			return nil
		case 1:
			return msgs[0]
		default:
			return BatchedMsgs{Msgs: msgs}
		}
	}
}

// Constants for floating text
const (
	CombatTextDuration = 1500000000 // 1.5 seconds in nanoseconds
	MaxTextStack       = 3          // Cap stacking to prevent overflow
)

// Color constants as uint32 (0xRRGGBBAA)
const (
	ColorTextDamage = 0xFF5050FF // Red
	ColorTextHeal   = 0x50FF50FF // Green
	ColorTextShield = 0xAAAAAAFF // Grey
)

type GamePhase int

const (
	PhaseMenu GamePhase = iota
	PhaseCombat
	PhaseInterCombat     // Board visible, rewards/fight as overlays, repositioning enabled
	PhaseCampaignWon     // the final zone's boss is beaten (spec N)
	PhaseHub             // between expeditions: pick a zone, arrange items
	PhaseExpeditionEnded // the results screen after an expedition
)

type ChoiceType int

const (
	ChoiceReward ChoiceType = iota
	ChoiceFight
)

type Victor int

const (
	VictorNone Victor = iota
	VictorPlayer
	VictorEnemy
)

func (v Victor) String() string {
	switch v {
	case VictorNone:
		return ""
	case VictorPlayer:
		return "player"
	case VictorEnemy:
		return "enemy"
	}
	return ""
}

// Combat messages

// CombatEnded signals combat has concluded with a victor
type CombatEnded struct{ Victor Victor }

func (CombatEnded) msgKind() Kind { return KindResult }

// CombatStarted signals a new combat should begin (carries the combat state)
type CombatStarted struct {
	Combat      CombatModel
	EncounterID string // the encounter being fought (spec H: avoids an immediate repeat)
}

func (CombatStarted) msgKind() Kind { return KindResult }

// ChoiceSelected signals the player selected a choice option
type ChoiceSelected struct{ Index int }

func (ChoiceSelected) msgKind() Kind { return KindInput }

// Player control messages
type PlayerPaused struct{}

func (PlayerPaused) msgKind() Kind { return KindInput }

type PlayerResumed struct{}

func (PlayerResumed) msgKind() Kind { return KindInput }

// ExpeditionAbandoned signals the player gave up the expedition: its
// party is restored and the results screen follows.
type ExpeditionAbandoned struct{}

func (ExpeditionAbandoned) msgKind() Kind { return KindInput }

// TitleReturned signals the player left the end screen for the title screen.
type TitleReturned struct{}

func (TitleReturned) msgKind() Kind { return KindInput }

// BatchedMsgs wraps multiple messages for batch command execution
type BatchedMsgs struct{ Msgs []Msg }

func (BatchedMsgs) msgKind() Kind { return KindResult }

// TriggersCollected is sent after dispatching an event and collecting matching triggers
type TriggersCollected struct {
	Event    string             // event type as string for serialization
	Triggers []CollectedTrigger // collected triggers with owner info
	Rolls    []int              // available rolls for effects
	Depth    int                // cascade depth for loop prevention
}

func (TriggersCollected) msgKind() Kind { return KindResult }

// CollectedTrigger pairs a trigger with its owner (mirrors event.CollectedTrigger for serialization)
type CollectedTrigger struct {
	EffectName       string
	Params           map[string]any
	Priority         int
	Owner            TriggerOwner
	Conditions       []core.Condition // source conditions, re-evaluated at execution time
	TargetConditions []core.Condition
}

// TriggerOwner identifies which entity owns a trigger (mirrors event.TriggerOwner)
type TriggerOwner struct {
	UnitID  string
	PartID  string
	MountID string
}

// EffectsResolved is sent after executing all effects from collected triggers
type EffectsResolved struct {
	ModifiedUnits  ModifiedUnitsMap // serializable unit modifications
	FollowUpEvents []FollowUpEvent  // cascading events
	LogEntries     []string         // combat log entries
	Depth          int              // cascade depth
}

// ModifiedUnitsMap holds unit modifications in a serializable format
// Key is unit ID, value contains the modified unit data
type ModifiedUnitsMap map[string]ModifiedUnit

// ModifiedUnit holds modified unit data in serializable format
type ModifiedUnit struct {
	Attributes map[string]AttributeValue
}

// AttributeValue is a serializable attribute value
type AttributeValue struct {
	Base int
	Min  int
	Max  int
}

func (EffectsResolved) msgKind() Kind { return KindResult }

// FollowUpEvent represents a cascading event (mirrors effect.FollowUpEvent)
type FollowUpEvent struct {
	Event    string
	SourceID string
	TargetID string
}

// ===== Dice Phase Messages (Wave 2) =====

// RoundStarted signals a new round began with pre-rolled dice.
// UnitRolls maps UnitID -> face indices (one per die on the unit).
type RoundStarted struct {
	Round     int
	UnitRolls map[string][]int // UnitID -> []faceIndex
}

func (RoundStarted) msgKind() Kind { return KindResult }

// PreviewDone signals player acknowledged preview, ready for command phase.
type PreviewDone struct{}

func (PreviewDone) msgKind() Kind { return KindInput }

// DieLockToggled signals the unit's die lock state was toggled.
type DieLockToggled struct {
	UnitID string
}

func (DieLockToggled) msgKind() Kind { return KindInput }

// RerollClicked: the player asked to reroll every unlocked die. Update
// answers with the reroll Cmd (spec J).
type RerollClicked struct{}

func (RerollClicked) msgKind() Kind { return KindInput }

// RerollRequested carries the reroll results for all unlocked player dice.
// Carries pre-rolled results (RNG in Cmd, not Update).
type RerollRequested struct {
	Results map[string][]int // UnitID -> new face indices (one per die, only unlocked units)
}

func (RerollRequested) msgKind() Kind { return KindResult }

// DieSelected signals player selected a unit's die for activation.
type DieSelected struct {
	UnitID string
}

func (DieSelected) msgKind() Kind { return KindInput }

// DieDeselected signals player deselected the current die.
type DieDeselected struct{}

func (DieDeselected) msgKind() Kind { return KindInput }

// ManaDieUsed signals the player used a unit's mana face: its unfired mana
// dice add their values to the party pool (spec K).
type ManaDieUsed struct {
	UnitID    string
	Timestamp int64 // Unix nanoseconds from App layer
}

func (ManaDieUsed) msgKind() Kind { return KindInput }

// SpellSelected signals the player picked a spell to cast (spec K).
type SpellSelected struct{ Spell string }

func (SpellSelected) msgKind() Kind { return KindInput }

// SpellDeselected signals the player dropped the selected spell.
type SpellDeselected struct{}

func (SpellDeselected) msgKind() Kind { return KindInput }

// SpellCast signals the player cast the selected spell on a target: the cost
// is paid, then the effect resolves (spec K).
type SpellCast struct {
	Spell        string
	TargetUnitID string
	Timestamp    int64 // Unix nanoseconds from App layer
}

func (SpellCast) msgKind() Kind { return KindInput }

// DiceActivated signals a die activation on a target (split-activation: compatible dice fire).
type DiceActivated struct {
	SourceUnitID string
	TargetUnitID string
	Timestamp    int64 // Unix nanoseconds from App layer
}

func (DiceActivated) msgKind() Kind { return KindInput }

// DiceEffectResult records one die's effect resolution.
type DiceEffectResult struct {
	TargetUnitID   string
	Effect         entity.DieType
	Value          int
	NewHealth      int
	NewShields     int
	ShieldAbsorbed int // How much damage was absorbed by shields
}

// UnitDiceEffectsApplied signals all compatible dice effects resolved for a unit activation.
type UnitDiceEffectsApplied struct {
	SourceUnitID string
	Results      []DiceEffectResult
	Timestamp    int64 // Unix nanoseconds for floating text
}

func (UnitDiceEffectsApplied) msgKind() Kind { return KindResult }

// PlayerCommandDone signals player finished their command phase.
type PlayerCommandDone struct{}

func (PlayerCommandDone) msgKind() Kind { return KindResult }

// DicePhaseAdvanced signals transition to next dice phase.
type DicePhaseAdvanced struct {
	NewPhase DicePhase
}

func (DicePhaseAdvanced) msgKind() Kind { return KindResult }

// ===== AI Targeting Messages =====

// AITargetsComputed signals AI has computed targets for all enemy units.
type AITargetsComputed struct {
	Targets        map[string]string // EnemyUnitID -> PlayerTargetID (damage)
	DefenseTargets map[string]string // EnemyUnitID -> AllyTargetID (shield/heal)
}

func (AITargetsComputed) msgKind() Kind { return KindResult }

// ExecutionComplete signals all positions resolved.
type ExecutionComplete struct{}

func (ExecutionComplete) msgKind() Kind { return KindResult }

// RoundEnded signals round cleanup complete.
type RoundEnded struct{}

func (RoundEnded) msgKind() Kind { return KindResult }

// UndoRequested signals player wants to undo the last action.
type UndoRequested struct{}

func (UndoRequested) msgKind() Kind { return KindInput }

// DieUnlocked signals a specific die was unlocked via right-click.
type DieUnlocked struct {
	UnitID string
}

func (DieUnlocked) msgKind() Kind { return KindInput }

// UnlockAllDiceRequested signals player wants to unlock all dice to return to lock phase.
type UnlockAllDiceRequested struct{}

func (UnlockAllDiceRequested) msgKind() Kind { return KindInput }

// AllDiceLocked signals player pressed ENTER to lock all remaining dice.
type AllDiceLocked struct{}

func (AllDiceLocked) msgKind() Kind { return KindInput }

// EndTurnRequested signals player pressed ENTER to request ending their turn.
type EndTurnRequested struct {
	UsableDiceCount int // Pre-computed count of usable dice remaining
}

func (EndTurnRequested) msgKind() Kind { return KindInput }

// EndTurnConfirmed signals player confirmed ending turn (pressed 'y').
type EndTurnConfirmed struct{}

func (EndTurnConfirmed) msgKind() Kind { return KindInput }

// EndTurnCanceled signals player canceled ending turn (pressed 'n').
type EndTurnCanceled struct{}

func (EndTurnCanceled) msgKind() Kind { return KindInput }

// ===== Wave 7: Click-through Messages =====

// ExecutionAdvanceClicked signals player clicked to advance execution.
// Timestamp is set by runtime (App layer) to maintain Update purity.
type ExecutionAdvanceClicked struct {
	Timestamp int64 // Unix nanoseconds
}

func (ExecutionAdvanceClicked) msgKind() Kind { return KindInput }

// RoundEndClicked signals player clicked to advance past round end.
type RoundEndClicked struct{}

func (RoundEndClicked) msgKind() Kind { return KindInput }

// ===== Settings Menu Messages =====

// PauseMenuNavigated signals cursor moved in pause settings menu.
type PauseMenuNavigated struct{ Delta int } // -1=up, +1=down

func (PauseMenuNavigated) msgKind() Kind { return KindInput }

// SettingValueCycled signals a setting value was cycled.
type SettingValueCycled struct{ Delta int } // -1=left, +1=right

func (SettingValueCycled) msgKind() Kind { return KindInput }
