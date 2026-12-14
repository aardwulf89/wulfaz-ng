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
	Index, Delta int           // ChoiceSelected.Index; MenuNavigated/SettingValueCycled.Delta
	Loc          model.ItemLoc // ItemDragStarted.From / ItemDropped.To
	Spell        string        // SpellSelected.Spell / SpellCast.Spell
	Zone         string        // ZoneSelected.ZoneID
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
	// next and cmd are what Update returned for msg when Actions listed it
	// (J1.13d): Runtime.Do installs next and runs cmd instead of calling
	// Update again.
	next Model
	cmd  model.Cmd
}

func (a Action) Msg() model.Msg { return a.msg }

// Next is the Model Update returns for the action's Msg, before its Cmd runs.
func (a Action) Next() Model        { return a.next }
func (a Action) Key() ActionKey     { return a.key }
func (a Action) Category() Category { return a.cat }

// Label is a stable, readable name for traces, e.g. "DiceActivated A>e1".
func (a Action) Label() string {
	k := a.key
	parts := []string{k.Type}
	switch {
	case k.Spell != "" && k.Target != "":
		parts = append(parts, k.Spell+">"+k.Target)
	case k.Spell != "":
		parts = append(parts, k.Spell)
	case k.Unit != "" && k.Target != "":
		parts = append(parts, k.Unit+">"+k.Target)
	case k.Unit != "":
		parts = append(parts, k.Unit)
	case k.Zone != "":
		parts = append(parts, k.Zone)
	}
	switch k.Type {
	case "ChoiceSelected":
		parts = append(parts, fmt.Sprint(k.Index))
	case "MenuNavigated", "SettingValueCycled":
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
	case model.ManaDieUsed:
		k.Unit = m.UnitID
	case model.SpellSelected:
		k.Spell = m.Spell
	case model.SpellCast:
		k.Spell, k.Target = m.Spell, m.TargetUnitID
	case model.DiceActivated:
		k.Unit, k.Target = m.SourceUnitID, m.TargetUnitID
	case model.ChoiceSelected:
		k.Index = m.Index
	case model.MenuNavigated:
		k.Delta = m.Delta
	case model.SettingValueCycled:
		k.Delta = m.Delta
	case model.ItemDragStarted:
		k.Loc = m.From
	case model.ItemDropped:
		k.Loc = m.To
	case model.ZoneSelected:
		k.Zone = m.ZoneID
	default: // the type name alone keys the action
	}
	return k
}

// Accepts reports whether Update acts on msg: the model changes or a Cmd
// is returned. A guard's rejection is `return m, nil`.
func Accepts(m Model, msg model.Msg) bool {
	_, _, ok := accept(m, msg)
	return ok
}

func accept(m Model, msg model.Msg) (Model, model.Cmd, bool) {
	got, cmd := m.Update(msg)
	return got, cmd, cmd != nil || changed(got, m)
}

// changed reports !reflect.DeepEqual(a, b) for an Update result a and its
// input b, cheaply when nothing changed: a rejecting handler returns its
// receiver, so every slice and map header is the one it was given. A header
// that is the same shares its memory, and P4 means nothing wrote it in
// place; only a field whose header differs is compared deeply.
func changed(a, b Model) bool {
	return fieldsDiffer(reflect.ValueOf(a), reflect.ValueOf(b))
}

func fieldsDiffer(a, b reflect.Value) bool {
	for i := range a.NumField() {
		x, y := a.Field(i), b.Field(i)
		switch x.Kind() {
		case reflect.Slice:
			if x.Len() == y.Len() && x.IsNil() == y.IsNil() && (x.Len() == 0 || x.Pointer() == y.Pointer()) {
				continue
			}
		case reflect.Map:
			if x.Pointer() == y.Pointer() {
				continue
			}
		case reflect.Struct:
			if fieldsDiffer(x, y) {
				return true
			}
			continue
		}
		if !reflect.DeepEqual(x.Interface(), y.Interface()) {
			return true
		}
	}
	return false
}

// Actions lists every player input Update accepts in m, in a fixed order.
// now stamps the Msgs that carry a timestamp. Legality is Update's alone:
// this only enumerates candidates per phase.
func Actions(m Model, now int64) []Action {
	return ActionsWhere(m, now, nil)
}

// ActionsWhere is Actions limited to the keys keep allows (nil keeps all).
// It drops candidates before probing them: each probe runs Update, so a
// caller that wants one kind of action skips the cost of the rest (J1.13g:
// the bot's look-ahead spent 901MB of a run's 2.3GB listing actions it
// threw away).
func ActionsWhere(m Model, now int64, keep func(ActionKey) bool) []Action {
	var out []Action
	for _, c := range candidates(m, now) {
		if keep != nil && !keep(KeyOf(c.msg)) {
			continue
		}
		if next, cmd, ok := accept(m, c.msg); ok {
			out = append(out, Action{msg: c.msg, key: KeyOf(c.msg), cat: c.cat, next: next, cmd: cmd})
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

	switch {
	case m.Menu.Confirm != model.ConfirmNone:
		meta(model.ConfirmCanceled{})
		meta(model.ExpeditionAbandoned{})
		meta(model.CampaignLeft{})
		return out
	case m.Menu.Open:
		meta(model.MenuClosed{})
		meta(model.MenuNavigated{Delta: -1})
		meta(model.MenuNavigated{Delta: 1})
		meta(model.SettingValueCycled{Delta: -1})
		meta(model.SettingValueCycled{Delta: 1})
		meta(model.CampaignLeft{})
		meta(model.QuitUnsavedRequested{})
		meta(model.ExitUnsavedRequested{})
		meta(model.AbandonRequested{})
		return out
	}

	switch m.Phase {
	case model.PhaseMenu:
		meta(model.MenuOpened{})
		meta(model.NewCampaignRequested{})
	case model.PhaseCampaignWon:
		meta(model.TitleReturned{})
		meta(model.MenuOpened{})
	case model.PhaseExpeditionEnded:
		play(model.ResultsClosed{})
		meta(model.MenuOpened{})
	case model.PhaseHub:
		for _, z := range m.Content.Route.HubOrder() {
			play(model.ZoneSelected{ZoneID: z.ID})
		}
		out = append(out, itemCandidates(m)...)
		meta(model.MenuOpened{})
	case model.PhaseInterCombat:
		for i := range 3 {
			play(model.ChoiceSelected{Index: i, Timestamp: now})
		}
		out = append(out, itemCandidates(m)...)
		meta(model.MenuOpened{})
	case model.PhaseCombat:
		c := m.Combat
		switch c.Phase {
		case model.CombatActive:
			play(model.PreviewDone{Timestamp: now})
			play(model.ExecutionAdvanceClicked{Timestamp: now})
			play(model.RoundEndClicked{Timestamp: now})
			play(model.EndTurnConfirmed{})
			play(model.EndTurnCanceled{})
			play(model.AllDiceLocked{})
			play(model.EndTurnRequested{UsableDiceCount: CountUsablePlayerDice(c)})
			play(model.RerollClicked{Timestamp: now})
			play(model.UndoRequested{})
			play(model.UnlockAllDiceRequested{})
			play(model.DieDeselected{})
			for _, u := range c.PlayerUnits {
				play(model.DieLockToggled{UnitID: u.ID})
				play(model.DieUnlocked{UnitID: u.ID})
				play(model.DieSelected{UnitID: u.ID})
				play(model.ManaDieUsed{UnitID: u.ID, Timestamp: now})
			}
			play(model.SpellSelected{Spell: model.SpellBurst})
			play(model.SpellDeselected{})
			if c.SelectedSpell != "" {
				for _, u := range getAllUnits(c) {
					play(model.SpellCast{Spell: c.SelectedSpell, TargetUnitID: u.ID, Timestamp: now})
				}
			}
			if c.SelectedUnitID != "" {
				for _, u := range getAllUnits(c) {
					play(model.DiceActivated{SourceUnitID: c.SelectedUnitID, TargetUnitID: u.ID, Timestamp: now})
				}
			}
			meta(model.MenuOpened{})
		case model.CombatSetup, model.CombatResolved:
			// No actions listed: the player can't act in these phases.
		}
	}
	return out
}

// itemCandidates lists the item-drag inputs: starts, drops and the cancel.
func itemCandidates(m Model) []candidate {
	var out []candidate
	play := func(msg model.Msg) { out = append(out, candidate{msg, CategoryPlay}) }
	for _, loc := range itemLocs(m, len(m.Bag)) {
		play(model.ItemDragStarted{From: loc})
	}
	for _, loc := range itemLocs(m, len(m.Bag)+1) {
		play(model.ItemDropped{To: loc})
	}
	play(model.ItemDropped{To: model.ItemLoc{Kind: model.ItemLocNone}})
	play(model.ItemDragCancelled{})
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
