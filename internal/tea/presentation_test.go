package tea

import (
	"encoding/json"
	"reflect"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// scheduleTestModel builds a combat in player command with damage-die player
// units A and B, damage-die enemies e1 (HP 10, shields 2) and e2 (HP 10), both
// targeting A, and a base undo snapshot.
func scheduleTestModel() Model {
	dmg := func() entity.RolledDie {
		return entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0}
	}
	unit := func(id string, pos, shields int) entity.Unit {
		attrs := map[string]core.Attribute{"health": {Name: "health", Base: 10}}
		if shields > 0 {
			attrs["shields"] = core.Attribute{Name: "shields", Base: shields}
		}
		return entity.Unit{ID: id, Position: pos, Attributes: attrs}
	}
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:               model.CombatActive,
			DicePhase:           model.DicePhasePlayerCommand,
			RerollsRemaining:    2,
			PlayerUnits:         []entity.Unit{unit("A", 0, 0), unit("B", 1, 0), unit("C", 2, 0)},
			EnemyUnits:          []entity.Unit{unit("e1", 0, 2), unit("e2", 1, 0)},
			EnemyTargets:        map[string]string{"e1": "A", "e2": "A"},
			EnemyDefenseTargets: map[string]string{},
			RolledDice: map[string]entity.RolledDie{
				"A": dmg(), "B": dmg(), "C": dmg(), "e1": dmg(), "e2": dmg(),
			},
			ActivatedDice: map[string]bool{},
			PlayerTargets: map[string]string{},
		},
	}
	m = m.startUndo()
	return m
}

// scheduleActivate drives a real DiceActivated -> Cmd -> ActionResolved round trip.
func scheduleActivate(t *testing.T, m Model, src, tgt string, ts int64) Model {
	t.Helper()
	m.Combat.SelectedUnitID = src
	m, cmd := m.Update(model.DiceActivated{SourceUnitID: src, TargetUnitID: tgt, Timestamp: ts})
	if cmd == nil {
		t.Fatalf("activation %s->%s produced no cmd", src, tgt)
	}
	m, _ = m.Update(cmd())
	return m
}

func scheduleDamageMsg(src, tgt string, ts int64) model.ActionResolved {
	return model.ActionResolved{
		SourceUnitID: src,
		Events: []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: tgt, Value: 3, ShieldAbsorbed: 2},
		},
		Timestamp: ts,
	}
}

func TestSchedule_LogLinesAtImpact(t *testing.T) {
	m := scheduleTestModel()
	m, _ = m.Update(scheduleDamageMsg("A", "e1", 1e9))
	log := m.Combat.Log
	if len(log) == 0 {
		t.Fatal("expected log lines")
	}
	if got, want := log[len(log)-1].ShowAt, m.Combat.Schedule[0].Impact(); got != want {
		t.Errorf("last log ShowAt = %d, want %d", got, want)
	}
}

func TestSchedule_IdleStart(t *testing.T) {
	m := scheduleTestModel()
	msg := scheduleDamageMsg("A", "e1", 1e9)
	m, _ = m.Update(msg)

	if len(m.Combat.Schedule) != 1 {
		t.Fatalf("len(Schedule) = %d, want 1", len(m.Combat.Schedule))
	}
	e := m.Combat.Schedule[0]
	if e.PlayAt != 1e9 {
		t.Errorf("PlayAt = %d, want 1e9", e.PlayAt)
	}
	if e.Seq != 1 {
		t.Errorf("Seq = %d, want 1", e.Seq)
	}
	if e.SourceUnitID != "A" {
		t.Errorf("SourceUnitID = %q, want A", e.SourceUnitID)
	}
	want := []model.ActionTarget{{UnitID: "e1", HealthBefore: 10, ShieldsBefore: 2}}
	if len(e.Targets) != 1 || e.Targets[0] != want[0] {
		t.Errorf("Targets = %+v, want %+v", e.Targets, want)
	}
	if m.Combat.ScheduleTail != e.End() {
		t.Errorf("ScheduleTail = %d, want %d", m.Combat.ScheduleTail, e.End())
	}
	if !reflect.DeepEqual(e.Events, msg.Events) {
		t.Errorf("Events = %+v, want the Msg's %+v (the view's texts and arrows come from them)", e.Events, msg.Events)
	}
}

func TestSchedule_DistinctTargets(t *testing.T) {
	m := scheduleTestModel()
	msg := scheduleDamageMsg("A", "e1", 1e9)
	msg.Events = append(msg.Events, msg.Events[0])
	m, _ = m.Update(msg)
	if len(m.Combat.Schedule) != 1 {
		t.Fatalf("len(Schedule) = %d, want 1", len(m.Combat.Schedule))
	}
	if got := len(m.Combat.Schedule[0].Targets); got != 1 {
		t.Errorf("len(Targets) = %d, want 1 (distinct)", got)
	}
}

func TestSchedule_DistinctTargetsFirstSeenOrder(t *testing.T) {
	m := scheduleTestModel()
	msg := scheduleDamageMsg("A", "e2", 1e9)
	msg.Events = append(msg.Events, scheduleDamageMsg("A", "e1", 1e9).Events[0], msg.Events[0])
	m, _ = m.Update(msg)
	want := []model.ActionTarget{
		{UnitID: "e2", HealthBefore: 10, ShieldsBefore: 0},
		{UnitID: "e1", HealthBefore: 10, ShieldsBefore: 2},
	}
	if got := m.Combat.Schedule[0].Targets; !reflect.DeepEqual(got, want) {
		t.Errorf("Targets = %+v, want %+v", got, want)
	}
}

func TestSchedule_MissingTargetSkipped(t *testing.T) {
	m := scheduleTestModel()
	msg := scheduleDamageMsg("A", "ghost", 1e9)
	msg.Events = append(msg.Events, scheduleDamageMsg("A", "e1", 1e9).Events[0])
	m, _ = m.Update(msg)
	want := []model.ActionTarget{{UnitID: "e1", HealthBefore: 10, ShieldsBefore: 2}}
	if got := m.Combat.Schedule[0].Targets; !reflect.DeepEqual(got, want) {
		t.Errorf("Targets = %+v, want %+v", got, want)
	}
}

func TestSchedule_ZeroTimestampLogShowAtZero(t *testing.T) {
	m := scheduleTestModel()
	m, _ = m.Update(scheduleDamageMsg("A", "e1", 0))
	if len(m.Combat.Log) == 0 {
		t.Fatal("expected log lines")
	}
	if got := m.Combat.Log[len(m.Combat.Log)-1].ShowAt; got != 0 {
		t.Errorf("ShowAt = %d, want 0", got)
	}
}

func TestSchedule_BackToBack(t *testing.T) {
	m := scheduleTestModel()
	m, _ = m.Update(scheduleDamageMsg("A", "e1", 1e9))
	m, _ = m.Update(scheduleDamageMsg("B", "e1", 1e9+1))

	if len(m.Combat.Schedule) != 2 {
		t.Fatalf("len(Schedule) = %d, want 2", len(m.Combat.Schedule))
	}
	first, second := m.Combat.Schedule[0], m.Combat.Schedule[1]
	if second.PlayAt != first.End()+model.ActionGap {
		t.Errorf("second PlayAt = %d, want %d", second.PlayAt, first.End()+model.ActionGap)
	}
	if second.Seq != 2 {
		t.Errorf("second Seq = %d, want 2", second.Seq)
	}
	if m.Combat.ScheduleTail != second.End() {
		t.Errorf("ScheduleTail = %d, want %d", m.Combat.ScheduleTail, second.End())
	}
}

func TestSchedule_ExecutionClickDuringPlayerQueue(t *testing.T) {
	m := scheduleTestModel()
	m = scheduleActivate(t, m, "A", "e2", 1e9)

	m.Combat.DicePhase = model.DicePhaseExecution
	m, cmd := m.Update(model.ExecutionAdvanceClicked{Timestamp: 1e9 + 10})
	for i := 0; cmd != nil && i < 10; i++ {
		m, cmd = m.Update(cmd())
	}

	s := m.Combat.Schedule
	if len(s) != 3 {
		t.Fatalf("len(Schedule) = %d, want 3: %+v", len(s), s)
	}
	for i := 1; i < len(s); i++ {
		if s[i].PlayAt < s[i-1].End()+model.ActionGap {
			t.Errorf("Schedule[%d].PlayAt = %d, want >= %d", i, s[i].PlayAt, s[i-1].End()+model.ActionGap)
		}
	}
	if s[1].SourceUnitID != "e1" || s[2].SourceUnitID != "e2" {
		t.Errorf("enemy sources = %q, %q, want e1, e2", s[1].SourceUnitID, s[2].SourceUnitID)
	}
}

func TestSchedule_ZeroTimestampSchedulesNothing(t *testing.T) {
	m := scheduleTestModel()
	m, _ = m.Update(scheduleDamageMsg("A", "e1", 0))
	if len(m.Combat.Schedule) != 0 {
		t.Errorf("len(Schedule) = %d, want 0", len(m.Combat.Schedule))
	}
	if m.Combat.ScheduleTail != 0 || m.Combat.NextActionSeq != 0 {
		t.Errorf("ScheduleTail = %d, NextActionSeq = %d, want 0, 0", m.Combat.ScheduleTail, m.Combat.NextActionSeq)
	}
}

func TestSchedule_UndoDropsUnplayedKeepsSeq(t *testing.T) {
	m := scheduleTestModel()
	m = scheduleActivate(t, m, "A", "e1", 1e9)
	m = scheduleActivate(t, m, "B", "e1", 1e9+1)
	if len(m.Combat.Schedule) != 2 {
		t.Fatalf("len(Schedule) before undo = %d, want 2", len(m.Combat.Schedule))
	}

	m, _ = m.Update(model.UndoRequested{})
	if len(m.Combat.Schedule) != 1 {
		t.Fatalf("len(Schedule) after undo = %d, want 1", len(m.Combat.Schedule))
	}
	if m.Combat.ScheduleTail != m.Combat.Schedule[0].End() {
		t.Errorf("ScheduleTail = %d, want %d", m.Combat.ScheduleTail, m.Combat.Schedule[0].End())
	}
	if m.Combat.NextActionSeq != 2 {
		t.Errorf("NextActionSeq = %d, want 2", m.Combat.NextActionSeq)
	}

	m = scheduleActivate(t, m, "B", "e1", 1e9+2)
	if got := m.Combat.Schedule[len(m.Combat.Schedule)-1].Seq; got != 3 {
		t.Errorf("third activation Seq = %d, want 3", got)
	}
}

func TestSchedule_RoundStartedClears(t *testing.T) {
	m := scheduleTestModel()
	m, _ = m.Update(scheduleDamageMsg("A", "e1", 1e9))
	m, _ = m.Update(model.RoundStarted{Round: 2})
	if len(m.Combat.Schedule) != 0 || m.Combat.ScheduleTail != 0 {
		t.Errorf("Schedule = %+v, ScheduleTail = %d, want empty, 0", m.Combat.Schedule, m.Combat.ScheduleTail)
	}
	if m.Combat.NextActionSeq != 1 {
		t.Errorf("NextActionSeq = %d, want 1 (kept per fight)", m.Combat.NextActionSeq)
	}
}

func TestSchedule_JSONMarshal(t *testing.T) {
	m := scheduleTestModel()
	m, _ = m.Update(scheduleDamageMsg("A", "e1", 1e9))
	if len(m.Combat.Schedule) == 0 {
		t.Fatal("expected a schedule entry")
	}
	if _, err := json.Marshal(m); err != nil {
		t.Errorf("json.Marshal: %v", err)
	}
}

// killEnemiesMsg is a killing blow from A on both enemies (e1, e2),
// which ends the fight.
func killEnemiesMsg(ts int64) model.ActionResolved {
	return model.ActionResolved{
		SourceUnitID: "A",
		Events: []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "e1", Value: 12, ShieldAbsorbed: 2},
			{Kind: model.EventDamaged, TargetUnitID: "e2", Value: 10},
		},
		Timestamp: ts,
	}
}

func TestLogShowAt_NonActionLinesQueueBehindSchedule(t *testing.T) {
	m := scheduleTestModel()
	m, _ = m.Update(scheduleDamageMsg("A", "e1", 1e9))
	m.Combat.EndTurnConfirmPending = true
	m, _ = m.Update(model.EndTurnCanceled{})
	last := m.Combat.Log[len(m.Combat.Log)-1]
	if last.Text != "canceled end turn" || last.ShowAt != m.Combat.ScheduleTail {
		t.Errorf("last log = %+v, want canceled end turn at ShowAt %d", last, m.Combat.ScheduleTail)
	}
	if got := logShowAt(model.CombatModel{}); got != 0 {
		t.Errorf("logShowAt(empty) = %d, want 0", got)
	}
}

func TestKillsLastEnemy_ZeroTimestampStillImmediate(t *testing.T) {
	m, cmd := scheduleTestModel().Update(killEnemiesMsg(0))
	if m.Combat.Phase != model.CombatResolved {
		t.Errorf("Phase = %v, want CombatResolved", m.Combat.Phase)
	}
	if cmd == nil {
		t.Fatal("cmd = nil, want CombatEnded")
	}
	if _, ok := cmd().(model.CombatEnded); !ok {
		t.Errorf("cmd() = %T, want model.CombatEnded", cmd())
	}
}

// J1.13a: rules never wait on presentation. A lethal action ends combat in
// the same Update chain; the schedule stays as the view's record.
func TestCombatEnd_ImmediateWhileScheduled(t *testing.T) {
	m, cmd := scheduleTestModel().Update(killEnemiesMsg(1e9))
	if m.Combat.Phase != model.CombatResolved {
		t.Errorf("Phase = %v, want CombatResolved", m.Combat.Phase)
	}
	if len(m.Combat.Schedule) != 1 {
		t.Errorf("len(Schedule) = %d, want 1 (kept for the view)", len(m.Combat.Schedule))
	}
	if cmd == nil {
		t.Fatal("cmd = nil, want CombatEnded")
	}
	if _, ok := cmd().(model.CombatEnded); !ok {
		t.Errorf("cmd() = %T, want model.CombatEnded", cmd())
	}
}

func TestCombatEnd_DuringExecutionEndsImmediately(t *testing.T) {
	m := scheduleTestModel()
	m.Combat.DicePhase = model.DicePhaseExecution
	m, _ = m.Update(scheduleDamageMsg("e1", "A", 1e9))
	m, cmd := m.Update(model.ActionResolved{
		SourceUnitID: "e2",
		Events: []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "A", Value: 50},
			{Kind: model.EventDamaged, TargetUnitID: "B", Value: 50},
			{Kind: model.EventDamaged, TargetUnitID: "C", Value: 50},
		},
		Timestamp: 1e9,
	})
	if m.Combat.Phase != model.CombatResolved {
		t.Errorf("Phase = %v, want CombatResolved", m.Combat.Phase)
	}
	if cmd == nil {
		t.Fatal("cmd = nil, want CombatEnded")
	}
	if _, ok := cmd().(model.CombatEnded); !ok {
		t.Errorf("cmd() = %T, want model.CombatEnded", cmd())
	}
}

func TestRoundEndClick_AcceptedWhileScheduled(t *testing.T) {
	m := scheduleTestModel()
	m, _ = m.Update(scheduleDamageMsg("A", "e1", 1e9))
	m.Combat.DicePhase = model.DicePhaseRoundEnd
	if len(m.Combat.Schedule) != 1 {
		t.Fatalf("len(Schedule) = %d, want 1", len(m.Combat.Schedule))
	}
	_, cmd := m.Update(model.RoundEndClicked{})
	if cmd == nil {
		t.Fatal("cmd = nil, want ExecutionComplete")
	}
	if _, ok := cmd().(model.ExecutionComplete); !ok {
		t.Errorf("cmd() = %T, want model.ExecutionComplete", cmd())
	}
}

func TestHandleActionResolved_DieUsedNotPresented(t *testing.T) {
	plain := scheduleDamageMsg("A", "e1", 1e9)
	used := plain
	used.Events = append([]model.Event{{Kind: model.EventDieUsed, TargetUnitID: "A", Value: 3, ChosenTargetID: "e1"}}, plain.Events...)
	want, _ := scheduleTestModel().Update(plain)
	got, _ := scheduleTestModel().Update(used)
	e := got.Combat.Schedule[0]
	for _, ev := range e.Events {
		if ev.Kind == model.EventDieUsed {
			t.Errorf("schedule entry holds %+v", ev)
		}
	}
	if !reflect.DeepEqual(e.Targets, want.Combat.Schedule[0].Targets) || e.End() != want.Combat.Schedule[0].End() {
		t.Errorf("entry %+v, want %+v", e, want.Combat.Schedule[0])
	}
	if len(got.Combat.Log) != len(want.Combat.Log) {
		t.Errorf("log %v, want %v", got.Combat.Log, want.Combat.Log)
	}
	if len(got.Combat.History) != 1 {
		t.Errorf("History = %+v, want one entry", got.Combat.History)
	}
}
