package tea

import (
	"fmt"
	"reflect"
	"strings"

	"wulfaz/internal/model"
)

// Category sorts actions for automated players (spec J). It is set here,
// where the action is listed, never by the player.
type Category int

const (
	// CategoryPlay affects the run.
	CategoryPlay Category = iota
	// CategoryMeta is pausing, settings, abandoning, returning to the title.
	CategoryMeta
)

// ActionKey identifies an action by its Input Msg's type name and
// parameters. Callers build keys with KeyFor to select a listed action.
type ActionKey struct {
	Type         string        // the Input Msg's type name, e.g. "DieSelected"
	Unit, Target string        // UnitID / SourceUnitID, TargetUnitID
	Index, Delta int           // ChoiceSelected.Index; PauseMenuNavigated/SettingValueCycled.Delta
	Loc          model.ItemLoc // ItemDragStarted.From / ItemDropped.To
}

// KeyFor returns k with Type set to T's type name.
func KeyFor[T model.Msg](k ActionKey) ActionKey {
	k.Type = reflect.TypeFor[T]().Name()
	return k
}

// Action is a legal player input. Only Actions creates one, so the runtime
// can take player input only from the list.
type Action struct {
	msg model.Msg
	key ActionKey
	cat Category
}

func (a Action) Msg() model.Msg     { return a.msg }
func (a Action) Key() ActionKey     { return a.key }
func (a Action) Category() Category { return a.cat }

// Label is a stable, readable name for traces, e.g. "DiceActivated A>e1".
func (a Action) Label() string {
	k := a.key
	parts := []string{k.Type}
	switch {
	case k.Unit != "" && k.Target != "":
		parts = append(parts, k.Unit+">"+k.Target)
	case k.Unit != "":
		parts = append(parts, k.Unit)
	}
	switch k.Type {
	case "ChoiceSelected":
		parts = append(parts, fmt.Sprint(k.Index))
	case "PauseMenuNavigated", "SettingValueCycled":
		parts = append(parts, fmt.Sprintf("%+d", k.Delta))
	case "ItemDragStarted", "ItemDropped":
		parts = append(parts, locLabel(k.Loc))
	}
	return strings.Join(parts, " ")
}

func locLabel(l model.ItemLoc) string {
	switch l.Kind {
	case model.ItemLocSlot:
		return fmt.Sprintf("slot:%s/%d", l.UnitID, l.Slot)
	case model.ItemLocBag:
		return fmt.Sprintf("bag:%d", l.BagIndex)
	}
	return "none"
}

// KeyOf derives an Input Msg's key; timestamps are not part of it.
func KeyOf(msg model.Msg) ActionKey {
	k := ActionKey{Type: reflect.TypeOf(msg).Name()}
	switch m := msg.(type) {
	case model.DieLockToggled:
		k.Unit = m.UnitID
	case model.DieUnlocked:
		k.Unit = m.UnitID
	case model.DieSelected:
		k.Unit = m.UnitID
	case model.DiceActivated:
		k.Unit, k.Target = m.SourceUnitID, m.TargetUnitID
	case model.ChoiceSelected:
		k.Index = m.Index
	case model.PauseMenuNavigated:
		k.Delta = m.Delta
	case model.SettingValueCycled:
		k.Delta = m.Delta
	case model.ItemDragStarted:
		k.Loc = m.From
	case model.ItemDropped:
		k.Loc = m.To
	}
	return k
}

// Accepts reports whether Update acts on msg: the model changes or a Cmd
// is returned. A guard's rejection is `return m, nil`.
func Accepts(m Model, msg model.Msg) bool {
	got, cmd := m.Update(msg)
	return cmd != nil || !reflect.DeepEqual(got, m)
}

// Actions lists every player input Update accepts in m, in a fixed order.
// now stamps the Msgs that carry a timestamp. Legality is Update's alone:
// this only enumerates candidates per phase.
func Actions(m Model, now int64) []Action {
	var out []Action
	for _, c := range candidates(m, now) {
		if Accepts(m, c.msg) {
			out = append(out, Action{msg: c.msg, key: KeyOf(c.msg), cat: c.cat})
		}
	}
	return out
}

type candidate struct {
	msg model.Msg
	cat Category
}

func candidates(m Model, now int64) []candidate {
	var out []candidate
	play := func(msg model.Msg) { out = append(out, candidate{msg, CategoryPlay}) }
	meta := func(msg model.Msg) { out = append(out, candidate{msg, CategoryMeta}) }

	switch m.Phase {
	case model.PhaseMenu:
	case model.PhaseRunEnded:
		meta(model.TitleReturned{})
	case model.PhaseInterCombat:
		for i := range 3 {
			play(model.ChoiceSelected{Index: i})
		}
		for _, loc := range itemLocs(m, len(m.Bag)) {
			play(model.ItemDragStarted{From: loc})
		}
		for _, loc := range itemLocs(m, len(m.Bag)+1) {
			play(model.ItemDropped{To: loc})
		}
		play(model.ItemDropped{To: model.ItemLoc{Kind: model.ItemLocNone}})
		play(model.ItemDragCancelled{})
		meta(model.RunAbandoned{})
	case model.PhaseCombat:
		c := m.Combat
		switch c.Phase {
		case model.CombatActive:
			play(model.PreviewDone{})
			play(model.ExecutionAdvanceClicked{Timestamp: now})
			play(model.RoundEndClicked{})
			play(model.EndTurnConfirmed{})
			play(model.EndTurnCanceled{})
			play(model.AllDiceLocked{})
			play(model.EndTurnRequested{UsableDiceCount: CountUsablePlayerDice(c)})
			play(model.RerollClicked{})
			play(model.UndoRequested{})
			play(model.UnlockAllDiceRequested{})
			play(model.DieDeselected{})
			for _, u := range c.PlayerUnits {
				play(model.DieLockToggled{UnitID: u.ID})
				play(model.DieUnlocked{UnitID: u.ID})
				play(model.DieSelected{UnitID: u.ID})
			}
			if c.SelectedUnitID != "" {
				for _, u := range getAllUnits(c) {
					play(model.DiceActivated{SourceUnitID: c.SelectedUnitID, TargetUnitID: u.ID, Timestamp: now})
				}
			}
			meta(model.PlayerPaused{})
		case model.CombatPaused:
			meta(model.PlayerResumed{})
			meta(model.PauseMenuNavigated{Delta: -1})
			meta(model.PauseMenuNavigated{Delta: 1})
			meta(model.SettingValueCycled{Delta: -1})
			meta(model.SettingValueCycled{Delta: 1})
			meta(model.RunAbandoned{})
		}
	}
	return out
}

// itemLocs lists every unit slot (roster order), then bag cells 0..bagCells-1.
func itemLocs(m Model, bagCells int) []model.ItemLoc {
	var out []model.ItemLoc
	for _, u := range m.PlayerRoster {
		if _, ok := m.Equipped[u.ID]; !ok {
			continue
		}
		for s := range 2 {
			out = append(out, model.ItemLoc{Kind: model.ItemLocSlot, UnitID: u.ID, Slot: s})
		}
	}
	for i := range bagCells {
		out = append(out, model.ItemLoc{Kind: model.ItemLocBag, BagIndex: i})
	}
	return out
}
