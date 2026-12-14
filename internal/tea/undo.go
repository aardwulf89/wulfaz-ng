package tea

import (
	"fmt"
	"slices"

	"wulfaz/internal/model"
)

// Undo (J1.13b). Model.UndoBase is the combat as the command phase began, or
// as the last reroll left it; Model.UndoLog holds every Msg Update accepted in
// the phase since. Undo rebuilds the state before the last activation by
// replaying the log up to it through Update, dropping the Cmds: the log keeps
// each Cmd's Result Msg, so replay needs no Cmd. P4 lets UndoBase share
// memory with Combat, and an entry its Msg's Events: nothing writes a
// collection in place.

// UndoEntry is one accepted command-phase Msg in a serializable form. Type
// names the Msg; the other fields carry the data its type has.
type UndoEntry struct {
	Type         string
	UnitID       string // the unit; DiceActivated and ActionResolved: the source
	TargetUnitID string
	Count        int    // EndTurnRequested.UsableDiceCount
	Spell        string // SpellSelected / SpellCast
	Timestamp    int64
	Events       []model.Event
	Seq          int // ActionResolved: the schedule Seq its action got
}

func undoEntryOf(msg model.Msg) UndoEntry {
	switch msg := msg.(type) {
	case model.DieLockToggled:
		return UndoEntry{Type: "DieLockToggled", UnitID: msg.UnitID}
	case model.DieUnlocked:
		return UndoEntry{Type: "DieUnlocked", UnitID: msg.UnitID}
	case model.UnlockAllDiceRequested:
		return UndoEntry{Type: "UnlockAllDiceRequested"}
	case model.AllDiceLocked:
		return UndoEntry{Type: "AllDiceLocked"}
	case model.DieSelected:
		return UndoEntry{Type: "DieSelected", UnitID: msg.UnitID}
	case model.DieDeselected:
		return UndoEntry{Type: "DieDeselected"}
	case model.DiceActivated:
		return UndoEntry{Type: "DiceActivated", UnitID: msg.SourceUnitID, TargetUnitID: msg.TargetUnitID, Timestamp: msg.Timestamp}
	case model.ActionResolved:
		return UndoEntry{Type: "ActionResolved", UnitID: msg.SourceUnitID, Timestamp: msg.Timestamp, Events: msg.Events}
	case model.EndTurnRequested:
		return UndoEntry{Type: "EndTurnRequested", Count: msg.UsableDiceCount}
	case model.EndTurnCanceled:
		return UndoEntry{Type: "EndTurnCanceled"}
	case model.ManaDieUsed:
		return UndoEntry{Type: "ManaDieUsed", UnitID: msg.UnitID, Timestamp: msg.Timestamp}
	case model.SpellSelected:
		return UndoEntry{Type: "SpellSelected", Spell: msg.Spell}
	case model.SpellDeselected:
		return UndoEntry{Type: "SpellDeselected"}
	case model.SpellCast:
		return UndoEntry{Type: "SpellCast", Spell: msg.Spell, TargetUnitID: msg.TargetUnitID, Timestamp: msg.Timestamp}
	default: // not logged: panics below
	}
	panic(fmt.Sprintf("undo: %T is not a logged Msg", msg))
}

// Msg rebuilds the Msg e was made from.
func (e UndoEntry) Msg() model.Msg {
	switch e.Type {
	case "DieLockToggled":
		return model.DieLockToggled{UnitID: e.UnitID}
	case "DieUnlocked":
		return model.DieUnlocked{UnitID: e.UnitID}
	case "UnlockAllDiceRequested":
		return model.UnlockAllDiceRequested{}
	case "AllDiceLocked":
		return model.AllDiceLocked{}
	case "DieSelected":
		return model.DieSelected{UnitID: e.UnitID}
	case "DieDeselected":
		return model.DieDeselected{}
	case "DiceActivated":
		return model.DiceActivated{SourceUnitID: e.UnitID, TargetUnitID: e.TargetUnitID, Timestamp: e.Timestamp}
	case "ActionResolved":
		return model.ActionResolved{SourceUnitID: e.UnitID, Timestamp: e.Timestamp, Events: e.Events}
	case "EndTurnRequested":
		return model.EndTurnRequested{UsableDiceCount: e.Count}
	case "EndTurnCanceled":
		return model.EndTurnCanceled{}
	case "ManaDieUsed":
		return model.ManaDieUsed{UnitID: e.UnitID, Timestamp: e.Timestamp}
	case "SpellSelected":
		return model.SpellSelected{Spell: e.Spell}
	case "SpellDeselected":
		return model.SpellDeselected{}
	case "SpellCast":
		return model.SpellCast{Spell: e.Spell, TargetUnitID: e.TargetUnitID, Timestamp: e.Timestamp}
	}
	panic("undo: unknown entry type " + e.Type)
}

// logUndo records msg, which Update has just accepted, when m is in the
// command phase. A handler calls it on its accepting return.
func (m Model) logUndo(msg model.Msg) Model {
	if m.Phase != model.PhaseCombat || m.Combat.DicePhase != model.DicePhasePlayerCommand {
		return m
	}
	e := undoEntryOf(msg)
	if ar, ok := msg.(model.ActionResolved); ok && ar.Timestamp > 0 && len(presentedEvents(ar.Events)) > 0 {
		e.Seq = m.Combat.NextActionSeq // a timed action was just scheduled (foldAction)
	}
	m.UndoLog = append(slices.Clip(m.UndoLog), e)
	return m
}

// startUndo makes the current combat undo's floor.
func (m Model) startUndo() Model {
	m.UndoBase = m.Combat
	m.UndoLog = nil
	m.HasUndo = true
	return m
}

// clearUndo drops the floor and the log when the command phase ends.
func (m Model) clearUndo() Model {
	m.UndoBase = model.CombatModel{}
	m.UndoLog = nil
	m.HasUndo = false
	return m
}

// undoable reports whether undo takes e back as one step: a die activation,
// a mana die used, or a spell cast (spec K).
func undoable(e UndoEntry) bool {
	switch e.Type {
	case "DiceActivated", "ManaDieUsed", "SpellCast":
		return true
	}
	return false
}

// UndoDepth is the number of activations undo can take back.
func UndoDepth(m Model) int {
	n := 0
	for _, e := range m.UndoLog {
		if undoable(e) {
			n++
		}
	}
	return n
}

func (m Model) handleUndoRequested(_ model.UndoRequested) (Model, model.Cmd) {
	if m.Phase != model.PhaseCombat {
		return m, nil
	}
	if m.Combat.Phase != model.CombatActive {
		return m, nil
	}
	if m.Combat.DicePhase != model.DicePhasePlayerCommand {
		return m, nil
	}
	last := -1
	for i, e := range m.UndoLog {
		if undoable(e) {
			last = i
		}
	}
	if !m.HasUndo || last < 0 {
		return m, nil
	}

	r := m
	r.Combat = m.UndoBase
	r.UndoLog = nil
	for _, e := range m.UndoLog[:last] {
		if e.Seq > 0 {
			// Replay hands the action the Seq it had: a later Seq may have
			// been presented after an earlier undo, and Seqs never repeat.
			r.Combat.NextActionSeq = e.Seq - 1
		}
		r, _ = r.Update(e.Msg())
	}
	// Seq stays unique across undo.
	r.Combat.NextActionSeq = m.Combat.NextActionSeq
	// Undo leaves nothing selected (Slice & Dice): the replay reselects the
	// unit or spell whose use it undid. The deselects go through Update so
	// they are logged and a later undo's replay reaches this same state.
	if r.Combat.SelectedUnitID != "" {
		r, _ = r.Update(model.DieDeselected{})
	}
	if r.Combat.SelectedSpell != "" {
		r, _ = r.Update(model.SpellDeselected{})
	}
	return r, nil
}
