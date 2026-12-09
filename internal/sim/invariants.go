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

// checkModel checks the rules that read one model: it serializes and
// round-trips (serialize), and every unit's HP is within [0, max] (hp-bounds).
func checkModel(m tea.Model) []Violation {
	var vs []Violation
	if detail := roundTrip(stripContent(m)); detail != "" {
		vs = append(vs, Violation{Rule: "serialize", Detail: detail})
	}
	for _, group := range [][]entity.Unit{m.PlayerRoster, m.Combat.PlayerUnits, m.Combat.EnemyUnits} {
		for _, u := range group {
			hp, okH := u.Attributes["health"]
			max, okM := u.Attributes["max_health"]
			if okH && okM && (hp.Base < 0 || hp.Base > max.Base) {
				vs = append(vs, Violation{Rule: "hp-bounds", Detail: fmt.Sprintf("%s health %d of max %d", u.ID, hp.Base, max.Base)})
			}
		}
	}
	return vs
}

// stripContent drops the content snapshot, which RunStarted sets once and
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
	if err := json.Unmarshal(b, &back); err != nil {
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
// RunStarted).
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

// leaked reports whether the title after a run differs from a fresh one.
func leaked(title, fresh tea.Model) []string {
	return ChangedFields(fresh, title)
}
