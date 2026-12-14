package tea

import (
	"fmt"
	"maps"
	"slices"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
	"wulfaz/internal/template"
)

type Model struct {
	Version int
	Phase   model.GamePhase
	Combat  model.CombatModel
	Seed    int64
	// Campaign content (templates snapshot; set by CampaignStarted)
	Content template.Content
	// Choice phase state
	ChoiceType    model.ChoiceType
	RewardOptions []model.RewardOption // active reward screen (ChoiceReward)
	NextFight     model.FightOption    // the fight card (ChoiceFight), if HasNextFight
	HasNextFight  bool
	// Expedition progression
	FightNumber        int    // the current/last fight's place in the expedition (1-based)
	CurrentEncounterID string // the current/last fight's encounter
	DrawCounter        int    // increments per draw Cmd (seeds draws deterministically)
	// F-155/F-156: Persistent player roster (survives between fights)
	PlayerRoster []entity.Unit
	// E: unit ID → died in the last won fight (sets next-fight HP; read by E2 level-ups)
	DiedLastFight map[string]bool
	// G: the party's item bag (template IDs, display order; new items at the end)
	Bag []string
	// G: unit ID → its 2 item slots (template IDs, "" = empty); every roster unit
	Equipped map[string][2]string
	// G: the item drag in progress, if Active (Q12)
	ItemDrag model.ItemDragState
	// Menu is the pause menu on every screen and its confirms (spec P, P3b)
	Menu model.Menu
	// Settings (resolution, fullscreen, vsync)
	Settings model.Settings
	// Campaign is the campaign's progress and the expedition's snapshot (spec N)
	Campaign model.Campaign
	// Expedition is the results screen's data (PhaseExpeditionEnded)
	Expedition model.ExpeditionResult
	// SavePath is where the Runtime saves the Model after each action (spec
	// N, P3a); "" = never save (the sim, tests)
	SavePath string
	// SaveNotice is one line for the screen: the last save or delete failed
	SaveNotice string
	// Undo (J1.13b, undo.go): the command phase's floor and the Msgs since, if HasUndo
	UndoBase model.CombatModel
	UndoLog  []UndoEntry
	HasUndo  bool
}

// fresh is the title-screen model: everything but the version and the
// settings is reset, so nothing from one campaign reaches the next.
func (m Model) fresh() Model {
	return Model{Version: m.Version, Settings: m.Settings}
}

func (m Model) Update(msg model.Msg) (Model, model.Cmd) {
	if m.Phase == model.PhaseCombat && m.Combat.EndTurnConfirmPending && blockedByEndTurnPrompt(msg) {
		return m, nil
	}
	if blockedByMenu(m, msg) {
		return m, nil
	}
	switch msg := msg.(type) {
	case model.ExpeditionAbandoned:
		return m.handleExpeditionAbandoned()
	case model.TitleReturned:
		if m.Phase != model.PhaseCampaignWon {
			return m, nil
		}
		return m.fresh(), nil
	case model.ZoneSelected:
		return m.startExpedition(msg.ZoneID)
	case model.ResultsClosed:
		if m.Phase != model.PhaseExpeditionEnded {
			return m, nil
		}
		m.Phase = model.PhaseHub
		m.Expedition = model.ExpeditionResult{}
		return m, nil
	case model.CampaignLeft:
		return m.handleCampaignLeft(), nil

	case model.CombatEnded:
		return m.handleCombatEnded(msg)

	case model.CampaignResumed:
		return m.resume(msg)
	case model.CampaignSaved:
		m.SaveNotice = ""
		if msg.Code != 0 {
			m.SaveNotice = "Could not save the campaign: " + msg.Message
		}
		return m, nil
	case model.SaveDeleted:
		m.SaveNotice = ""
		if msg.Code != 0 {
			m.SaveNotice = "Could not delete the finished campaign's save: " + msg.Message
		}
		return m, nil

	case model.ChoiceSelected:
		return m.handleChoiceSelected(msg)
	case model.ItemDragStarted:
		return m.handleItemDragStarted(msg)
	case model.ItemDropped:
		return m.handleItemDropped(msg)
	case model.ItemDragCancelled:
		return m.handleItemDragCancelled(msg)

	case model.CampaignStarted:
		if m.Phase != model.PhaseMenu {
			return m, nil
		}
		m = m.fresh()
		m.SavePath = msg.SavePath
		m.Seed = msg.Seed
		m.Content = msg.Content
		m.PlayerRoster = DeepCopyUnits(msg.Roster)
		m.Equipped = map[string][2]string{}
		for _, u := range m.PlayerRoster {
			m.Equipped[u.ID] = [2]string{}
		}
		m.Campaign = model.Campaign{Cleared: map[string]bool{}}
		m.Phase = model.PhaseHub
		return m, nil
	case model.RewardOptionsDrawn:
		return m.handleRewardOptionsDrawn(msg)
	case model.NextFightDrawn:
		return m.handleNextFightDrawn(msg)

	case model.CombatStarted:
		if m.Phase != model.PhaseInterCombat {
			return m, nil // only the fight card starts a fight
		}
		m.Phase = model.PhaseCombat
		m.FightNumber++
		m.CurrentEncounterID = msg.EncounterID
		m.Combat = msg.Combat
		m.ItemDrag = model.ItemDragState{} // a drag never carries into a fight (Q12)
		// Trigger first round (Wave 3)
		return m, StartNextRound(m.FightSeed(), 1, getAllUnits(m.Combat), msg.Timestamp)

	case model.RoundStarted:
		return m.handleRoundStarted(msg)
	case model.PreviewDone:
		return m.handlePreviewDone(msg)
	case model.DieLockToggled:
		return m.handleDieLockToggled(msg)
	case model.RerollClicked:
		return m.handleRerollClicked(msg)
	case model.RerollRequested:
		return m.handleRerollRequested(msg)
	case model.CantripsFired:
		return m.handleCantripsFired(msg)
	case model.FightWon:
		return m.handleFightWon()
	case model.HealthSet:
		return m.handleHealthSet(msg)
	case model.ItemGranted:
		return m.handleItemGranted(msg)
	case model.DieSelected:
		return m.handleDieSelected(msg)
	case model.ManaDieUsed:
		return m.handleManaDieUsed(msg)
	case model.SpellSelected:
		return m.handleSpellSelected(msg)
	case model.SpellDeselected:
		return m.handleSpellDeselected(msg)
	case model.SpellCast:
		return m.handleSpellCast(msg)
	case model.DieDeselected:
		return m.handleDieDeselected(msg)
	case model.DiceActivated:
		return m.handleDiceActivated(msg)
	case model.ActionResolved:
		return m.handleActionResolved(msg)
	case model.UpkeepResolved:
		return m.handleUpkeepResolved(msg)
	case model.PlayerCommandDone:
		return m.handlePlayerCommandDone(msg)
	case model.DicePhaseAdvanced:
		return m.handleDicePhaseAdvanced(msg)

	// AI targeting and execution
	case model.AITargetsComputed:
		return m.handleAITargetsComputed(msg)
	case model.ExecutionComplete:
		return m.handleExecutionComplete(msg)
	case model.RoundEnded:
		return m.handleRoundEnded(msg)
	case model.UndoRequested:
		return m.handleUndoRequested(msg)
	case model.DieUnlocked:
		return m.handleDieUnlocked(msg)
	case model.UnlockAllDiceRequested:
		return m.handleUnlockAllDiceRequested(msg)
	case model.AllDiceLocked:
		return m.handleAllDiceLocked(msg)
	case model.EndTurnRequested:
		return m.handleEndTurnRequested(msg)
	case model.EndTurnConfirmed:
		return m.handleEndTurnConfirmed(msg)
	case model.EndTurnCanceled:
		return m.handleEndTurnCanceled(msg)

	// Wave 7: Click-through execution
	case model.ExecutionAdvanceClicked:
		return m.handleExecutionAdvanceClicked(msg)
	case model.RoundEndClicked:
		return m.handleRoundEndClicked(msg)

	// The pause menu (menu.go)
	case model.MenuOpened:
		return m.openMenu(), nil
	case model.MenuClosed:
		return m.handleMenuClosed(), nil
	case model.MenuNavigated:
		return m.handleMenuNavigated(msg), nil
	case model.SettingValueCycled:
		return m.cycleSetting(msg.Delta), nil
	case model.AbandonRequested:
		return m.handleAbandonRequested(), nil
	case model.QuitUnsavedRequested:
		return m.handleLeaveUnsaved(model.MenuRowQuitToTitle, model.ConfirmQuitUnsaved), nil
	case model.ExitUnsavedRequested:
		return m.handleLeaveUnsaved(model.MenuRowExit, model.ConfirmExitUnsaved), nil
	case model.ConfirmCanceled:
		return m.handleConfirmCanceled(), nil
	case model.NewCampaignRequested:
		return m.handleNewCampaignRequested(), nil
	case model.BatchedMsgs:
		panic("tea.Update: BatchedMsgs reached Update; the runtime unpacks it")
	}
	panic(fmt.Sprintf("tea.Update: unhandled Msg type %T", msg))
}

// checkCombatEnd returns the victor if combat has ended, or VictorNone if ongoing.
// A fight ends when one side has no living unit; the player wins a mutual
// wipe (spec L).
func (m Model) checkCombatEnd() model.Victor {
	switch {
	case !AnyAliveUnits(m.Combat.EnemyUnits):
		return model.VictorPlayer
	case !AnyAliveUnits(m.Combat.PlayerUnits):
		return model.VictorEnemy
	default:
		return model.VictorNone
	}
}

// applyCombatEnd checks for combat end and updates model if combat is over.
// Returns the updated model and a Cmd that emits CombatEnded if combat ended.
func (m Model) applyCombatEnd() (Model, model.Cmd) {
	if m.Combat.Phase != model.CombatActive {
		return m, nil
	}
	victor := m.checkCombatEnd()
	if victor == model.VictorNone {
		return m, nil
	}
	combat := m.Combat
	combat.Phase = model.CombatResolved
	combat.Victor = victor.String()
	combat.Log = appendLogEntry(combat.Log, "combat ended: "+victor.String()+" wins")
	m.Combat = combat
	return m, func() model.Msg { return model.CombatEnded{Victor: victor} }
}

// Helper functions

func getAllUnits(combat model.CombatModel) []entity.Unit {
	all := make([]entity.Unit, 0, len(combat.PlayerUnits)+len(combat.EnemyUnits))
	all = append(all, combat.PlayerUnits...)
	all = append(all, combat.EnemyUnits...)
	return all
}

// appendLogEntry adds an entry shown immediately, pruning oldest if over
// MaxLogEntries. Returns new slice (TEA immutability).
func appendLogEntry(log []model.LogLine, entry string) []model.LogLine {
	return appendLogEntryAt(log, entry, 0)
}

// logShowAt is the ShowAt for a non-action line: after queued action lines
// while a schedule is pending, else immediate.
func logShowAt(combat model.CombatModel) int64 {
	if len(combat.Schedule) > 0 {
		return combat.ScheduleTail
	}
	return 0
}

// appendLogEntryAt adds an entry shown from showAt, pruning oldest if over
// MaxLogEntries. Returns new slice (TEA immutability).
func appendLogEntryAt(log []model.LogLine, entry string, showAt int64) []model.LogLine {
	newLog := make([]model.LogLine, len(log), len(log)+1)
	copy(newLog, log)
	newLog = append(newLog, model.LogLine{Text: entry, ShowAt: showAt})
	if len(newLog) > model.MaxLogEntries {
		pruned := make([]model.LogLine, model.MaxLogEntries)
		copy(pruned, newLog[len(newLog)-model.MaxLogEntries:])
		return pruned
	}
	return newLog
}

// appendLogEntries adds multiple entries (shown immediately) with bounded size.
// Returns new slice (TEA immutability).
func appendLogEntries(log []model.LogLine, entries []string) []model.LogLine {
	if len(entries) == 0 {
		return log
	}
	newLog := make([]model.LogLine, len(log), len(log)+len(entries))
	copy(newLog, log)
	for _, e := range entries {
		newLog = append(newLog, model.LogLine{Text: e})
	}
	if len(newLog) > model.MaxLogEntries {
		pruned := make([]model.LogLine, model.MaxLogEntries)
		copy(pruned, newLog[len(newLog)-model.MaxLogEntries:])
		return pruned
	}
	return newLog
}

// DeepCopyUnits creates deep copies of units preserving their IDs.
// Exported for use by app package when building combat from roster.
func DeepCopyUnits(units []entity.Unit) []entity.Unit {
	if units == nil {
		return nil
	}
	copied := make([]entity.Unit, len(units))
	for i, u := range units {
		copied[i] = entity.CopyUnit(u, u.ID) // Same ID, deep copy
	}
	return copied
}

// removeDeadUnits filters out units with health <= 0.
func removeDeadUnits(units []entity.Unit) []entity.Unit {
	alive := make([]entity.Unit, 0, len(units))
	for _, u := range units {
		if u.IsAlive() {
			alive = append(alive, u)
		}
	}
	return alive
}

// ===== Dice Phase Helpers (Wave 2) =====

// isValidDiceInteraction validates dice interaction prerequisites.
// Rejects interactions when: not in combat phase, combat is paused, or wrong dice phase.
func (m Model) isValidDiceInteraction(unitID string, requiredPhase model.DicePhase) bool {
	// Check game-level phase
	if m.Phase != model.PhaseCombat {
		return false
	}
	// Reject when paused
	if m.Combat.Phase != model.CombatActive {
		return false
	}
	// Check dice phase
	if m.Combat.DicePhase != requiredPhase {
		return false
	}
	// Validate unit is a player unit
	return m.Combat.IsPlayerUnit(unitID)
}

// findUnitByID returns a pointer to the unit with given ID, or nil.
func findUnitByID(combat model.CombatModel, unitID string) *entity.Unit {
	for i := range combat.PlayerUnits {
		if combat.PlayerUnits[i].ID == unitID {
			return &combat.PlayerUnits[i]
		}
	}
	for i := range combat.EnemyUnits {
		if combat.EnemyUnits[i].ID == unitID {
			return &combat.EnemyUnits[i]
		}
	}
	return nil
}

// AllPlayerDiceLocked checks if all player unit dice are locked.
// Exported for use by renderer and app packages.
func AllPlayerDiceLocked(combat model.CombatModel) bool {
	for _, u := range combat.PlayerUnits {
		if !u.IsAlive() || !u.HasDie() {
			continue
		}
		if rd, exists := combat.RolledDice[u.ID]; exists && !rd.Locked {
			return false
		}
	}
	return true
}

// CountUsablePlayerDice counts the hero dice still usable this turn
// (resolve.Usable). The app sends it with EndTurnRequested.
func CountUsablePlayerDice(combat model.CombatModel) int {
	count := 0
	for _, u := range combat.PlayerUnits {
		if resolve.Usable(combat, u.ID) {
			count++
		}
	}
	return count
}

// MandatoryUnused counts the living heroes whose current face carries
// mandatory and whose die is still usable: the turn can't end while any
// remain (oracle 12).
func MandatoryUnused(combat model.CombatModel) int {
	count := 0
	for _, u := range combat.PlayerUnits {
		if f, _ := resolve.CurrentPips(combat, u.ID); f.Has(entity.KeywordMandatory) && resolve.Usable(combat, u.ID) {
			count++
		}
	}
	return count
}

// stickyLocked reports whether hero unitID's current face carries sticky:
// its die locks when rolled and can't be unlocked (oracle 13).
func stickyLocked(combat model.CombatModel, unitID string) bool {
	if !combat.IsPlayerUnit(unitID) {
		return false
	}
	if _, ok := combat.RolledDice[unitID]; !ok {
		return false
	}
	f, _ := resolve.CurrentPips(combat, unitID)
	return f.Has(entity.KeywordSticky)
}

// statusesOf is st cut to the units in line, nil when none have a status.
func statusesOf(st map[string]model.UnitStatus, units []entity.Unit) map[string]model.UnitStatus {
	var out map[string]model.UnitStatus
	for _, u := range units {
		if s, ok := st[u.ID]; ok {
			if out == nil {
				out = map[string]model.UnitStatus{}
			}
			out[u.ID] = s.Clone()
		}
	}
	return out
}

// lockAutoDice locks every hero die whose current face is sticky, and every
// exerted hero die that landed blank (oracle 2026-12-13, item 12: unlocking
// it stays allowed). The caller owns combat.RolledDice.
func lockAutoDice(combat model.CombatModel) {
	for _, u := range combat.PlayerUnits {
		exerted := combat.Statuses[u.ID].Has(model.StatusExert)
		if rd, ok := combat.RolledDice[u.ID]; ok && (stickyLocked(combat, u.ID) || exerted && blankNow(combat, u.ID)) {
			rd.Locked = true
			combat.RolledDice[u.ID] = rd
		}
	}
}

// blankNow reports whether unitID's current effective face is blank.
func blankNow(combat model.CombatModel, unitID string) bool {
	f, _ := resolve.CurrentPips(combat, unitID)
	return f.Type == entity.DieBlank
}

// ===== Dice Phase Handlers (Wave 2) =====

func (m Model) handleRoundStarted(msg model.RoundStarted) (Model, model.Cmd) {
	if m.Phase != model.PhaseCombat {
		return m, nil
	}
	combat := m.Combat
	combat.Round = msg.Round
	combat.DicePhase = model.DicePhasePreview
	combat.RerollsRemaining = model.DefaultRerollsPerRound
	combat.RolledDice = make(map[string]entity.RolledDie)
	combat.ActivatedDice = make(map[string]bool)
	combat.PlayerTargets = make(map[string]string)
	combat.EnemyTargets = make(map[string]string)
	combat.EnemyDefenseTargets = make(map[string]string)
	combat.SelectedUnitID = ""
	combat.Schedule = nil
	combat.ScheduleTail = 0
	combat.EndTurnConfirmPending = false
	combat.UsableDiceRemaining = 0
	combat.History = nil // the dice-use history lasts one turn (Ref §1.3)

	// Turn each roll index into the unit's RolledDie
	allUnits := getAllUnits(combat)
	for _, unit := range allUnits {
		faceIdx, ok := msg.UnitRolls[unit.ID]
		if !ok || !unit.HasDie() {
			continue
		}
		combat.RolledDice[unit.ID] = entity.RolledDie{
			Faces:     entity.CopyFaces(unit.Die.Faces),
			FaceIndex: faceIdx,
			Locked:    false,
			Fired:     false,
		}
		combat.ActivatedDice[unit.ID] = false
	}
	lockAutoDice(combat)

	// Announce new round in combat log
	combat.Log = appendLogEntryAt(combat.Log, fmt.Sprintf("--- Round %d ---", combat.Round), logShowAt(combat))

	m.Combat = combat

	// Compute AI targets for enemy units
	return m, ComputeAITargets(m.Combat, m.FightSeed()+int64(msg.Round)*7919, msg.Timestamp)
}

func (m Model) handlePreviewDone(msg model.PreviewDone) (Model, model.Cmd) {
	// Validate game and combat state
	if m.Phase != model.PhaseCombat {
		return m, nil
	}
	if m.Combat.Phase != model.CombatActive {
		return m, nil
	}
	if m.Combat.DicePhase != model.DicePhasePreview {
		return m, nil
	}
	combat := m.Combat
	combat.DicePhase = model.DicePhasePlayerCommand
	combat.InitialRerolls = combat.RerollsRemaining
	m.Combat = combat
	m = m.startUndo()

	// Auto-advance if player has no actionable dice (all blank) and can't cast
	if turnSpent(m.Combat) {
		return m, func() model.Msg { return model.PlayerCommandDone{} }
	}
	return m, nil
}

func (m Model) handleDieLockToggled(msg model.DieLockToggled) (Model, model.Cmd) {
	if !m.isValidDiceInteraction(msg.UnitID, model.DicePhasePlayerCommand) {
		return m, nil
	}

	combat := m.Combat
	combat.RolledDice = entity.CopyRolledDiceMap(combat.RolledDice)

	if rd, ok := combat.RolledDice[msg.UnitID]; ok && rd.Locked && (stickyLocked(combat, msg.UnitID) || rd.Uses > 0) {
		return m, nil // a sticky die, or one partway through its uses, stays locked
	}
	if rd, ok := combat.RolledDice[msg.UnitID]; ok {
		rd.Locked = !rd.Locked
		combat.RolledDice[msg.UnitID] = rd
		if !rd.Locked {
			combat.SelectedSpell = "" // dice use ends: spells need every die locked
		}
	}

	m.Combat = combat
	return m.logUndo(msg), nil
}

// handleRerollClicked answers a reroll press with the reroll Cmd (spec J).
// The seed adds the rerolls used this round, so successive rerolls differ.
func (m Model) handleRerollClicked(msg model.RerollClicked) (Model, model.Cmd) {
	c := m.Combat
	if m.Phase != model.PhaseCombat || c.Phase != model.CombatActive {
		return m, nil
	}
	if c.DicePhase != model.DicePhasePlayerCommand {
		return m, nil
	}
	if c.RerollsRemaining <= 0 || AllPlayerDiceLocked(c) {
		return m, nil
	}
	used := int64(c.InitialRerolls - c.RerollsRemaining)
	return m, RerollAllUnlockedDice(rerollSeed(m, used), c, msg.Timestamp)
}

// rerollSeed is the seed of the reroll after used rerolls this round.
func rerollSeed(m Model, used int64) int64 {
	return m.FightSeed() + int64(m.Combat.Round)*100 + used*7_907
}

// handleFightWon is the win cheat (spec J): the fight ends as a player win
// through the same CombatEnded path a real win takes.
func (m Model) handleFightWon() (Model, model.Cmd) {
	if m.Phase != model.PhaseCombat || m.Combat.Phase != model.CombatActive {
		return m, nil
	}
	return m, func() model.Msg { return model.CombatEnded{Victor: model.VictorPlayer} }
}

func (m Model) handleRerollRequested(msg model.RerollRequested) (Model, model.Cmd) {
	// Validate game state
	if m.Phase != model.PhaseCombat || m.Combat.Phase != model.CombatActive {
		return m, nil
	}
	if m.Combat.DicePhase != model.DicePhasePlayerCommand {
		return m, nil
	}
	if m.Combat.RerollsRemaining <= 0 {
		return m, nil
	}

	combat := m.Combat
	seed := rerollSeed(m, int64(combat.InitialRerolls-combat.RerollsRemaining)) + 1
	combat.RerollsRemaining--
	combat.RolledDice = entity.CopyRolledDiceMap(combat.RolledDice)

	// Apply the new face index of every rerolled die
	for unitID, faceIdx := range msg.Results {
		if rd, ok := combat.RolledDice[unitID]; ok {
			rd.FaceIndex = faceIdx
			combat.RolledDice[unitID] = rd
		}
	}

	lockAutoDice(combat)

	// Auto-lock all player dice if no rerolls remaining
	if combat.RerollsRemaining == 0 {
		for _, u := range combat.PlayerUnits {
			if rd, ok := combat.RolledDice[u.ID]; ok {
				rd.Locked = true
				combat.RolledDice[u.ID] = rd
			}
		}
	}

	m.Combat = combat
	m = m.startUndo() // rerolls are not undoable: undo starts over from here

	// The rerolled dice land: their cantrips fire (Ref §10). Locked dice
	// don't roll, so don't re-fire (oracle 14). The result auto-advances.
	if landed := landedCantrips(m.Combat, slices.Sorted(maps.Keys(msg.Results))); len(landed) > 0 {
		return m, FireCantrips(m.Combat, landed, seed, msg.Timestamp, false)
	}

	// Auto-advance if player has no actionable dice after rerolls exhausted
	if m.Combat.RerollsRemaining == 0 && turnSpent(m.Combat) {
		return m, func() model.Msg { return model.PlayerCommandDone{} }
	}
	return m, nil
}

func (m Model) handleDieSelected(msg model.DieSelected) (Model, model.Cmd) {
	if !m.isValidDiceInteraction(msg.UnitID, model.DicePhasePlayerCommand) {
		return m, nil
	}
	// Check unit has a die
	_, exists := m.Combat.RolledDice[msg.UnitID]
	if !exists {
		return m, nil
	}
	// Check die not already activated
	if m.Combat.ActivatedDice[msg.UnitID] {
		return m, nil
	}
	// A mana face has no target: it is used by ManaDieUsed (spec K)
	if ManaReady(m.Combat, msg.UnitID) {
		return m, nil
	}

	combat := m.Combat
	combat.SelectedUnitID = msg.UnitID
	combat.SelectedSpell = ""
	m.Combat = combat
	return m.logUndo(msg), nil
}

func (m Model) handleDieDeselected(msg model.DieDeselected) (Model, model.Cmd) {
	// Validate game and combat state
	if m.Phase != model.PhaseCombat {
		return m, nil
	}
	if m.Combat.Phase != model.CombatActive {
		return m, nil
	}

	combat := m.Combat
	combat.SelectedUnitID = ""
	m.Combat = combat
	return m.logUndo(msg), nil
}

func (m Model) handleDiceActivated(msg model.DiceActivated) (Model, model.Cmd) {
	if !m.isValidDiceInteraction(msg.SourceUnitID, model.DicePhasePlayerCommand) {
		return m, nil
	}
	// Validate source is selected unit
	if msg.SourceUnitID != m.Combat.SelectedUnitID {
		return m, nil
	}

	rd, exists := m.Combat.RolledDice[msg.SourceUnitID]
	if !exists || rd.Fired {
		return m, nil
	}

	// The engine says what the face may target: the alive source, its face
	// type, eliminate and heavy, and the pips (resolve.LegalTargets).
	if !slices.Contains(resolve.LegalTargets(m.Combat, msg.SourceUnitID), msg.TargetUnitID) {
		return m, nil
	}

	combat := m.Combat
	combat.RolledDice = entity.CopyRolledDiceMap(combat.RolledDice)
	combat.ActivatedDice = maps.Clone(combat.ActivatedDice)
	combat.PlayerTargets = maps.Clone(combat.PlayerTargets)

	// One use. The die is used once its face's uses are spent: 1, or 2 with
	// double use, 4 with quad use, read before this use (Ref §10).
	limit := resolve.UseLimit(combat, msg.SourceUnitID)
	used := rd
	used.Uses++
	used.Fired = used.Uses >= limit
	combat.RolledDice[msg.SourceUnitID] = used
	combat.PlayerTargets[msg.SourceUnitID] = msg.TargetUnitID
	combat.ActivatedDice[msg.SourceUnitID] = used.Fired
	combat.SelectedUnitID = ""

	m.Combat = combat

	// Resolve reads the fired die's face from the combat.
	action := model.Action{SourceUnitID: msg.SourceUnitID, TargetUnitID: msg.TargetUnitID}
	return m.logUndo(msg), ResolveAction(m.Combat, action, msg.Timestamp)
}

// handleActionResolved folds an action's events into the combat: it
// schedules the presentation, applies the events, logs them, prunes dead
// targets, then ends the fight, chains the next enemy or ends the turn.
func (m Model) handleActionResolved(msg model.ActionResolved) (Model, model.Cmd) {
	m = m.foldAction(msg.SourceUnitID, logName(msg.SourceUnitID), msg.Events, msg.Timestamp)
	combat := m.Combat
	m = m.logUndo(msg)

	// Check if combat ended
	// Combat ends now (J1.13a): rules never wait on the presentation, which
	// the app plays from the schedule after the fact.
	if victor := m.checkCombatEnd(); victor != model.VictorNone {
		return m.applyCombatEnd()
	}

	// Chain next enemy unit during execution phase
	if combat.DicePhase == model.DicePhaseExecution {
		return m.advanceEnemyExecution(msg.SourceUnitID, msg.Timestamp)
	}

	// Auto-advance when all player dice are activated and Burst is unaffordable
	if combat.DicePhase == model.DicePhasePlayerCommand && turnSpent(m.Combat) {
		return m, func() model.Msg { return model.PlayerCommandDone{} }
	}

	return m, nil
}

// logName is source's name in the combat log: "Burst" for a spell, which
// has no source unit (spec K).
func logName(source string) string {
	if source == "" {
		return "Burst"
	}
	return source
}

// foldAction folds one action's events into the combat: a schedule entry
// when timestamp is set (before Apply, so each target's before-values are
// captured), the events, and one log line per presented event, credited to
// logSource.
func (m Model) foldAction(source, logSource string, events []model.Event, timestamp int64) Model {
	combat := m.Combat
	// EventDieUsed feeds the history only: it is neither played nor logged.
	shown := presentedEvents(events)
	var textStartedAt int64
	// An action with nothing to show (a record-only side, an upkeep of bare
	// ticks) plays no beat (Q4 final review 3).
	if timestamp > 0 && len(shown) > 0 {
		entry := model.ScheduledAction{
			SourceUnitID: source,
			Targets:      actionTargetsBefore(combat, shown),
			Events:       shown,
		}
		combat.NextActionSeq++
		entry.Seq = combat.NextActionSeq
		entry.PlayAt = model.NextPlayAt(combat.ScheduleTail, timestamp)
		combat.Schedule = append(model.CopySchedule(combat.Schedule), entry)
		combat.ScheduleTail = entry.End()
		textStartedAt = entry.Impact()
	}

	combat = resolve.Apply(combat, events)
	for _, ev := range shown {
		combat.Log = appendLogEntryAt(combat.Log, eventLogLine(logSource, ev), textStartedAt)
	}
	m.Combat = combat
	return m
}

// handleCantripsFired folds each cantrip in order, ends the fight if one won
// it, and starts undo over: a cantrip is not undoable (Ref §1.1). Then it
// auto-advances as the roll or reroll that landed the dice would have.
func (m Model) handleCantripsFired(msg model.CantripsFired) (Model, model.Cmd) {
	// The first roll's land in the preview, a reroll's in player command.
	want := model.DicePhasePlayerCommand
	if msg.Initial {
		want = model.DicePhasePreview
	}
	if m.Phase != model.PhaseCombat || m.Combat.Phase != model.CombatActive || m.Combat.DicePhase != want {
		return m, nil
	}
	for _, r := range msg.Results {
		m = m.foldAction(r.SourceUnitID, logName(r.SourceUnitID), r.Events, msg.Timestamp)
	}
	if m.checkCombatEnd() != model.VictorNone {
		return m.applyCombatEnd()
	}
	m = m.startUndo()
	if msg.Initial {
		return m, nil // the preview's end auto-advances (handlePreviewDone)
	}
	if turnSpent(m.Combat) && m.Combat.RerollsRemaining == 0 {
		return m, func() model.Msg { return model.PlayerCommandDone{} }
	}
	return m, nil
}

// playerIDs lists the ids of combat's heroes in line order.
func playerIDs(combat model.CombatModel) []string {
	ids := make([]string, 0, len(combat.PlayerUnits))
	for _, u := range combat.PlayerUnits {
		ids = append(ids, u.ID)
	}
	return ids
}

// presentedEvents is the events of evs that are played and logged, in order.
func presentedEvents(evs []model.Event) []model.Event {
	out := make([]model.Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Kind.Presented() {
			out = append(out, ev)
		}
	}
	return out
}

// eventLogLine is ev's line in the combat log. Faces show 1-based.
func eventLogLine(source string, ev model.Event) string {
	switch ev.Kind {
	case model.EventManaGained:
		return fmt.Sprintf("%s +%d mana", ev.TargetUnitID, ev.Value)
	case model.EventPipsChanged:
		if ev.Face == model.AllFaces {
			return fmt.Sprintf("%s all sides %+d", ev.TargetUnitID, ev.Value)
		}
		return fmt.Sprintf("%s side %d %+d", ev.TargetUnitID, ev.Face+1, ev.Value)
	case model.EventSideBlanked:
		return fmt.Sprintf("%s side %d blanked", ev.TargetUnitID, ev.Face+1)
	case model.EventDied:
		return ev.TargetUnitID + " dies"
	case model.EventDieReadied:
		return ev.TargetUnitID + "'s die is ready again"
	case model.EventFled:
		return ev.TargetUnitID + " flees"
	case model.EventStatusGained:
		net := ev.Value - ev.Blocked
		switch {
		case !ev.Status.HasValue() && ev.Blocked > 0:
			return ev.TargetUnitID + ": " + ev.Status.String() + " has no effect"
		case ev.Status.HasValue() && ev.Blocked > 0 && net <= 0:
			return ev.TargetUnitID + "'s cleanse stops " + ev.Status.Label(ev.Value)
		}
		return ev.TargetUnitID + " gains " + ev.Status.Label(net)
	case model.EventCleansed:
		return fmt.Sprintf("%s cleansed %d", ev.TargetUnitID, ev.Value)
	case model.EventMaxHealthGained:
		return fmt.Sprintf("%s +%d max hp", ev.TargetUnitID, ev.Value)
	case model.EventDamaged, model.EventShielded, model.EventHealed, model.EventDieUsed, model.EventInvalid,
		model.EventUpkeepTicked:
	}
	return fmt.Sprintf("%s -> %s: %s %d", source, ev.TargetUnitID, ev.Kind, ev.Value)
}

// actionTargetsBefore returns each distinct event target's health and shields
// as they stand in combat, in first-seen order. Targets not in combat are
// skipped: there is no unit to present, and 0 would be a made-up value.
func actionTargetsBefore(combat model.CombatModel, events []model.Event) []model.ActionTarget {
	var targets []model.ActionTarget
	seen := make(map[string]bool)
	for _, ev := range events {
		if seen[ev.TargetUnitID] {
			continue
		}
		seen[ev.TargetUnitID] = true
		u := findUnitByID(combat, ev.TargetUnitID)
		if u == nil {
			continue
		}
		targets = append(targets, model.ActionTarget{
			UnitID:        ev.TargetUnitID,
			HealthBefore:  u.Attributes["health"].Base,
			ShieldsBefore: u.Attributes["shields"].Base,
		})
	}
	return targets
}

// updateUnitShields sets shields for a unit in the slice.
func updateUnitShields(units []entity.Unit, unitID string, newShields int) {
	for i, u := range units {
		if u.ID != unitID {
			continue
		}
		attrs := core.CopyAttributes(u.Attributes)
		if s, ok := attrs["shields"]; ok {
			s.Base = newShields
			attrs["shields"] = s
		} else if newShields > 0 {
			attrs["shields"] = core.Attribute{Name: "shields", Base: newShields, Min: 0}
		}
		units[i].Attributes = attrs
		break
	}
}

// updateUnitHealth sets health for a unit in the slice.
func updateUnitHealth(units []entity.Unit, unitID string, newHealth int) {
	for i, u := range units {
		if u.ID != unitID {
			continue
		}
		attrs := core.CopyAttributes(u.Attributes)
		if h, ok := attrs["health"]; ok {
			h.Base = newHealth
			attrs["health"] = h
		}
		units[i].Attributes = attrs
		break
	}
}

func (m Model) handlePlayerCommandDone(_ model.PlayerCommandDone) (Model, model.Cmd) {
	if m.Combat.DicePhase != model.DicePhasePlayerCommand {
		return m, nil
	}

	combat := m.Combat
	combat.DicePhase = model.DicePhaseExecution
	combat.SelectedUnitID = ""
	combat.SelectedSpell = ""
	combat.Mana = min(combat.Mana, model.MaxStoredMana) // spec K: cut at the end of the player's turn
	combat.EndTurnConfirmPending = false
	combat.UsableDiceRemaining = 0
	combat.InitialRerolls = 0
	m.Combat = combat
	m = m.clearUndo()

	// Wait for player click to execute attacks
	return m, nil
}

func (m Model) handleDicePhaseAdvanced(msg model.DicePhaseAdvanced) (Model, model.Cmd) {
	combat := m.Combat
	combat.DicePhase = msg.NewPhase
	m.Combat = combat
	return m, nil
}

func (m Model) handleAllDiceLocked(msg model.AllDiceLocked) (Model, model.Cmd) {
	if m.Phase != model.PhaseCombat {
		return m, nil
	}
	if m.Combat.Phase != model.CombatActive {
		return m, nil
	}
	if m.Combat.DicePhase != model.DicePhasePlayerCommand {
		return m, nil
	}
	if AllPlayerDiceLocked(m.Combat) {
		return m, nil // Already all locked
	}

	combat := m.Combat
	combat.RolledDice = entity.CopyRolledDiceMap(combat.RolledDice)

	for _, u := range combat.PlayerUnits {
		if !u.IsAlive() || !u.HasDie() {
			continue
		}
		if rd, ok := combat.RolledDice[u.ID]; ok {
			rd.Locked = true
			combat.RolledDice[u.ID] = rd
		}
	}

	m.Combat = combat
	return m.logUndo(msg), nil
}

func (m Model) handleEndTurnRequested(msg model.EndTurnRequested) (Model, model.Cmd) {
	if m.Phase != model.PhaseCombat {
		return m, nil
	}
	if m.Combat.Phase != model.CombatActive {
		return m, nil
	}
	if m.Combat.DicePhase != model.DicePhasePlayerCommand {
		return m, nil
	}
	if !AllPlayerDiceLocked(m.Combat) {
		return m, nil // Must lock all dice first
	}
	if MandatoryUnused(m.Combat) > 0 {
		return m, nil // mandatory dice must be used (oracle 12)
	}

	// Edge case: 0 usable dice - skip confirmation, unless mana above the
	// max would be lost (spec K: "You can only keep 3 max mana")
	if msg.UsableDiceCount == 0 && m.Combat.Mana <= model.MaxStoredMana {
		combat := m.Combat
		combat.Log = appendLogEntryAt(combat.Log, "ended turn early (no usable dice)", logShowAt(combat))
		m.Combat = combat
		return m.logUndo(msg), func() model.Msg { return model.PlayerCommandDone{} }
	}

	// Enter confirmation state
	combat := m.Combat
	combat.EndTurnConfirmPending = true
	combat.UsableDiceRemaining = msg.UsableDiceCount
	m.Combat = combat
	return m.logUndo(msg), nil
}

func (m Model) handleEndTurnConfirmed(_ model.EndTurnConfirmed) (Model, model.Cmd) {
	if !m.Combat.EndTurnConfirmPending || MandatoryUnused(m.Combat) > 0 {
		return m, nil
	}

	combat := m.Combat
	combat.EndTurnConfirmPending = false
	diceWord := "dice"
	if combat.UsableDiceRemaining == 1 {
		diceWord = "die"
	}
	entry := fmt.Sprintf("ended turn early (%d %s skipped)", combat.UsableDiceRemaining, diceWord)
	if combat.UsableDiceRemaining == 0 {
		entry = "ended turn"
	}
	combat.Log = appendLogEntryAt(combat.Log, entry, logShowAt(combat))
	combat.UsableDiceRemaining = 0
	m.Combat = combat

	return m, func() model.Msg { return model.PlayerCommandDone{} }
}

func (m Model) handleEndTurnCanceled(msg model.EndTurnCanceled) (Model, model.Cmd) {
	if !m.Combat.EndTurnConfirmPending {
		return m, nil
	}

	combat := m.Combat
	combat.EndTurnConfirmPending = false
	combat.Log = appendLogEntryAt(combat.Log, "canceled end turn", logShowAt(combat))
	combat.UsableDiceRemaining = 0
	m.Combat = combat
	return m.logUndo(msg), nil
}

// ===== AI Targeting and Execution Handlers =====

func (m Model) handleAITargetsComputed(msg model.AITargetsComputed) (Model, model.Cmd) {
	if m.Phase != model.PhaseCombat {
		return m, nil
	}
	combat := m.Combat
	combat.EnemyTargets = maps.Clone(msg.Targets)
	combat.EnemyDefenseTargets = maps.Clone(msg.DefenseTargets)

	m.Combat = combat
	// The monsters have committed, so the hero dice land face up now and
	// their cantrips fire, with no input (Ref §10, oracle 15; oracle
	// 2026-12-13: Slice & Dice waits for none).
	if m.Combat.DicePhase != model.DicePhasePreview {
		return m, nil
	}
	if landed := landedCantrips(m.Combat, playerIDs(m.Combat)); len(landed) > 0 {
		seed := m.FightSeed() + int64(combat.Round)*7_919 + 1
		return m, FireCantrips(m.Combat, landed, seed, msg.Timestamp, true)
	}
	return m, nil
}

func (m Model) handleExecutionComplete(msg model.ExecutionComplete) (Model, model.Cmd) {
	// Only from RoundEnd: the enemy phase reaches it through the upkeep
	// (Q4), so accepting it in Execution would skip the upkeep.
	if m.Combat.DicePhase != model.DicePhaseRoundEnd {
		return m, nil
	}
	return m, func() model.Msg { return model.RoundEnded(msg) }
}

func (m Model) handleRoundEnded(msg model.RoundEnded) (Model, model.Cmd) {
	// Guard: only process once per round (prevents double increment from multiple timers)
	if m.Combat.DicePhase != model.DicePhaseRoundEnd {
		return m, nil
	}
	combat := m.Combat
	combat.PlayerUnits = slices.Clone(combat.PlayerUnits)
	combat.EnemyUnits = slices.Clone(combat.EnemyUnits)

	// F-152: Remove dead units (HP <= 0) from combat, and their statuses
	combat.PlayerUnits = removeDeadUnits(combat.PlayerUnits)
	combat.EnemyUnits = removeDeadUnits(combat.EnemyUnits)
	combat.Statuses = statusesOf(combat.Statuses, slices.Concat(combat.PlayerUnits, combat.EnemyUnits))

	// F-154: Expire ALL shields
	expireShields := func(units []entity.Unit) {
		for i := range units {
			if s, ok := units[i].Attributes["shields"]; ok && s.Base > 0 {
				attrs := core.CopyAttributes(units[i].Attributes)
				s.Base = 0
				attrs["shields"] = s
				units[i].Attributes = attrs
			}
		}
	}
	expireShields(combat.PlayerUnits)
	expireShields(combat.EnemyUnits)

	// Reset phase state
	combat.DicePhase = model.DicePhaseNone
	combat.PlayerTargets = nil
	combat.EnemyTargets = nil
	combat.EnemyDefenseTargets = nil

	m.Combat = combat

	// Check if combat ended before starting next round
	if victor := m.checkCombatEnd(); victor != model.VictorNone {
		return m.applyCombatEnd()
	}

	// Increment round and start next round immediately
	combat.Round++
	m.Combat = combat
	return m, StartNextRound(m.FightSeed(), combat.Round, getAllUnits(m.Combat), msg.Timestamp)
}

func (m Model) handleDieUnlocked(msg model.DieUnlocked) (Model, model.Cmd) {
	if !m.isValidDiceInteraction(msg.UnitID, model.DicePhasePlayerCommand) {
		return m, nil
	}
	if m.Combat.RerollsRemaining <= 0 {
		return m, nil
	}

	combat := m.Combat
	rd, exists := combat.RolledDice[msg.UnitID]
	if !exists || !rd.Locked || rd.Uses > 0 || combat.ActivatedDice[msg.UnitID] || stickyLocked(combat, msg.UnitID) {
		return m, nil
	}

	combat.RolledDice = entity.CopyRolledDiceMap(combat.RolledDice)
	rd.Locked = false
	combat.RolledDice[msg.UnitID] = rd
	combat.SelectedSpell = "" // dice use ends: spells need every die locked
	m.Combat = combat
	return m.logUndo(msg), nil
}

func (m Model) handleUnlockAllDiceRequested(msg model.UnlockAllDiceRequested) (Model, model.Cmd) {
	if m.Phase != model.PhaseCombat {
		return m, nil
	}
	if m.Combat.Phase != model.CombatActive {
		return m, nil
	}
	if m.Combat.DicePhase != model.DicePhasePlayerCommand {
		return m, nil
	}
	if m.Combat.RerollsRemaining <= 0 {
		return m, nil
	}

	combat := m.Combat
	combat.RolledDice = entity.CopyRolledDiceMap(combat.RolledDice)

	// Unlock all non-activated player dice
	for _, u := range combat.PlayerUnits {
		if !u.IsAlive() || !u.HasDie() {
			continue
		}
		if rd, ok := combat.RolledDice[u.ID]; ok && rd.Uses == 0 && !combat.ActivatedDice[u.ID] && !stickyLocked(combat, u.ID) {
			rd.Locked = false
			combat.RolledDice[u.ID] = rd
		}
	}

	// Clear selection and confirmation state (returning to lock phase)
	combat.EndTurnConfirmPending = false // spec R: going back closes the prompt
	combat.UsableDiceRemaining = 0
	combat.SelectedUnitID = ""
	combat.SelectedSpell = ""
	combat.EndTurnConfirmPending = false
	m.Combat = combat
	return m.logUndo(msg), nil
}

// handleExecutionAdvanceClicked starts per-unit enemy execution on click.
func (m Model) handleExecutionAdvanceClicked(msg model.ExecutionAdvanceClicked) (Model, model.Cmd) {
	if m.Combat.DicePhase != model.DicePhaseExecution {
		return m, nil
	}
	return m.advanceEnemyExecution("", msg.Timestamp)
}

// advanceEnemyExecution fires the action of the next enemy after afterUnitID
// that is alive and has a committed target, marking its die fired. A dead
// enemy is inert; a committed target that has died still takes the action,
// which reaches its slot's neighbors (Ref §20). Commitments are never
// pruned. When every enemy is done, it asks for the upkeep (ResolveUpkeep);
// handleUpkeepResolved then moves the phase to DicePhaseRoundEnd.
func (m Model) advanceEnemyExecution(afterUnitID string, timestamp int64) (Model, model.Cmd) {
	combat := m.Combat
	found := afterUnitID == ""
	for _, unit := range combat.EnemyUnits {
		if !found {
			if unit.ID == afterUnitID {
				found = true
			}
			continue
		}
		_, hasDmg := combat.EnemyTargets[unit.ID]
		_, hasDef := combat.EnemyDefenseTargets[unit.ID]
		if !unit.IsAlive() || (!hasDmg && !hasDef) {
			continue
		}
		combat.RolledDice = entity.CopyRolledDiceMap(combat.RolledDice)
		rd := combat.RolledDice[unit.ID]
		rd.Fired = true // it has acted: projections no longer count it
		combat.RolledDice[unit.ID] = rd
		m.Combat = combat
		return m, ResolveAction(m.Combat, resolve.EnemyAction(m.Combat, unit.ID), timestamp)
	}
	// All enemy units processed: the upkeep comes next (phase Q4).
	m.Combat = combat
	return m, ResolveUpkeep(m.Combat, timestamp)
}

// handleUpkeepResolved folds the upkeep like an action, ends the fight if it
// decided one (a win first, oracle 4), else waits at round end. Dead units
// stay in the line until RoundEnded removes them.
func (m Model) handleUpkeepResolved(msg model.UpkeepResolved) (Model, model.Cmd) {
	if m.Phase != model.PhaseCombat || m.Combat.Phase != model.CombatActive || m.Combat.DicePhase != model.DicePhaseExecution {
		return m, nil
	}
	m = m.foldAction("", "Upkeep", msg.Events, msg.Timestamp)
	if victor := m.checkCombatEnd(); victor != model.VictorNone {
		return m.applyCombatEnd()
	}
	m.Combat.DicePhase = model.DicePhaseRoundEnd
	return m, nil
}

// handleRoundEndClicked advances past round end when player clicks.
func (m Model) handleRoundEndClicked(msg model.RoundEndClicked) (Model, model.Cmd) {
	if m.Combat.DicePhase != model.DicePhaseRoundEnd {
		return m, nil
	}
	// Check victory before starting next round
	if victor := m.checkCombatEnd(); victor != model.VictorNone {
		return m.applyCombatEnd()
	}
	return m, func() model.Msg { return model.ExecutionComplete(msg) }
}

func (m Model) handleCombatEnded(msg model.CombatEnded) (Model, model.Cmd) {
	if m.Phase != model.PhaseCombat {
		return m, nil
	}
	m = m.clearUndo() // a fight can end inside the command phase
	if msg.Victor != model.VictorPlayer {
		return m.endExpedition(model.OutcomeDefeated, m.encounterName(m.CurrentEncounterID))
	}
	// Spec E Q2: every unit returns; HP resets, half for units that died.
	m.PlayerRoster, m.DiedLastFight = rosterAfterWin(m.PlayerRoster, m.Combat.PlayerUnits)
	final, _ := m.Content.Route.FinalZone()
	if m.FightNumber >= m.zone().Fights && m.Campaign.ZoneID == final.ID {
		// Spec N: beating the final zone's boss wins the campaign, with no reward.
		return m.winCampaign()
	}
	m.Phase = model.PhaseInterCombat
	return m.drawReward()
}

// drawReward requests the reward screen the fight just won earns
// (RewardDueAfter), or skips it when none is due.
func (m Model) drawReward() (Model, model.Cmd) {
	due := RewardDueAfter(m.FightNumber, m.zone().Fights, m.Campaign.Replay)
	if due == DueNone {
		return m.afterReward()
	}
	m.DrawCounter++
	m.ChoiceType = model.ChoiceReward
	m.RewardOptions = nil
	return m, DrawRewardOptions(m.Content, m.ExpeditionSeed(), m.PlayerRoster, due, m.FightNumber, m.DrawCounter)
}

// drawNextFight requests the card for the expedition's next fight.
func (m Model) drawNextFight() (Model, model.Cmd) {
	m.DrawCounter++
	m.ChoiceType = model.ChoiceFight
	m.NextFight, m.HasNextFight = model.FightOption{}, false
	return m, DrawNextFight(m.Content, m.ExpeditionSeed(), m.Campaign.ZoneID, m.FightNumber+1, m.DrawCounter, m.CurrentEncounterID)
}

func (m Model) handleRewardOptionsDrawn(msg model.RewardOptionsDrawn) (Model, model.Cmd) {
	if m.Phase != model.PhaseInterCombat || m.ChoiceType != model.ChoiceReward {
		return m, nil
	}
	if len(msg.Options) == 0 {
		// D10: nothing eligible — skip the screen.
		return m.afterReward()
	}
	m.RewardOptions = slices.Clone(msg.Options)
	return m, nil
}

func (m Model) handleNextFightDrawn(msg model.NextFightDrawn) (Model, model.Cmd) {
	if m.Phase != model.PhaseInterCombat || m.ChoiceType != model.ChoiceFight {
		return m, nil
	}
	f := msg.Fight
	f.EnemyUnits = DeepCopyUnits(f.EnemyUnits)
	m.NextFight, m.HasNextFight = f, true
	return m, nil
}

func (m Model) handleChoiceSelected(msg model.ChoiceSelected) (Model, model.Cmd) {
	// Phase guard - only process during inter-combat phase
	if m.Phase != model.PhaseInterCombat {
		return m, nil
	}
	// A choice waits for the item drag to end (spec G Q12).
	if m.ItemDrag.Active {
		return m, nil
	}
	switch m.ChoiceType {
	case model.ChoiceReward:
		if msg.Index < 0 || msg.Index >= len(m.RewardOptions) {
			return m, nil
		}
		m.PlayerRoster, m.Bag = applyRewardOption(m.PlayerRoster, m.Bag, m.DiedLastFight, m.RewardOptions[msg.Index])
		m.RewardOptions = nil
		return m.afterReward()
	case model.ChoiceFight:
		if !m.HasNextFight || msg.Index != 0 {
			return m, nil
		}
		opt := m.NextFight
		m.NextFight, m.HasNextFight = model.FightOption{}, false
		combat := newCombat(m.PlayerRoster, opt.EnemyUnits, m.Equipped, m.Content.Items, m.DiedLastFight)
		return m, func() model.Msg {
			return model.CombatStarted{Combat: combat, EncounterID: opt.EncounterID, Timestamp: msg.Timestamp}
		}
	}
	return m, nil
}

// FightSeed is the base seed for the current fight's dice and AI, so each
// fight of each expedition rolls differently while staying deterministic.
func (m Model) FightSeed() int64 {
	return m.ExpeditionSeed() + int64(m.FightNumber)*1_000_003
}

// encounterName is the name of the encounter with id, or "" if none.
func (m Model) encounterName(id string) string {
	for _, e := range m.Content.Encounters {
		if e.ID == id {
			return e.Name
		}
	}
	return ""
}

// blockedByEndTurnPrompt reports whether the end-turn prompt holds msg
// back: the prompt is modal, so player input other than its answers, undo
// and going back to rolling (spec R: both close it) waits; Escape cancels
// it before the menu can open (P3b). Results and cheats pass.
func blockedByEndTurnPrompt(msg model.Msg) bool {
	if model.KindOf(msg) != model.KindInput {
		return false
	}
	switch msg.(type) {
	case model.EndTurnConfirmed, model.EndTurnCanceled:
		return false
	case model.UndoRequested, model.UnlockAllDiceRequested:
		return false // spec R: undo acts under the prompt, which it closes
	default: // every other Input Msg waits for the prompt
	}
	return true
}
