package sim

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

// Violation is a broken rule at a step.
type Violation struct {
	Seed   int64
	Step   int
	Action string
	Rule   string
	Detail string
}

// Replay is the command that replays the run to this violation's step.
func (v Violation) Replay() string {
	return fmt.Sprintf("go run ./cmd/sim -replay %d -until %d -dump", v.Seed, v.Step)
}

// checkModel checks the data rule every step: no unit's HP is above its max
// (hp-bounds). HP below 0 is a dead unit's (spec Q: hp has no floor), and a
// living unit has HP above 0 by definition.
func checkModel(m tea.Model) []Violation {
	var vs []Violation
	for _, group := range [][]entity.Unit{m.PlayerRoster, m.Combat.PlayerUnits, m.Combat.EnemyUnits} {
		for _, u := range group {
			hp, okH := u.Attributes["health"]
			top, okM := u.Attributes["max_health"]
			if okH && okM && hp.Base > top.Base {
				vs = append(vs, Violation{Rule: "hp-bounds", Detail: fmt.Sprintf("%s health %d of max %d", u.ID, hp.Base, top.Base)})
			}
		}
	}
	c := m.Combat
	// The player's turn, where mana may pass the stored cap, starts at the
	// preview: the first roll's cantrips land there (Q5).
	inTurn := c.DicePhase == model.DicePhasePreview || c.DicePhase == model.DicePhasePlayerCommand
	if c.Mana < 0 || (c.Mana > model.MaxStoredMana && !inTurn) {
		vs = append(vs, Violation{Rule: "mana-bounds", Detail: fmt.Sprintf("mana %d in dice phase %d", c.Mana, c.DicePhase)})
	}
	if c.SelectedSpell != "" && c.SelectedUnitID != "" {
		vs = append(vs, Violation{Rule: "spell-and-die", Detail: fmt.Sprintf("spell %s and die %s both selected", c.SelectedSpell, c.SelectedUnitID)})
	}
	return vs
}

// checkSerialize checks the Model's types hold nothing JSON can't carry and
// that m round-trips through the save (serialize). Run calls it at the run's
// start and end; the types are fixed, so each step runs only the save
// round trip, checkResumable.
func checkSerialize(m tea.Model) []Violation {
	var vs []Violation
	for _, path := range unserializable(reflect.TypeOf(m)) {
		vs = append(vs, Violation{Rule: "serialize", Detail: "Model." + path + " is not data"})
	}
	if detail := saveRoundTrip(m); detail != "" {
		vs = append(vs, Violation{Rule: "serialize", Detail: detail})
	}
	return vs
}

// checkResumable reports a serialize violation when m does not survive the
// save round trip: the game could not resume this state exactly.
func checkResumable(m tea.Model) []Violation {
	if detail := saveRoundTrip(m); detail != "" {
		return []Violation{{Rule: "serialize", Detail: detail}}
	}
	return nil
}

// saveRoundTrip saves m with the game's save codec, loads it back against
// m's content and saves it again: "" when the two saves are the same bytes,
// so the state can be resumed exactly; else what went wrong.
func saveRoundTrip(m tea.Model) string {
	data, err := m.EncodeSave()
	if err != nil {
		return "save: " + err.Error()
	}
	back, err := tea.DecodeSave(data, m.Content)
	if err != nil {
		return "load: " + err.Error()
	}
	again, err := back.EncodeSave()
	if err != nil {
		return "re-save: " + err.Error()
	}
	if !bytes.Equal(data, again) {
		return "save round trip changed the bytes"
	}
	return ""
}

// unserializable lists the field paths under t whose types are funcs,
// channels, pointers or sync types (CLAUDE.md: Model holds only data).
// Interfaces pass: content params are map[string]any of plain values, and
// the round trip checks what they hold.
func unserializable(t reflect.Type) []string {
	var out []string
	var walk func(t reflect.Type, path string, seen map[reflect.Type]bool)
	walk = func(t reflect.Type, path string, seen map[reflect.Type]bool) {
		switch t.Kind() {
		case reflect.Func, reflect.Chan, reflect.Pointer, reflect.UnsafePointer:
			out = append(out, path)
			return
		}
		if t.PkgPath() == "sync" || t.PkgPath() == "sync/atomic" {
			out = append(out, path)
			return
		}
		switch t.Kind() {
		case reflect.Slice, reflect.Array:
			walk(t.Elem(), path, seen)
		case reflect.Map:
			walk(t.Key(), path, seen)
			walk(t.Elem(), path, seen)
		case reflect.Struct:
			if seen[t] {
				return
			}
			seen[t] = true
			defer delete(seen, t)
			for f := range t.Fields() {
				p := f.Name
				if path != "" {
					p = path + "." + f.Name
				}
				walk(f.Type, p, seen)
			}
		}
	}
	walk(t, "", map[reflect.Type]bool{})
	return out
}

// stripContent drops the content snapshot, which CampaignStarted sets once and
// nothing changes: the per-step checks skip it (Run checks it once per run),
// since it is most of the model's bytes.
func stripContent(m tea.Model) tea.Model {
	m.Content = template.Content{}
	return m
}

// roundTrip returns why m fails to marshal, unmarshal and marshal to the
// same bytes, or "".
func roundTrip[T any](m T) string {
	b, err := json.Marshal(m)
	if err != nil {
		return "marshal: " + err.Error()
	}
	var back T
	if err = json.Unmarshal(b, &back); err != nil {
		return "unmarshal: " + err.Error()
	}
	b2, err := json.Marshal(back)
	if err != nil {
		return "re-marshal: " + err.Error()
	}
	if !bytes.Equal(b, b2) {
		return "round trip changed the bytes"
	}
	return ""
}

// checkUnchanged reports a mutation when m no longer marshals to before.
func checkUnchanged(before []byte, m tea.Model) (Violation, bool) {
	after, err := json.Marshal(stripContent(m))
	if err != nil || !bytes.Equal(before, after) {
		return Violation{Rule: "mutation", Detail: "Update changed its input model"}, true
	}
	return Violation{}, false
}

// checkMsg checks Update on pre with msg: twice gives equal models and equal
// Cmd results (determinism), and pre is unchanged after (mutation).
func checkMsg(pre tea.Model, msg model.Msg) []Violation {
	before, err := json.Marshal(stripContent(pre))
	if err != nil {
		return []Violation{{Rule: "serialize", Detail: "marshal: " + err.Error()}}
	}
	name := reflect.TypeOf(msg).Name()
	var vs []Violation
	m1, c1 := pre.Update(msg)
	m2, c2 := pre.Update(msg)
	if !reflect.DeepEqual(m1, m2) {
		vs = append(vs, Violation{Rule: "determinism", Detail: name + ": Update twice gave different models"})
	}
	switch {
	case (c1 == nil) != (c2 == nil):
		vs = append(vs, Violation{Rule: "determinism", Detail: name + ": Update twice gave a Cmd once"})
	case c1 != nil && !reflect.DeepEqual(c1(), c2()):
		vs = append(vs, Violation{Rule: "determinism", Detail: name + ": Cmds gave different Msgs"})
	}
	if v, ok := checkUnchanged(before, pre); ok {
		v.Detail = name + ": " + v.Detail
		vs = append(vs, v)
	}
	return vs
}

// checkContent checks the content snapshot once per run: it round-trips
// (serialize) and no step changed it (mutation; start is its bytes at
// CampaignStarted).
func checkContent(start []byte, c template.Content) []Violation {
	var vs []Violation
	if detail := roundTrip(c); detail != "" {
		vs = append(vs, Violation{Rule: "serialize", Detail: "content: " + detail})
	}
	if now, err := json.Marshal(c); err != nil || !bytes.Equal(start, now) {
		vs = append(vs, Violation{Rule: "mutation", Detail: "the content snapshot changed during the run"})
	}
	return vs
}

// leaked lists the fields where the title after a run differs from a fresh
// one. Settings are the player's preferences and outlive a run by design
// (chaos runs change them), so the fresh model takes the title's.
func leaked(title, fresh tea.Model) []string {
	fresh.Settings = title.Settings
	return ChangedFields(fresh, title)
}
