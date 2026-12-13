package tea

import (
	"reflect"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// cantripModel is commandModel in the preview, every die locked, with A's
// face 1-pip damage with keywords ks and e1 at hp.
func cantripModel(hp int, ks ...entity.Keyword) Model {
	m := commandModel()
	m.Combat.DicePhase = model.DicePhasePreview
	setLocked(&m, "A", true)
	setLocked(&m, "H", true)
	rd := m.Combat.RolledDice["A"]
	rd.Faces = []entity.DieFace{{Type: entity.DieDamage, Value: 1, Keywords: ks}}
	m.Combat.RolledDice["A"] = rd
	setHP(&m, "e1", hp)
	return m
}

// setHP sets unit id's health without aliasing the fixture's slices.
func setHP(m *Model, id string, hp int) {
	for _, units := range []*[]entity.Unit{&m.Combat.PlayerUnits, &m.Combat.EnemyUnits} {
		*units = append([]entity.Unit(nil), *units...)
		for i, u := range *units {
			if u.ID == id {
				u.Attributes = core.CopyAttributes(u.Attributes)
				a := u.Attributes["health"]
				a.Base = hp
				u.Attributes["health"] = a
				(*units)[i] = u
			}
		}
	}
}

// settleCmd runs cmd and folds its Msg, repeating while the Msg is a
// CantripsFired, and returns the Model and the CantripsFired seen.
func settleCmd(t *testing.T, m Model, cmd model.Cmd) (Model, []model.CantripsFired) {
	t.Helper()
	var fired []model.CantripsFired
	for cmd != nil {
		msg := cmd()
		cf, ok := msg.(model.CantripsFired)
		if !ok {
			break
		}
		fired = append(fired, cf)
		m, cmd = m.Update(cf)
	}
	return m, fired
}

func TestCantrip_InitialRoll(t *testing.T) {
	m, cmd := cantripModel(10, entity.KeywordCantrip).Update(model.PreviewDone{Timestamp: 1e9})
	got, fired := settleCmd(t, m, cmd)
	if len(fired) != 1 || !fired[0].Initial || len(fired[0].Results) != 1 {
		t.Fatalf("CantripsFired = %+v, want one initial result", fired)
	}
	if hpOf(got, "e1") != 9 {
		t.Errorf("e1 hp = %d, want 9", hpOf(got, "e1"))
	}
	if got.Combat.RolledDice["A"].Fired || got.Combat.ActivatedDice["A"] {
		t.Error("cantrip used the die")
	}
	if len(got.Combat.History) != 1 || len(got.Combat.Schedule) != 1 {
		t.Errorf("history %d schedule %d, want 1 and 1", len(got.Combat.History), len(got.Combat.Schedule))
	}
	_, again := settleCmd(t, m, cmd)
	if !reflect.DeepEqual(again, fired) {
		t.Errorf("same seed, different cantrip: %+v vs %+v", again, fired)
	}
}

func TestCantrip_NoneOnAPlainRoll(t *testing.T) {
	m, cmd := cantripModel(10).Update(model.PreviewDone{Timestamp: 1})
	if _, fired := settleCmd(t, m, cmd); len(fired) != 0 {
		t.Errorf("CantripsFired = %+v, want none", fired)
	}
}

func TestCantrip_Reroll(t *testing.T) {
	m := commandModel()
	rd := m.Combat.RolledDice["A"]
	rd.Faces = []entity.DieFace{{Type: entity.DieDamage, Value: 3}, {Type: entity.DieDamage, Value: 1, Keywords: []entity.Keyword{entity.KeywordCantrip}}}
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	m.Combat.RolledDice["A"] = rd
	got, cmd := m.Update(model.RerollRequested{Results: map[string]int{"A": 1}, Timestamp: 1})
	got, fired := settleCmd(t, got, cmd)
	if len(fired) != 1 || fired[0].Initial || hpOf(got, "e1") != 9 {
		t.Errorf("fired %+v e1 %d, want one reroll cantrip and e1 at 9", fired, hpOf(got, "e1"))
	}
	t.Run("a locked cantrip die does not re-fire", func(t *testing.T) {
		m := got
		setLocked(&m, "A", true)
		next, cmd := m.Update(model.RerollRequested{Results: map[string]int{"H": 0}, Timestamp: 2})
		if _, fired := settleCmd(t, next, cmd); len(fired) != 0 {
			t.Errorf("CantripsFired = %+v, want none", fired)
		}
	})
}

func TestCantrip_Order(t *testing.T) {
	m := cantripModel(10, entity.KeywordCantrip)
	rd := m.Combat.RolledDice["H"]
	rd.Faces = []entity.DieFace{{Type: entity.DieDamage, Value: 1, Keywords: []entity.Keyword{entity.KeywordCantrip, entity.KeywordPair}}}
	m.Combat.RolledDice["H"] = rd
	got, cmd := m.Update(model.PreviewDone{Timestamp: 1})
	got, fired := settleCmd(t, got, cmd)
	if len(fired) != 1 || len(fired[0].Results) != 2 || fired[0].Results[0].SourceUnitID != "A" {
		t.Fatalf("CantripsFired = %+v, want A then H", fired)
	}
	if hpOf(got, "e1") != 7 {
		t.Errorf("e1 hp = %d, want 7 (1, then H's pair 2)", hpOf(got, "e1"))
	}
}

func TestCantrip_SingleUseBlanks(t *testing.T) {
	m, cmd := cantripModel(10, entity.KeywordCantrip, entity.KeywordSingleUse).Update(model.PreviewDone{Timestamp: 1})
	got, _ := settleCmd(t, m, cmd)
	if f, _ := resolve.CurrentPips(got.Combat, "A"); f.Type != entity.DieBlank {
		t.Errorf("A's face = %+v, want blank", f)
	}
}

func TestCantrip_GrowthFires(t *testing.T) {
	m, cmd := cantripModel(10, entity.KeywordCantrip, entity.KeywordGrowth).Update(model.PreviewDone{Timestamp: 1})
	got, _ := settleCmd(t, m, cmd)
	if _, pips := resolve.CurrentPips(got.Combat, "A"); pips != 2 {
		t.Errorf("A's pips = %d, want 2", pips)
	}
}

func TestFireCantrips_NoTarget(t *testing.T) {
	m := cantripModel(0, entity.KeywordCantrip)
	msg := FireCantrips(m.Combat, []string{"A"}, 1, 1, true)().(model.CantripsFired)
	if len(msg.Results) != 0 {
		t.Errorf("Results = %+v, want none", msg.Results)
	}
}

func TestCantrip_NotUndoable(t *testing.T) {
	m, cmd := cantripModel(10, entity.KeywordCantrip).Update(model.PreviewDone{Timestamp: 1})
	afterCantrip, _ := settleCmd(t, m, cmd)
	used := useDie(t, afterCantrip, "H", "A")
	undone, _ := used.Update(model.UndoRequested{})
	if hpOf(undone, "e1") != 9 || len(undone.Combat.History) != 1 || undone.Combat.RolledDice["H"].Fired {
		t.Errorf("undo: e1 %d history %d H fired %v, want 9, 1, false", hpOf(undone, "e1"), len(undone.Combat.History), undone.Combat.RolledDice["H"].Fired)
	}
	again, _ := undone.Update(model.UndoRequested{})
	if hpOf(again, "e1") != 9 || len(again.Combat.History) != 1 {
		t.Errorf("second undo removed the cantrip: e1 %d history %d", hpOf(again, "e1"), len(again.Combat.History))
	}
}

func TestCantrip_WinsFight(t *testing.T) {
	m, cmd := cantripModel(1, entity.KeywordCantrip).Update(model.PreviewDone{Timestamp: 1})
	cf, ok := cmd().(model.CantripsFired)
	if !ok {
		t.Fatal("no CantripsFired")
	}
	_, end := m.Update(cf)
	if end == nil {
		t.Fatal("no Cmd after a winning cantrip")
	}
	if ce, ok := end().(model.CombatEnded); !ok || ce.Victor != model.VictorPlayer {
		t.Errorf("Msg = %+v, want CombatEnded for the player", end())
	}
}
