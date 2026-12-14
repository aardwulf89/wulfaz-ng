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

// landInitial folds the monsters' commitment into m, in the preview, at ts,
// and the first-roll cantrips that follow it.
func landInitial(t *testing.T, m Model, ts int64) (Model, []model.CantripsFired) {
	t.Helper()
	m, cmd := m.Update(model.AITargetsComputed{Targets: map[string]string{"e1": "A"}, DefenseTargets: map[string]string{}, Timestamp: ts})
	return settleCmd(t, m, cmd)
}

// First-roll cantrips fire when the monsters have committed, with no input:
// Slice & Dice waits for none (Q5 hand check, oracle 2026-12-13).
func TestCantrip_InitialRoll(t *testing.T) {
	m := cantripModel(10, entity.KeywordCantrip)
	got, fired := landInitial(t, m, 1e9)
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
		t.Fatalf("history %d schedule %d, want 1 and 1", len(got.Combat.History), len(got.Combat.Schedule))
	}
	if got.Combat.DicePhase != model.DicePhasePreview {
		t.Errorf("DicePhase = %v, want the preview still", got.Combat.DicePhase)
	}
	if at := got.Combat.Schedule[0].PlayAt; at != 1e9 {
		t.Errorf("cantrip plays at %d, want 1e9 (the round's start)", at)
	}
	_, again := landInitial(t, m, 1e9)
	if !reflect.DeepEqual(again, fired) {
		t.Errorf("same seed, different cantrip: %+v vs %+v", again, fired)
	}
	t.Run("the preview's click fires nothing more", func(t *testing.T) {
		next, cmd := got.Update(model.PreviewDone{Timestamp: 2e9})
		if _, more := settleCmd(t, next, cmd); len(more) != 0 {
			t.Errorf("CantripsFired = %+v, want none", more)
		}
		if hpOf(next, "e1") != 9 {
			t.Errorf("e1 hp = %d, want 9", hpOf(next, "e1"))
		}
	})
}

// The round's start time reaches the monsters' commitment, so a first-roll
// cantrip plays as the round begins (Q5 hand check).
func TestRoundStart_CarriesTimestamp(t *testing.T) {
	const ts int64 = 7e9
	committed := func(t *testing.T, m Model, msg model.Msg) model.AITargetsComputed {
		t.Helper()
		r := NewRuntime(m)
		var got model.AITargetsComputed
		seen := false
		r.SetObserver(func(msg model.Msg) {
			if a, ok := msg.(model.AITargetsComputed); ok {
				got, seen = a, true
			}
		})
		r.dispatch(msg)
		if !seen {
			t.Fatal("no AITargetsComputed")
		}
		return got
	}
	t.Run("round end click", func(t *testing.T) {
		m := commandModel()
		m.Combat.DicePhase = model.DicePhaseRoundEnd
		if got := committed(t, m, model.RoundEndClicked{Timestamp: ts}); got.Timestamp != ts {
			t.Errorf("Timestamp = %d, want %d", got.Timestamp, ts)
		}
	})
	t.Run("fight card", func(t *testing.T) {
		m := itemModel()
		m.ChoiceType = model.ChoiceFight
		m.NextFight, m.HasNextFight = DrawNextFight(m.Content, 1, "z1", 2, 1, "")().(model.NextFightDrawn).Fight, true
		if got := committed(t, m, model.ChoiceSelected{Index: 0, Timestamp: ts}); got.Timestamp != ts {
			t.Errorf("Timestamp = %d, want %d", got.Timestamp, ts)
		}
	})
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
	got, fired := landInitial(t, m, 1)
	if len(fired) != 1 || len(fired[0].Results) != 2 || fired[0].Results[0].SourceUnitID != "A" {
		t.Fatalf("CantripsFired = %+v, want A then H", fired)
	}
	if hpOf(got, "e1") != 7 {
		t.Errorf("e1 hp = %d, want 7 (1, then H's pair 2)", hpOf(got, "e1"))
	}
}

func TestCantrip_SingleUseBlanks(t *testing.T) {
	got, _ := landInitial(t, cantripModel(10, entity.KeywordCantrip, entity.KeywordSingleUse), 1)
	if f, _ := resolve.CurrentPips(got.Combat, "A"); f.Type != entity.DieBlank {
		t.Errorf("A's face = %+v, want blank", f)
	}
}

func TestCantrip_GrowthFires(t *testing.T) {
	got, _ := landInitial(t, cantripModel(10, entity.KeywordCantrip, entity.KeywordGrowth), 1)
	if _, pips := resolve.CurrentPips(got.Combat, "A"); pips != 2 {
		t.Errorf("A's pips = %d, want 2", pips)
	}
}

// A cantrip on a side that can't be used, such as one of 0 pips, does not
// fire (oracle 2026-12-13).
func TestCantrip_ZeroPipsDoesNotFire(t *testing.T) {
	m := cantripModel(10, entity.KeywordCantrip)
	rd := m.Combat.RolledDice["A"]
	rd.Faces = []entity.DieFace{{Type: entity.DieDamage, Value: 0, Keywords: []entity.Keyword{entity.KeywordCantrip}}}
	m.Combat.RolledDice["A"] = rd
	got, fired := landInitial(t, m, 1)
	for _, f := range fired {
		if len(f.Results) != 0 {
			t.Errorf("CantripsFired = %+v, want no result", fired)
		}
	}
	if len(got.Combat.Schedule) != 0 || len(got.Combat.History) != 0 {
		t.Errorf("schedule %d history %d, want nothing played or recorded", len(got.Combat.Schedule), len(got.Combat.History))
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
	afterCantrip, _ := landInitial(t, cantripModel(10, entity.KeywordCantrip), 1)
	afterCantrip, _ = afterCantrip.Update(model.PreviewDone{Timestamp: 2})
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
	m, cmd := cantripModel(1, entity.KeywordCantrip).Update(model.AITargetsComputed{Timestamp: 1})
	if cmd == nil {
		t.Fatal("no Cmd after the monsters commit")
	}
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
