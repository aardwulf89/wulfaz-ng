package tea

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// scheduleTestModel builds a combat in player command with damage-die player
// units A and B, damage-die enemies e1 (HP 10, shields 2) and e2 (HP 10), both
// targeting A, command units on both sides, and a base undo snapshot.
func scheduleTestModel() Model {
	dmg := func() []entity.RolledDie {
		return []entity.RolledDie{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0}}
	}
	unit := func(id string, pos, shields int) entity.Unit {
		attrs := map[string]core.Attribute{"health": {Name: "health", Base: 10}}
		if shields > 0 {
			attrs["shields"] = core.Attribute{Name: "shields", Base: shields}
		}
		return entity.Unit{ID: id, Position: pos, Attributes: attrs}
	}
	cmdUnit := func(id string) entity.Unit {
		return entity.Unit{ID: id, Position: -1, Tags: []core.Tag{"command"}, Attributes: map[string]core.Attribute{"health": {Name: "health", Base: 50}}}
	}
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:               model.CombatActive,
			DicePhase:           model.DicePhasePlayerCommand,
			RerollsRemaining:    2,
			PlayerUnits:         []entity.Unit{unit("A", 0, 0), unit("B", 1, 0), unit("C", 2, 0), cmdUnit("pcmd")},
			EnemyUnits:          []entity.Unit{unit("e1", 0, 2), unit("e2", 1, 0), cmdUnit("ecmd")},
			EnemyTargets:        map[string]string{"e1": "A", "e2": "A"},
			EnemyDefenseTargets: map[string]string{},
			RolledDice: map[string][]entity.RolledDie{
				"A": dmg(), "B": dmg(), "C": dmg(), "e1": dmg(), "e2": dmg(),
			},
			ActivatedDice: map[string]bool{},
			PlayerTargets: map[string]string{},
		},
	}
	m.Combat.UndoStack = []model.UndoSnapshot{createUndoSnapshot(m.Combat)}
	return m
}

// scheduleActivate drives a real DiceActivated -> Cmd -> UnitDiceEffectsApplied round trip.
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

func scheduleDamageMsg(src, tgt string, ts int64) model.UnitDiceEffectsApplied {
	return model.UnitDiceEffectsApplied{
		SourceUnitID: src,
		Results: []model.DiceEffectResult{{
			TargetUnitID:   tgt,
			Effect:         entity.DieDamage,
			Value:          3,
			ShieldAbsorbed: 2,
			NewHealth:      9,
			NewShields:     0,
		}},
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
	before := len(m.Combat.FloatingTexts)
	m, _ = m.Update(scheduleDamageMsg("A", "e1", 1e9))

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
	newTexts := m.Combat.FloatingTexts[before:]
	if len(newTexts) == 0 {
		t.Fatal("expected floating texts")
	}
	for _, ft := range newTexts {
		if ft.StartedAt != e.Impact() {
			t.Errorf("FloatingText %q StartedAt = %d, want %d", ft.Text, ft.StartedAt, e.Impact())
		}
	}
}

func TestSchedule_DistinctTargets(t *testing.T) {
	m := scheduleTestModel()
	msg := scheduleDamageMsg("A", "e1", 1e9)
	msg.Results = append(msg.Results, msg.Results[0])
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
	msg.Results = append(msg.Results, scheduleDamageMsg("A", "e1", 1e9).Results[0], msg.Results[0])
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
	msg.Results = append(msg.Results, scheduleDamageMsg("A", "e1", 1e9).Results[0])
	m, _ = m.Update(msg)
	want := []model.ActionTarget{{UnitID: "e1", HealthBefore: 10, ShieldsBefore: 2}}
	if got := m.Combat.Schedule[0].Targets; !reflect.DeepEqual(got, want) {
		t.Errorf("Targets = %+v, want %+v", got, want)
	}
}

func TestSchedule_TextStackIgnoresTextsNotOnScreen(t *testing.T) {
	m := scheduleTestModel()
	impact := int64(1e9) + model.BumpOutDuration
	m.Combat.FloatingTexts = []model.FloatingText{
		{UnitID: "e2", Text: "expired", StartedAt: impact - int64(model.CombatTextDuration) - 1},
		{UnitID: "e2", Text: "later", StartedAt: impact + 1},
		{UnitID: "e2", Text: "showing", StartedAt: impact - 1},
	}
	msg := scheduleDamageMsg("A", "e2", 1e9)
	msg.Results[0].ShieldAbsorbed = 0
	m, _ = m.Update(msg)
	if got := m.Combat.Schedule[0].Impact(); got != impact {
		t.Fatalf("setup: Impact = %d, want %d", got, impact)
	}
	texts := m.Combat.FloatingTexts
	if got := texts[len(texts)-1].YOffset; got != 1 {
		t.Errorf("YOffset = %d, want 1 (only the text on screen at impact counts)", got)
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

func TestSchedule_UndoAfterPlayedDoesNotRestorePlayed(t *testing.T) {
	m := scheduleTestModel()
	m = scheduleActivate(t, m, "A", "e1", 1e9)
	m = scheduleActivate(t, m, "B", "e1", 1e9+1)
	// The undo snapshot for B holds entry Seq 1; both entries then play out.
	m, _ = m.Update(model.PresentationFinished{Timestamp: m.Combat.ScheduleTail})
	if len(m.Combat.Schedule) != 0 {
		t.Fatalf("setup: len(Schedule) = %d, want 0", len(m.Combat.Schedule))
	}

	m, _ = m.Update(model.UndoRequested{})
	if len(m.Combat.Schedule) != 0 {
		t.Errorf("Schedule after undo = %+v, want empty (Seq 1 already played)", m.Combat.Schedule)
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

// killEnemyCommandMsg is a killing blow from A on the enemy command unit.
func killEnemyCommandMsg(ts int64) model.UnitDiceEffectsApplied {
	return model.UnitDiceEffectsApplied{
		SourceUnitID: "A",
		Results: []model.DiceEffectResult{{
			TargetUnitID: "ecmd",
			Effect:       entity.DieDamage,
			Value:        50,
			NewHealth:    0,
		}},
		Timestamp: ts,
	}
}

// pendingCombatEndModel returns a model whose presented killing blow has
// left combat end pending behind one schedule entry.
func pendingCombatEndModel(t *testing.T) Model {
	t.Helper()
	m, _ := scheduleTestModel().Update(killEnemyCommandMsg(1e9))
	if !m.Combat.CombatEndPending || len(m.Combat.Schedule) != 1 {
		t.Fatalf("setup: CombatEndPending = %v, len(Schedule) = %d, want true, 1",
			m.Combat.CombatEndPending, len(m.Combat.Schedule))
	}
	return m
}

func TestCombatEnd_HeldUntilPresentationFinished(t *testing.T) {
	m, cmd := scheduleTestModel().Update(killEnemyCommandMsg(1e9))
	if m.Combat.Phase != model.CombatActive {
		t.Errorf("Phase = %v, want CombatActive", m.Combat.Phase)
	}
	if !m.Combat.CombatEndPending {
		t.Error("CombatEndPending = false, want true")
	}
	if cmd != nil {
		t.Errorf("cmd = %T, want nil", cmd())
	}
	if len(m.Combat.Schedule) != 1 {
		t.Fatalf("len(Schedule) = %d, want 1", len(m.Combat.Schedule))
	}

	tail := m.Combat.ScheduleTail
	m, cmd = m.Update(model.PresentationFinished{Timestamp: m.Combat.Schedule[0].End()})
	if m.Combat.Phase != model.CombatResolved {
		t.Errorf("Phase = %v, want CombatResolved", m.Combat.Phase)
	}
	if m.Combat.CombatEndPending {
		t.Error("CombatEndPending = true after PresentationFinished, want false")
	}
	if len(m.Combat.Schedule) != 0 {
		t.Errorf("len(Schedule) = %d, want 0", len(m.Combat.Schedule))
	}
	if m.Combat.ScheduleTail != tail {
		t.Errorf("ScheduleTail = %d, want %d (kept)", m.Combat.ScheduleTail, tail)
	}
	if cmd == nil {
		t.Fatal("cmd = nil, want CombatEnded")
	}
	if _, ok := cmd().(model.CombatEnded); !ok {
		t.Errorf("cmd() = %T, want model.CombatEnded", cmd())
	}
}

func TestPresentationFinished_EarlyIgnored(t *testing.T) {
	m := pendingCombatEndModel(t)
	got, cmd := m.Update(model.PresentationFinished{Timestamp: m.Combat.Schedule[0].End() - 1})
	if !reflect.DeepEqual(got, m) {
		t.Errorf("model changed on early PresentationFinished")
	}
	if cmd != nil {
		t.Errorf("cmd = %T, want nil", cmd())
	}
}

func TestPresentationFinished_IgnoredWhilePaused(t *testing.T) {
	m := pendingCombatEndModel(t)
	m.Combat.Phase = model.CombatPaused
	got, cmd := m.Update(model.PresentationFinished{Timestamp: m.Combat.Schedule[0].End()})
	if !reflect.DeepEqual(got, m) {
		t.Errorf("model changed on PresentationFinished while paused")
	}
	if cmd != nil {
		t.Errorf("cmd = %T, want nil", cmd())
	}
}

func TestCombatEndPending_FreezesInputs(t *testing.T) {
	frozen := []model.Msg{
		model.PreviewDone{},
		model.DieLockToggled{UnitID: "B"},
		model.RerollRequested{Results: map[string][]int{"B": {0}}},
		model.DieSelected{UnitID: "B"},
		model.DieDeselected{},
		model.DiceActivated{SourceUnitID: "B", TargetUnitID: "e1", Timestamp: 2e9},
		scheduleDamageMsg("B", "e1", 2e9),
		model.PlayerCommandDone{},
		model.UndoRequested{},
		model.DieUnlocked{UnitID: "B"},
		model.UnlockAllDiceRequested{},
		model.AllDiceLocked{},
		model.EndTurnRequested{UsableDiceCount: 2},
		model.EndTurnConfirmed{},
		model.EndTurnCanceled{},
		model.ExecutionAdvanceClicked{Timestamp: 2e9},
		model.RoundEndClicked{},
	}
	for _, msg := range frozen {
		t.Run(fmt.Sprintf("%T", msg), func(t *testing.T) {
			m := pendingCombatEndModel(t)
			got, cmd := m.Update(msg)
			if !reflect.DeepEqual(got, m) {
				t.Errorf("model changed while CombatEndPending")
			}
			if cmd != nil {
				t.Errorf("cmd = %T, want nil", cmd())
			}
		})
	}
}

func TestIsFrozenInput(t *testing.T) {
	frozen := []model.Msg{
		model.PreviewDone{},
		model.DieLockToggled{},
		model.RerollRequested{},
		model.DieSelected{},
		model.DieDeselected{},
		model.DiceActivated{},
		model.UnitDiceEffectsApplied{},
		model.PlayerCommandDone{},
		model.UndoRequested{},
		model.DieUnlocked{},
		model.UnlockAllDiceRequested{},
		model.AllDiceLocked{},
		model.EndTurnRequested{},
		model.EndTurnConfirmed{},
		model.EndTurnCanceled{},
		model.ExecutionAdvanceClicked{},
		model.RoundEndClicked{},
	}
	for _, msg := range frozen {
		if !isFrozenInput(msg) {
			t.Errorf("isFrozenInput(%T) = false, want true", msg)
		}
	}
	for _, msg := range []model.Msg{model.PlayerPaused{}, model.PresentationFinished{}, model.CombatEnded{}} {
		if isFrozenInput(msg) {
			t.Errorf("isFrozenInput(%T) = true, want false", msg)
		}
	}
}

func TestCombatEndPending_DuringExecutionChainsNothing(t *testing.T) {
	m := scheduleTestModel()
	m.Combat.DicePhase = model.DicePhaseExecution
	m, _ = m.Update(scheduleDamageMsg("e1", "A", 1e9))
	if len(m.Combat.Schedule) != 1 {
		t.Fatalf("setup: len(Schedule) = %d, want 1", len(m.Combat.Schedule))
	}
	m, cmd := m.Update(model.UnitDiceEffectsApplied{
		SourceUnitID: "e2",
		Results: []model.DiceEffectResult{{
			TargetUnitID: "pcmd",
			Effect:       entity.DieDamage,
			Value:        50,
			NewHealth:    0,
		}},
		Timestamp: 1e9,
	})
	if cmd != nil {
		t.Errorf("cmd = %T, want nil", cmd())
	}
	if !m.Combat.CombatEndPending {
		t.Error("CombatEndPending = false, want true")
	}
	if m.Combat.DicePhase != model.DicePhaseExecution {
		t.Errorf("DicePhase = %v, want DicePhaseExecution", m.Combat.DicePhase)
	}
	if len(m.Combat.Schedule) != 2 {
		t.Errorf("len(Schedule) = %d, want 2", len(m.Combat.Schedule))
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

func TestRoundEndClick_IgnoredWhileScheduled(t *testing.T) {
	m := scheduleTestModel()
	m, _ = m.Update(scheduleDamageMsg("A", "e1", 1e9))
	m.Combat.DicePhase = model.DicePhaseRoundEnd
	if len(m.Combat.Schedule) != 1 {
		t.Fatalf("len(Schedule) = %d, want 1", len(m.Combat.Schedule))
	}

	got, cmd := m.Update(model.RoundEndClicked{})
	if !reflect.DeepEqual(got, m) {
		t.Errorf("model changed on RoundEndClicked while scheduled")
	}
	if cmd != nil {
		t.Errorf("cmd = %T, want nil", cmd())
	}

	m, cmd = m.Update(model.PresentationFinished{Timestamp: m.Combat.Schedule[0].End()})
	if cmd != nil {
		t.Errorf("PresentationFinished cmd = %T, want nil", cmd())
	}
	if len(m.Combat.Schedule) != 0 {
		t.Fatalf("len(Schedule) = %d, want 0", len(m.Combat.Schedule))
	}

	_, cmd = m.Update(model.RoundEndClicked{})
	if cmd == nil {
		t.Fatal("cmd = nil, want ExecutionComplete")
	}
	if _, ok := cmd().(model.ExecutionComplete); !ok {
		t.Errorf("cmd() = %T, want model.ExecutionComplete", cmd())
	}
}

func TestKillsEnemyCommand_ZeroTimestampStillImmediate(t *testing.T) {
	m, cmd := scheduleTestModel().Update(killEnemyCommandMsg(0))
	if m.Combat.CombatEndPending {
		t.Error("CombatEndPending = true, want false with Timestamp 0")
	}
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
