package tea

import (
	"reflect"
	"slices"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

func TestHandleRoundStarted(t *testing.T) {
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			PlayerUnits: []entity.Unit{{
				ID: "unit1",
				Die: entity.Die{Faces: []entity.DieFace{
					{Type: entity.DieDamage, Value: 2},
					{Type: entity.DieDamage, Value: 2},
					{Type: entity.DieDamage, Value: 3},
					{Type: entity.DieDamage, Value: 4},
					{Type: entity.DieBlank, Value: 0},
					{Type: entity.DieBlank, Value: 0},
				}},
			}},
		},
	}

	msg := model.RoundStarted{
		Round:     1,
		UnitRolls: map[string]int{"unit1": 2}, // face index 2 = value 3
	}

	newM, _ := m.Update(msg)

	if newM.Combat.Round != 1 {
		t.Errorf("Round = %d, want 1", newM.Combat.Round)
	}
	if newM.Combat.DicePhase != model.DicePhasePreview {
		t.Errorf("DicePhase = %v, want Preview", newM.Combat.DicePhase)
	}
	if newM.Combat.RerollsRemaining != model.DefaultRerollsPerRound {
		t.Errorf("RerollsRemaining = %d, want %d", newM.Combat.RerollsRemaining, model.DefaultRerollsPerRound)
	}

	rolled, exists := newM.Combat.RolledDice["unit1"]
	if !exists {
		t.Fatal("expected rolled die for unit1")
	}
	if rolled.Value() != 3 {
		t.Errorf("rolled.Value() = %d, want 3", rolled.Value())
	}
	if rolled.FaceIndex != 2 {
		t.Errorf("rolled.FaceIndex = %d, want 2", rolled.FaceIndex)
	}
}

func TestHandleDiceEffectApplied_DamageWithShields(t *testing.T) {
	m := Model{
		Version: 1,
		Combat: model.CombatModel{
			EnemyUnits: []entity.Unit{{
				ID: "enemy",
				Attributes: map[string]core.Attribute{
					"health":  {Name: "health", Base: 50},
					"shields": {Name: "shields", Base: 8},
				},
			}},
		},
	}

	msg := model.ActionResolved{
		SourceUnitID: "p0",
		Events: []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "enemy", Value: 12, ShieldAbsorbed: 8}, // 8 on shields, 4 to health
		},
	}

	newM, _ := m.Update(msg)

	enemy := newM.Combat.EnemyUnits[0]
	if enemy.Attributes["health"].Base != 46 {
		t.Errorf("health = %d, want 46", enemy.Attributes["health"].Base)
	}
	if enemy.Attributes["shields"].Base != 0 {
		t.Errorf("shields = %d, want 0", enemy.Attributes["shields"].Base)
	}
}

func TestHandleDieLockToggled(t *testing.T) {
	unit := entity.Unit{
		ID:  "p0",
		Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}},
	}

	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			PlayerUnits: []entity.Unit{unit},
			Phase:       model.CombatActive,
			DicePhase:   model.DicePhasePlayerCommand,
			RolledDice: map[string]entity.RolledDie{
				"p0": {Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}, FaceIndex: 0, Locked: false},
			},
		},
	}

	msg := model.DieLockToggled{UnitID: "p0"}
	newM, _ := m.Update(msg)

	if !newM.Combat.RolledDice["p0"].Locked {
		t.Error("die should be locked after toggle")
	}

	// Toggle again
	newM2, _ := newM.Update(msg)
	if newM2.Combat.RolledDice["p0"].Locked {
		t.Error("die should be unlocked after second toggle")
	}
}

func TestHandleDieSelected(t *testing.T) {
	unit := entity.Unit{
		ID:  "p0",
		Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}},
	}

	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			PlayerUnits:    []entity.Unit{unit},
			Phase:          model.CombatActive,
			DicePhase:      model.DicePhasePlayerCommand,
			SelectedUnitID: "",
			RolledDice: map[string]entity.RolledDie{
				"p0": {Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}, FaceIndex: 0},
			},
			ActivatedDice: map[string]bool{"p0": false},
		},
	}

	// Non-existent unit should be rejected
	msg := model.DieSelected{UnitID: "nonexistent"}
	newM, _ := m.Update(msg)

	if newM.Combat.SelectedUnitID != "" {
		t.Errorf("SelectedUnitID = %q, want empty (invalid unit should be rejected)", newM.Combat.SelectedUnitID)
	}

	// Valid unit should be accepted
	msg2 := model.DieSelected{UnitID: "p0"}
	newM2, _ := m.Update(msg2)

	if newM2.Combat.SelectedUnitID != "p0" {
		t.Errorf("SelectedUnitID = %q, want p0", newM2.Combat.SelectedUnitID)
	}
}

func TestHandlePreviewDone(t *testing.T) {
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:     model.CombatActive,
			DicePhase: model.DicePhasePreview,
		},
	}

	newM, _ := m.Update(model.PreviewDone{})

	if newM.Combat.DicePhase != model.DicePhasePlayerCommand {
		t.Errorf("DicePhase = %v, want PlayerCommand", newM.Combat.DicePhase)
	}
}

func TestHandlePlayerCommandDone(t *testing.T) {
	m := Model{
		Version: 1,
		Combat: model.CombatModel{
			DicePhase: model.DicePhasePlayerCommand,
		},
	}

	newM, cmd := m.Update(model.PlayerCommandDone{})

	if newM.Combat.DicePhase != model.DicePhaseExecution {
		t.Errorf("DicePhase = %v, want Execution", newM.Combat.DicePhase)
	}
	// In the new system, we wait for player click to execute attacks
	// So no cmd is returned - the UI shows the Execution phase and waits
	if cmd != nil {
		t.Error("expected nil cmd (waits for player click to execute)")
	}
}

func TestUnlockAllDiceRequested_UnlocksAllDice(t *testing.T) {
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:            model.CombatActive,
			DicePhase:        model.DicePhasePlayerCommand,
			RerollsRemaining: 2,
			PlayerUnits: []entity.Unit{
				{ID: "p1", Position: 0, Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}}, Attributes: map[string]core.Attribute{"health": {Base: 10}}},
				{ID: "p2", Position: 1, Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 2}}}, Attributes: map[string]core.Attribute{"health": {Base: 10}}},
			},
			RolledDice: map[string]entity.RolledDie{
				"p1": {Locked: true, Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0},
				"p2": {Locked: true, Faces: []entity.DieFace{{Type: entity.DieShield, Value: 2}}, FaceIndex: 0},
			},
			ActivatedDice: map[string]bool{"p1": false, "p2": false},
		},
	}

	newM, _ := m.Update(model.UnlockAllDiceRequested{})

	if newM.Combat.RolledDice["p1"].Locked {
		t.Error("p1 die should be unlocked")
	}
	if newM.Combat.RolledDice["p2"].Locked {
		t.Error("p2 die should be unlocked")
	}
}

func TestUnlockAllDiceRequested_SkipsActivatedDice(t *testing.T) {
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:            model.CombatActive,
			DicePhase:        model.DicePhasePlayerCommand,
			RerollsRemaining: 2,
			PlayerUnits: []entity.Unit{
				{ID: "p1", Position: 0, Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}}, Attributes: map[string]core.Attribute{"health": {Base: 10}}},
				{ID: "p2", Position: 1, Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 2}}}, Attributes: map[string]core.Attribute{"health": {Base: 10}}},
			},
			RolledDice: map[string]entity.RolledDie{
				"p1": {Locked: true, Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0},
				"p2": {Locked: true, Faces: []entity.DieFace{{Type: entity.DieShield, Value: 2}}, FaceIndex: 0},
			},
			ActivatedDice: map[string]bool{"p1": true, "p2": false}, // p1 already activated
		},
	}

	newM, _ := m.Update(model.UnlockAllDiceRequested{})

	// p1 should remain locked (activated)
	if !newM.Combat.RolledDice["p1"].Locked {
		t.Error("activated die p1 should remain locked")
	}
	// p2 should be unlocked (not activated)
	if newM.Combat.RolledDice["p2"].Locked {
		t.Error("p2 die should be unlocked")
	}
}

func TestUnlockAllDiceRequested_ClearsSelection(t *testing.T) {
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:            model.CombatActive,
			DicePhase:        model.DicePhasePlayerCommand,
			RerollsRemaining: 2,
			SelectedUnitID:   "p1", // Has selection
			PlayerUnits: []entity.Unit{
				{ID: "p1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 10}}},
			},
			RolledDice: map[string]entity.RolledDie{
				"p1": {Locked: true, Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0},
			},
			ActivatedDice: map[string]bool{"p1": false},
		},
	}

	newM, _ := m.Update(model.UnlockAllDiceRequested{})

	if newM.Combat.SelectedUnitID != "" {
		t.Error("unlock-all should clear selection")
	}
}

// ===== F-191: Zero-Dice Unit Handling Tests =====

func TestRoundStarted_NoDiceUnit(t *testing.T) {
	// Setup: Create combat with a unit that has HasDie=false
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Seed:    42,
		Combat: model.CombatModel{
			Phase: model.CombatActive,
			PlayerUnits: []entity.Unit{
				{
					ID:       "p0",
					Position: 0,
					Die:      entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}},
					Attributes: map[string]core.Attribute{
						"health": {Base: 100},
					},
				},
				{
					ID:       "no_dice_unit",
					Position: 1,
					// No Dice field - unit has no dice
					Attributes: map[string]core.Attribute{
						"health": {Base: 50},
					},
				},
			},
			EnemyUnits: []entity.Unit{
				{
					ID:       "e0",
					Position: 0,
					Die:      entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}},
					Attributes: map[string]core.Attribute{
						"health": {Base: 100},
					},
				},
			},
		},
	}

	// Verify: RoundStarted doesn't panic, unit is skipped gracefully
	msg := model.RoundStarted{
		Round:     1,
		UnitRolls: map[string]int{"p0": 0, "e0": 0}, // No rolls for no_dice_unit
	}

	newM, _ := m.Update(msg)

	// No-dice unit should have no rolled dice
	if _, ok := newM.Combat.RolledDice["no_dice_unit"]; ok {
		t.Error("no_dice_unit should have no rolled dice entry")
	}

	// Other units should have rolled dice
	if _, ok := newM.Combat.RolledDice["p0"]; !ok {
		t.Error("p0 should have rolled die")
	}
}

func TestComputeAITargets_DamageAndDefenseTargets(t *testing.T) {
	unit := func(id string, hp int) entity.Unit {
		return entity.Unit{
			ID:         id,
			Die:        entity.Die{Faces: []entity.DieFace{{Type: entity.DieBlank}}},
			Attributes: map[string]core.Attribute{"health": {Name: "health", Base: hp}},
		}
	}
	rolled := func(t entity.DieType) entity.RolledDie {
		return entity.RolledDie{Faces: []entity.DieFace{{Type: t, Value: 10}}}
	}
	combat := model.CombatModel{
		PlayerUnits: []entity.Unit{unit("p1", 5), unit("p2", 30), unit("p3", 0)},
		EnemyUnits:  []entity.Unit{unit("e1", 20), unit("e2", 8), unit("e3", 15)},
		RolledDice: map[string]entity.RolledDie{
			"e1": rolled(entity.DieDamage),
			"e2": rolled(entity.DieDamage),
			"e3": rolled(entity.DieShield),
		},
	}
	for seed := range int64(20) {
		msg := ComputeAITargets(combat, seed, 0)().(model.AITargetsComputed)
		for _, src := range []string{"e1", "e2"} {
			if dst := msg.Targets[src]; dst != "p1" && dst != "p2" {
				t.Errorf("seed %d: %s targets %q, want a living player unit", seed, src, dst)
			}
		}
		if _, ok := msg.Targets["e3"]; ok {
			t.Errorf("seed %d: shield-only e3 got a damage target", seed)
		}
		// e1's 10 damage dooms p1 (5 HP), so e2 must pick p2.
		if msg.Targets["e1"] == "p1" && msg.Targets["e2"] != "p2" {
			t.Errorf("seed %d: e2 targets doomed p1 (e1 -> %s, e2 -> %s)", seed, msg.Targets["e1"], msg.Targets["e2"])
		}
		if got := msg.DefenseTargets["e3"]; got != "e2" {
			t.Errorf("seed %d: e3 defense target = %q, want lowest-HP ally e2", seed, got)
		}
	}
}

func TestHandleDiceEffectApplied_KillsLastEnemy_EndsCombat(t *testing.T) {
	unit := func(id string, hp int) entity.Unit {
		return entity.Unit{ID: id, Attributes: map[string]core.Attribute{"health": {Name: "health", Base: hp}}}
	}

	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:       model.CombatActive,
			DicePhase:   model.DicePhasePlayerCommand,
			PlayerUnits: []entity.Unit{unit("p1", 8)},
			EnemyUnits:  []entity.Unit{unit("enemy1", 10)},
		},
	}

	// Dice effect kills the last enemy (health -> 0); combat ends with no enemy turn.
	msg := model.ActionResolved{
		SourceUnitID: "p1",
		Events: []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "enemy1", Value: 10},
		},
	}

	newM, cmd := m.Update(msg)

	// Combat should be resolved with player victory
	if newM.Combat.Phase != model.CombatResolved {
		t.Errorf("Combat.Phase = %v, want CombatResolved", newM.Combat.Phase)
	}
	if newM.Combat.Victor != "player" {
		t.Errorf("Combat.Victor = %q, want %q", newM.Combat.Victor, "player")
	}
	// Should return CombatEnded command
	if cmd == nil {
		t.Fatal("expected non-nil Cmd")
	}
	result := cmd()
	if _, ok := result.(model.CombatEnded); !ok {
		t.Errorf("Cmd returned %T, want CombatEnded", result)
	}
}

func TestHandlePreviewDone_AllBlankDice(t *testing.T) {
	unit := entity.Unit{
		ID:  "p0",
		Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieBlank}}},
	}
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:       model.CombatActive,
			DicePhase:   model.DicePhasePreview,
			PlayerUnits: []entity.Unit{unit},
			RolledDice: map[string]entity.RolledDie{
				// Empty Faces slice makes CurrentFace() return DieBlank
				"p0": {Faces: nil, FaceIndex: 0},
			},
		},
	}

	_, cmd := m.Update(model.PreviewDone{})

	// Should return PlayerCommandDone cmd to auto-advance
	if cmd == nil {
		t.Fatal("expected cmd to auto-advance, got nil")
	}
	if _, ok := cmd().(model.PlayerCommandDone); !ok {
		t.Error("expected PlayerCommandDone msg")
	}
}

func TestHandleRerollRequested_AllBlankAfterReroll(t *testing.T) {
	// Setup: 1 reroll remaining, will become 0 after this reroll
	// Die has only blank face, so reroll result is blank
	blankFaces := []entity.DieFace{{Type: entity.DieBlank}}
	unit := entity.Unit{
		ID:  "p0",
		Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieBlank}}},
	}
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:            model.CombatActive,
			DicePhase:        model.DicePhasePlayerCommand,
			PlayerUnits:      []entity.Unit{unit},
			RerollsRemaining: 1,
			RolledDice: map[string]entity.RolledDie{
				"p0": {Faces: blankFaces, FaceIndex: 0, Locked: false},
			},
		},
	}

	_, cmd := m.Update(model.RerollRequested{Results: map[string]int{"p0": 0}})

	// Should return PlayerCommandDone cmd to auto-advance
	if cmd == nil {
		t.Fatal("expected cmd to auto-advance, got nil")
	}
	if _, ok := cmd().(model.PlayerCommandDone); !ok {
		t.Error("expected PlayerCommandDone msg")
	}
}

func TestHandleDiceActivated_SingleType_CompletesInOneClick(t *testing.T) {
	// Damage-only unit should fully activate after one enemy click.
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:     model.CombatActive,
			DicePhase: model.DicePhasePlayerCommand,
			PlayerUnits: []entity.Unit{
				{ID: "p0", Position: 0, Die: entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}}, Attributes: map[string]core.Attribute{"health": {Base: 100}}},
			},
			EnemyUnits: []entity.Unit{
				{ID: "enemy1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
			SelectedUnitID: "p0",
			RolledDice: map[string]entity.RolledDie{
				"p0": {Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 3}, {Type: entity.DieDamage, Value: 8}, {Type: entity.DieDamage, Value: 5}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}, FaceIndex: 0, Locked: true, Fired: false},
			},
			ActivatedDice: map[string]bool{"p0": false},
			PlayerTargets: map[string]string{},
		},
	}

	m1, cmd := m.Update(model.DiceActivated{SourceUnitID: "p0", TargetUnitID: "enemy1", Timestamp: 1000})

	if !m1.Combat.ActivatedDice["p0"] {
		t.Error("damage-only unit should be fully activated after one click")
	}
	if m1.Combat.SelectedUnitID != "" {
		t.Errorf("SelectedUnitID = %q, want empty", m1.Combat.SelectedUnitID)
	}
	if cmd == nil {
		t.Error("expected effect cmd")
	}
}

// undoTestModel builds a combat in player command with three damage-die player
// units (A, B, C), an enemy e1 (HP 10) and a base undo snapshot.
func undoTestModel() Model {
	dmg := func() entity.RolledDie {
		return entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0}
	}
	unit := func(id string, pos int) entity.Unit {
		return entity.Unit{ID: id, Position: pos, Attributes: map[string]core.Attribute{"health": {Name: "health", Base: 10}}}
	}
	// Spare units keep combat from ending when e1 dies.
	spare := func(id string, pos int) entity.Unit {
		return entity.Unit{ID: id, Position: pos, Attributes: map[string]core.Attribute{"health": {Name: "health", Base: 50}}}
	}
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:               model.CombatActive,
			DicePhase:           model.DicePhasePlayerCommand,
			RerollsRemaining:    2,
			PlayerUnits:         []entity.Unit{unit("A", 0), unit("B", 1), unit("C", 2), spare("spareP", 3)},
			EnemyUnits:          []entity.Unit{unit("e1", 0), spare("spareE", 1)},
			EnemyTargets:        map[string]string{"e1": "A"},
			EnemyDefenseTargets: map[string]string{},
			RolledDice:          map[string]entity.RolledDie{"A": dmg(), "B": dmg(), "C": dmg()},
			ActivatedDice:       map[string]bool{},
			PlayerTargets:       map[string]string{},
		},
	}
	m = m.startUndo()
	return m
}

// undoActivate drives a real DiceActivated -> Cmd -> ActionResolved round trip.
func undoActivate(t *testing.T, m Model, src, tgt string) Model {
	t.Helper()
	m, _ = m.Update(model.DieSelected{UnitID: src}) // through Update: undo replays the log
	m, cmd := m.Update(model.DiceActivated{SourceUnitID: src, TargetUnitID: tgt, Timestamp: 1000})
	if cmd == nil {
		t.Fatalf("activation %s->%s produced no cmd", src, tgt)
	}
	m, _ = m.Update(cmd())
	return m
}

func undoEnemyHP(m Model, id string) int {
	for _, u := range m.Combat.EnemyUnits {
		if u.ID == id {
			return u.Attributes["health"].Base
		}
	}
	return -1
}

func TestUndo_RestoresEnemyHealth(t *testing.T) {
	m := undoTestModel()
	m = undoActivate(t, m, "A", "e1")
	if got := undoEnemyHP(m, "e1"); got != 7 {
		t.Fatalf("e1 HP after attack = %d, want 7", got)
	}
	m, _ = m.Update(model.UndoRequested{})
	if got := undoEnemyHP(m, "e1"); got != 10 {
		t.Errorf("e1 HP after undo = %d, want 10", got)
	}
}

func TestUndo_RevivedEnemyKeepsTargets(t *testing.T) {
	m := undoTestModel()
	// E: a second enemy keeps the fight going after e1 dies.
	m.Combat.EnemyUnits = append(m.Combat.EnemyUnits, entity.CopyUnit(m.Combat.EnemyUnits[0], "e2"))
	m.Combat.EnemyUnits[0].Attributes["health"] = core.Attribute{Name: "health", Base: 3}
	m = m.startUndo()
	m = undoActivate(t, m, "A", "e1")
	if got := m.Combat.EnemyTargets["e1"]; got != "A" {
		t.Fatalf("EnemyTargets[e1] = %q after e1 died, want A kept (commitments are never pruned)", got)
	}
	m, _ = m.Update(model.UndoRequested{})
	if got := undoEnemyHP(m, "e1"); got != 3 {
		t.Errorf("e1 HP after undo = %d, want 3", got)
	}
	if got := m.Combat.EnemyTargets["e1"]; got != "A" {
		t.Errorf("EnemyTargets[e1] = %q, want A", got)
	}
}

func TestUndo_OneActionPerUndo(t *testing.T) {
	m := undoTestModel()
	m = undoActivate(t, m, "A", "e1")
	m = undoActivate(t, m, "B", "e1")
	if got := undoEnemyHP(m, "e1"); got != 4 {
		t.Fatalf("e1 HP after two attacks = %d, want 4", got)
	}

	m, _ = m.Update(model.UndoRequested{})
	if !m.Combat.ActivatedDice["A"] || m.Combat.ActivatedDice["B"] {
		t.Errorf("after first undo ActivatedDice = %v, want A only", m.Combat.ActivatedDice)
	}
	if got := undoEnemyHP(m, "e1"); got != 7 {
		t.Errorf("e1 HP after first undo = %d, want 7", got)
	}

	m, _ = m.Update(model.UndoRequested{})
	if m.Combat.ActivatedDice["A"] || m.Combat.ActivatedDice["B"] {
		t.Errorf("after second undo ActivatedDice = %v, want none", m.Combat.ActivatedDice)
	}
	if got := undoEnemyHP(m, "e1"); got != 10 {
		t.Errorf("e1 HP after second undo = %d, want 10", got)
	}
}

// Spec J: each reroll in a round is seeded by the rerolls used, so a second
// reroll with the same dice unlocked doesn't repeat the first.
func TestRerollClicked_SuccessiveRerollsDiffer(t *testing.T) {
	six := func(dt entity.DieType) entity.RolledDie {
		faces := make([]entity.DieFace, 6)
		for i := range faces {
			faces[i] = entity.DieFace{Type: dt, Value: i + 1}
		}
		return entity.RolledDie{Faces: faces}
	}
	m := commandModel()
	m.Combat.RolledDice = map[string]entity.RolledDie{"A": six(entity.DieDamage), "H": six(entity.DieHeal)}
	m.Combat.RerollsRemaining, m.Combat.InitialRerolls = 3, 3

	reroll := func(m Model) (Model, model.RerollRequested) {
		t.Helper()
		m, cmd := m.Update(model.RerollClicked{})
		if cmd == nil {
			t.Fatal("RerollClicked returned no Cmd")
		}
		r, ok := cmd().(model.RerollRequested)
		if !ok {
			t.Fatalf("got %T, want RerollRequested", cmd())
		}
		m, _ = m.Update(r)
		return m, r
	}
	m, first := reroll(m)
	_, second := reroll(m)
	if reflect.DeepEqual(first.Results, second.Results) {
		t.Errorf("second reroll repeated the first: %v", first.Results)
	}
}

func TestRoundStarted_StickyLocks(t *testing.T) {
	m := commandModel()
	m.Combat.PlayerUnits = slices.Clone(m.Combat.PlayerUnits)
	m.Combat.PlayerUnits[0].Die = entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3, Keywords: []entity.Keyword{entity.KeywordSticky}}}}
	got, _ := m.Update(model.RoundStarted{Round: 2, UnitRolls: map[string]int{"A": 0, "H": 0}})
	if !got.Combat.RolledDice["A"].Locked {
		t.Error("A rolled a sticky face: want it locked")
	}
	if got.Combat.RolledDice["H"].Locked {
		t.Error("H rolled a plain face: want it unlocked")
	}
}

func TestReroll_StickyLocks(t *testing.T) {
	m := commandModel()
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	a := m.Combat.RolledDice["A"]
	a.Faces = []entity.DieFace{{Type: entity.DieDamage, Value: 3}, {Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordSticky}}}
	m.Combat.RolledDice["A"] = a
	got, _ := m.Update(model.RerollRequested{Results: map[string]int{"A": 1, "H": 0}})
	if !got.Combat.RolledDice["A"].Locked {
		t.Error("A rerolled to a sticky face: want it locked")
	}
	if got.Combat.RolledDice["H"].Locked {
		t.Error("H rerolled to a plain face: want it unlocked")
	}
}

// rampageModel is selectedModel("A") with a 3-pip rampage side and a second
// enemy, so killing e1 doesn't end the fight.
func rampageModel() Model {
	m := selectedModel("A")
	m.Combat.EnemyUnits = append(slices.Clone(m.Combat.EnemyUnits), m.Combat.EnemyUnits[0])
	m.Combat.EnemyUnits[0] = setHealth(m.Combat.EnemyUnits[0], 3)
	m.Combat.EnemyUnits[1].ID = "e2"
	setFaceKeywords(&m, "A", entity.KeywordRampage)
	return m
}

func TestRampage_ReadiesDie(t *testing.T) {
	got := settle(rampageModel(), model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1})
	if got.Combat.RolledDice["A"].Fired || got.Combat.ActivatedDice["A"] {
		t.Fatalf("A's die fired %v, activated %v: want it ready again", got.Combat.RolledDice["A"].Fired, got.Combat.ActivatedDice["A"])
	}
	got, _ = got.Update(model.DieSelected{UnitID: "A"})
	if got.Combat.SelectedUnitID != "A" {
		t.Fatal("A's readied die is not selectable")
	}
	got = settle(got, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e2", Timestamp: 2})
	if e2 := findUnitByID(got.Combat, "e2"); e2.Attributes["health"].Base != 7 {
		t.Errorf("e2 hp = %d, want 7 after the second use", e2.Attributes["health"].Base)
	}
}

func TestRoundStarted_ClearsHistory(t *testing.T) {
	m := commandModel()
	m.Combat.History = []model.DieUse{{UnitID: "A", Pips: 3}}
	got, _ := m.Update(model.RoundStarted{Round: 2, UnitRolls: map[string]int{"A": 0, "H": 0}})
	if len(got.Combat.History) != 0 {
		t.Errorf("History = %+v, want empty", got.Combat.History)
	}
}

// multiUseModel is lockedModel with a second enemy, A's face 2-pip damage
// with keywords ks, and its undo base taken after the edits.
func multiUseModel(ks ...entity.Keyword) Model {
	m := lockedModel()
	m.Combat.EnemyUnits = append(slices.Clone(m.Combat.EnemyUnits), entity.Unit{
		ID: "e2", Position: 1,
		Attributes: map[string]core.Attribute{"health": {Name: "health", Base: 10, Min: 0}, "max_health": {Name: "max_health", Base: 10}},
	})
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	rd := m.Combat.RolledDice["A"]
	rd.Faces = []entity.DieFace{{Type: entity.DieDamage, Value: 2, Keywords: ks}}
	m.Combat.RolledDice["A"] = rd
	return m.startUndo()
}

// useDie selects src's die, activates it on tgt and folds the result.
func useDie(t *testing.T, m Model, src, tgt string) Model {
	t.Helper()
	m, _ = m.Update(model.DieSelected{UnitID: src})
	m, cmd := m.Update(model.DiceActivated{SourceUnitID: src, TargetUnitID: tgt, Timestamp: 1})
	if cmd == nil {
		t.Fatalf("use %s->%s rejected", src, tgt)
	}
	m, _ = m.Update(cmd())
	return m
}

func hpOf(m Model, id string) int {
	if u := findUnitByID(m.Combat, id); u != nil {
		return u.Attributes["health"].Base
	}
	return -1
}

func TestMultiUse_E15(t *testing.T) {
	start := multiUseModel(entity.KeywordDoubleUse)
	once := useDie(t, start, "A", "e1")
	if rd := once.Combat.RolledDice["A"]; rd.Fired || rd.Uses != 1 || once.Combat.ActivatedDice["A"] {
		t.Fatalf("after one use: fired %v uses %d activated %v, want unfired, 1, not activated", rd.Fired, rd.Uses, once.Combat.ActivatedDice["A"])
	}
	twice := useDie(t, once, "A", "e2")
	if rd := twice.Combat.RolledDice["A"]; !rd.Fired || rd.Uses != 2 || !twice.Combat.ActivatedDice["A"] {
		t.Fatalf("after two uses: fired %v uses %d, want fired, 2", rd.Fired, rd.Uses)
	}
	if hpOf(twice, "e1") != 8 || hpOf(twice, "e2") != 8 {
		t.Errorf("hp e1 %d e2 %d, want 8 and 8", hpOf(twice, "e1"), hpOf(twice, "e2"))
	}
	undone, _ := twice.Update(model.UndoRequested{})
	if rd := undone.Combat.RolledDice["A"]; rd.Fired || rd.Uses != 1 || hpOf(undone, "e2") != 10 || len(undone.Combat.History) != 1 {
		t.Errorf("one undo: fired %v uses %d e2 %d history %d, want unfired, 1, 10, 1", rd.Fired, rd.Uses, hpOf(undone, "e2"), len(undone.Combat.History))
	}
	undone, _ = undone.Update(model.UndoRequested{})
	if rd := undone.Combat.RolledDice["A"]; rd.Uses != 0 || hpOf(undone, "e1") != 10 || len(undone.Combat.History) != 0 {
		t.Errorf("two undos: uses %d e1 %d history %d, want 0, 10, 0", rd.Uses, hpOf(undone, "e1"), len(undone.Combat.History))
	}
}

func TestMultiUse_QuadUse(t *testing.T) {
	m := multiUseModel(entity.KeywordQuadUse)
	for i := range 4 {
		if m.Combat.RolledDice["A"].Fired {
			t.Fatalf("fired after %d uses", i)
		}
		m = useDie(t, m, "A", "e2")
	}
	if !m.Combat.RolledDice["A"].Fired {
		t.Error("not fired after 4 uses")
	}
}

func TestMultiUse_RampageResetsUses(t *testing.T) {
	m := multiUseModel(entity.KeywordDoubleUse, entity.KeywordRampage)
	m.Combat.EnemyUnits = slices.Clone(m.Combat.EnemyUnits)
	m.Combat.EnemyUnits[1].Attributes = map[string]core.Attribute{"health": {Name: "health", Base: 2, Min: 0}, "max_health": {Name: "max_health", Base: 10}}
	m = m.startUndo()
	m = useDie(t, m, "A", "e1")
	m = useDie(t, m, "A", "e2") // kills e2 on the final use
	if rd := m.Combat.RolledDice["A"]; rd.Fired || rd.Uses != 0 {
		t.Fatalf("after a rampage kill: fired %v uses %d, want ready with 0 uses", rd.Fired, rd.Uses)
	}
	m = useDie(t, m, "A", "e1")
	if m.Combat.RolledDice["A"].Fired {
		t.Error("fired after one of its 2 fresh uses")
	}
}

func TestMultiUse_CopycatGainsUses(t *testing.T) {
	m := multiUseModel(entity.KeywordCopycat)
	m.Combat.History = []model.DieUse{{UnitID: "H", Pips: 1, Keywords: []entity.Keyword{entity.KeywordDoubleUse}, TargetUnitID: "e1"}}
	m = m.startUndo()
	m = useDie(t, m, "A", "e1")
	if m.Combat.RolledDice["A"].Fired {
		t.Fatal("copycat die fired after one use: want the copied double use")
	}
	m = useDie(t, m, "A", "e1")
	if !m.Combat.RolledDice["A"].Fired {
		t.Error("copycat die not fired after two uses")
	}
}

func TestMultiUse_MandatoryAfterOneUse(t *testing.T) {
	m := multiUseModel(entity.KeywordDoubleUse, entity.KeywordMandatory)
	m = useDie(t, m, "A", "e1")
	if MandatoryUnused(m.Combat) != 1 {
		t.Errorf("MandatoryUnused = %d, want 1: one use left", MandatoryUnused(m.Combat))
	}
}

func TestMultiUse_OtherDieKeepsCount(t *testing.T) {
	m := multiUseModel(entity.KeywordDoubleUse)
	m = useDie(t, m, "A", "e1")
	m = useDie(t, m, "H", "A")
	if rd := m.Combat.RolledDice["A"]; rd.Uses != 1 || rd.Fired {
		t.Fatalf("after H's use: A uses %d fired %v, want 1 and unfired", rd.Uses, rd.Fired)
	}
	m = useDie(t, m, "A", "e1")
	if !m.Combat.RolledDice["A"].Fired {
		t.Error("A not fired after its 2 uses")
	}
}

func TestUnlockAll_KeepsPartlyUsedDieLocked(t *testing.T) {
	m := multiUseModel(entity.KeywordDoubleUse)
	m = useDie(t, m, "A", "e1")
	got, _ := m.Update(model.UnlockAllDiceRequested{})
	if !got.Combat.RolledDice["A"].Locked {
		t.Error("partly used A unlocked: it could be rerolled into a fresh face")
	}
}

// TestUnlockAll_UnderEndTurnPrompt: with nothing to undo, going back to
// rolling acts under the end-turn prompt and closes it.
func TestUnlockAll_UnderEndTurnPrompt(t *testing.T) {
	m := lockedModel()
	m.Combat.EndTurnConfirmPending = true
	m.Combat.UsableDiceRemaining = 2
	if m.Combat.RerollsRemaining <= 0 {
		t.Fatal("fixture: no rerolls")
	}
	got, _ := m.Update(model.UnlockAllDiceRequested{})
	if got.Combat.EndTurnConfirmPending {
		t.Error("the prompt is still up after going back to rolling")
	}
	if got.Combat.UsableDiceRemaining != 0 {
		t.Errorf("UsableDiceRemaining = %d, want 0 as when the prompt is canceled", got.Combat.UsableDiceRemaining)
	}
	for _, id := range []string{"A", "H"} {
		if got.Combat.RolledDice[id].Locked {
			t.Errorf("%s's die still locked", id)
		}
	}
}
