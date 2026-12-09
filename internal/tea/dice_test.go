package tea

import (
	"reflect"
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
				Dice: []entity.Die{{Faces: []entity.DieFace{
					{Type: entity.DieDamage, Value: 2},
					{Type: entity.DieDamage, Value: 2},
					{Type: entity.DieDamage, Value: 3},
					{Type: entity.DieDamage, Value: 4},
					{Type: entity.DieBlank, Value: 0},
					{Type: entity.DieBlank, Value: 0},
				}}},
			}},
		},
	}

	msg := model.RoundStarted{
		Round:     1,
		UnitRolls: map[string][]int{"unit1": {2}}, // face index 2 = value 3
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
	if rolled[0].Value() != 3 {
		t.Errorf("rolled[0].Value() = %d, want 3", rolled[0].Value())
	}
	if rolled[0].FaceIndex != 2 {
		t.Errorf("rolled[0].FaceIndex = %d, want 2", rolled[0].FaceIndex)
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

	msg := model.UnitDiceEffectsApplied{
		SourceUnitID: "player_cmd",
		Results: []model.DiceEffectResult{{
			TargetUnitID: "enemy",
			Effect:       entity.DieDamage,
			Value:        12,
			NewHealth:    46, // 12 damage - 8 shields = 4 to health, 50-4=46
			NewShields:   0,
		}},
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
	playerCmd := entity.Unit{
		ID:   "player_cmd",
		Tags: []core.Tag{"command"},
		Dice: []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}}},
	}

	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			PlayerUnits: []entity.Unit{playerCmd},
			Phase:       model.CombatActive,
			DicePhase:   model.DicePhasePlayerCommand,
			RolledDice: map[string][]entity.RolledDie{
				"player_cmd": {{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}, FaceIndex: 0, Locked: false}},
			},
		},
	}

	msg := model.DieLockToggled{UnitID: "player_cmd"}
	newM, _ := m.Update(msg)

	if !entity.IsUnitLocked(newM.Combat.RolledDice["player_cmd"]) {
		t.Error("die should be locked after toggle")
	}

	// Toggle again
	newM2, _ := newM.Update(msg)
	if entity.IsUnitLocked(newM2.Combat.RolledDice["player_cmd"]) {
		t.Error("die should be unlocked after second toggle")
	}
}

func TestHandleDieSelected(t *testing.T) {
	playerCmd := entity.Unit{
		ID:   "player_cmd",
		Tags: []core.Tag{"command"},
		Dice: []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}}},
	}

	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			PlayerUnits:    []entity.Unit{playerCmd},
			Phase:          model.CombatActive,
			DicePhase:      model.DicePhasePlayerCommand,
			SelectedUnitID: "",
			RolledDice: map[string][]entity.RolledDie{
				"player_cmd": {{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}, FaceIndex: 0}},
			},
			ActivatedDice: map[string]bool{"player_cmd": false},
		},
	}

	// Non-existent unit should be rejected
	msg := model.DieSelected{UnitID: "nonexistent"}
	newM, _ := m.Update(msg)

	if newM.Combat.SelectedUnitID != "" {
		t.Errorf("SelectedUnitID = %q, want empty (invalid unit should be rejected)", newM.Combat.SelectedUnitID)
	}

	// Valid unit should be accepted
	msg2 := model.DieSelected{UnitID: "player_cmd"}
	newM2, _ := m.Update(msg2)

	if newM2.Combat.SelectedUnitID != "player_cmd" {
		t.Errorf("SelectedUnitID = %q, want player_cmd", newM2.Combat.SelectedUnitID)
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
				{ID: "p1", Position: 0, Dice: []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}}}, Attributes: map[string]core.Attribute{"health": {Base: 10}}},
				{ID: "p2", Position: 1, Dice: []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 2}}}}, Attributes: map[string]core.Attribute{"health": {Base: 10}}},
			},
			RolledDice: map[string][]entity.RolledDie{
				"p1": {{Locked: true, Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0}},
				"p2": {{Locked: true, Faces: []entity.DieFace{{Type: entity.DieShield, Value: 2}}, FaceIndex: 0}},
			},
			ActivatedDice: map[string]bool{"p1": false, "p2": false},
			UndoStack:     []model.UndoSnapshot{{RerollsRemaining: 2}}, // Initial snapshot
		},
	}

	newM, _ := m.Update(model.UnlockAllDiceRequested{})

	if entity.IsUnitLocked(newM.Combat.RolledDice["p1"]) {
		t.Error("p1 die should be unlocked")
	}
	if entity.IsUnitLocked(newM.Combat.RolledDice["p2"]) {
		t.Error("p2 die should be unlocked")
	}
	// Undo stack should be unchanged
	if len(newM.Combat.UndoStack) != 1 {
		t.Errorf("undo stack should remain unchanged, got %d", len(newM.Combat.UndoStack))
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
				{ID: "p1", Position: 0, Dice: []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}}}, Attributes: map[string]core.Attribute{"health": {Base: 10}}},
				{ID: "p2", Position: 1, Dice: []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 2}}}}, Attributes: map[string]core.Attribute{"health": {Base: 10}}},
			},
			RolledDice: map[string][]entity.RolledDie{
				"p1": {{Locked: true, Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0}},
				"p2": {{Locked: true, Faces: []entity.DieFace{{Type: entity.DieShield, Value: 2}}, FaceIndex: 0}},
			},
			ActivatedDice: map[string]bool{"p1": true, "p2": false}, // p1 already activated
		},
	}

	newM, _ := m.Update(model.UnlockAllDiceRequested{})

	// p1 should remain locked (activated)
	if !entity.IsUnitLocked(newM.Combat.RolledDice["p1"]) {
		t.Error("activated die p1 should remain locked")
	}
	// p2 should be unlocked (not activated)
	if entity.IsUnitLocked(newM.Combat.RolledDice["p2"]) {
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
			RolledDice: map[string][]entity.RolledDie{
				"p1": {{Locked: true, Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0}},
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
					ID:       "player_cmd",
					Position: -1,
					Tags:     []core.Tag{"command"},
					Dice:     []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}}},
					Attributes: map[string]core.Attribute{
						"health": {Base: 100},
					},
				},
				{
					ID:       "no_dice_unit",
					Position: 0,
					// No Dice field - unit has no dice
					Attributes: map[string]core.Attribute{
						"health": {Base: 50},
					},
				},
			},
			EnemyUnits: []entity.Unit{
				{
					ID:       "enemy_cmd",
					Position: -1,
					Tags:     []core.Tag{"command"},
					Dice:     []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}}},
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
		UnitRolls: map[string][]int{"player_cmd": {0}, "enemy_cmd": {0}}, // No rolls for no_dice_unit
	}

	newM, _ := m.Update(msg)

	// No-dice unit should have no rolled dice
	if _, ok := newM.Combat.RolledDice["no_dice_unit"]; ok {
		t.Error("no_dice_unit should have no rolled dice entry")
	}

	// Other units should have rolled dice
	if _, ok := newM.Combat.RolledDice["player_cmd"]; !ok {
		t.Error("player_cmd should have rolled die")
	}
}

func TestComputeAITargets_NeverTargetsCommand(t *testing.T) {
	face := func(t entity.DieType) entity.DieFace { return entity.DieFace{Type: t, Value: 2} }
	rolled := func(ts ...entity.DieType) []entity.RolledDie {
		var out []entity.RolledDie
		for _, t := range ts {
			out = append(out, entity.RolledDie{Faces: []entity.DieFace{face(t)}})
		}
		return out
	}
	reg := func(id string) entity.Unit {
		return entity.Unit{ID: id, Attributes: map[string]core.Attribute{
			"health": {Name: "health", Base: 5}, "max_health": {Name: "max_health", Base: 8}}}
	}
	cmd := func(id string) entity.Unit { return entity.Unit{ID: id, Tags: []core.Tag{"command"}, Position: -1} }
	withDice := func(u entity.Unit, n int) entity.Unit {
		u.Dice = make([]entity.Die, n)
		return u
	}
	combat := model.CombatModel{
		PlayerUnits: []entity.Unit{cmd("pcmd"), reg("p1")},
		EnemyUnits:  []entity.Unit{withDice(reg("e1"), 1), withDice(cmd("ecmd"), 2)},
		RolledDice: map[string][]entity.RolledDie{
			"e1":   rolled(entity.DieDamage),
			"ecmd": rolled(entity.DieDamage, entity.DieHeal),
		},
	}
	for seed := int64(0); seed < 20; seed++ {
		msg := ComputeAITargets(combat, seed)().(model.AITargetsComputed)
		for src, dst := range msg.Targets {
			if dst == "pcmd" || dst == "ecmd" {
				t.Errorf("seed %d: %s targets command %s", seed, src, dst)
			}
		}
		for src, dst := range msg.DefenseTargets {
			if dst == "pcmd" || dst == "ecmd" {
				t.Errorf("seed %d: %s defends command %s", seed, src, dst)
			}
		}
		if msg.DefenseTargets["ecmd"] != "e1" {
			t.Errorf("seed %d: ecmd heal target = %q, want e1", seed, msg.DefenseTargets["ecmd"])
		}
	}
}

func TestHandleDiceEffectApplied_KillsLastEnemy_EndsCombat(t *testing.T) {
	regular := func(id string, hp int) entity.Unit {
		return entity.Unit{ID: id, Attributes: map[string]core.Attribute{"health": {Name: "health", Base: hp}}}
	}
	command := func(id string) entity.Unit { return entity.Unit{ID: id, Position: -1, Tags: []core.Tag{"command"}} }

	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:       model.CombatActive,
			DicePhase:   model.DicePhasePlayerCommand,
			PlayerUnits: []entity.Unit{command("player_cmd"), regular("p1", 8)},
			EnemyUnits:  []entity.Unit{regular("enemy1", 10), command("enemy_cmd")},
		},
	}

	// Dice effect kills the last enemy regular (health -> 0); the commander lives on.
	msg := model.UnitDiceEffectsApplied{
		SourceUnitID: "p1",
		Results: []model.DiceEffectResult{{
			TargetUnitID: "enemy1",
			Effect:       entity.DieDamage,
			Value:        10,
			NewHealth:    0,
			NewShields:   0,
		}},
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
	playerCmd := entity.Unit{
		ID:   "player_cmd",
		Dice: []entity.Die{{}},
	}
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:       model.CombatActive,
			DicePhase:   model.DicePhasePreview,
			PlayerUnits: []entity.Unit{playerCmd},
			RolledDice: map[string][]entity.RolledDie{
				// Empty Faces slice makes CurrentFace() return DieBlank
				"player_cmd": {{Faces: nil, FaceIndex: 0}},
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
	playerCmd := entity.Unit{
		ID:   "player_cmd",
		Dice: []entity.Die{{}},
	}
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:            model.CombatActive,
			DicePhase:        model.DicePhasePlayerCommand,
			PlayerUnits:      []entity.Unit{playerCmd},
			RerollsRemaining: 1,
			RolledDice: map[string][]entity.RolledDie{
				"player_cmd": {{Faces: blankFaces, FaceIndex: 0, Locked: false}},
			},
		},
	}

	_, cmd := m.Update(model.RerollRequested{Results: map[string][]int{"player_cmd": {0}}})

	// Should return PlayerCommandDone cmd to auto-advance
	if cmd == nil {
		t.Fatal("expected cmd to auto-advance, got nil")
	}
	if _, ok := cmd().(model.PlayerCommandDone); !ok {
		t.Error("expected PlayerCommandDone msg")
	}
}

// ===== Split-Activation Tests =====

func TestHandleDiceActivated_SplitActivation_DamageThenHeal(t *testing.T) {
	// Mixed-dice unit: 1 damage + 1 shield. First click enemy fires damage, second click ally fires shield.
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:     model.CombatActive,
			DicePhase: model.DicePhasePlayerCommand,
			PlayerUnits: []entity.Unit{
				{ID: "player_cmd", Position: -1, Tags: []core.Tag{"command"}, Dice: []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}}}, Attributes: map[string]core.Attribute{"health": {Base: 100}}},
				{ID: "p1", Position: 0, Dice: []entity.Die{
					{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 3}, {Type: entity.DieDamage, Value: 8}, {Type: entity.DieDamage, Value: 5}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}},
					{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 3}, {Type: entity.DieShield, Value: 2}, {Type: entity.DieShield, Value: 4}, {Type: entity.DieShield, Value: 3}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}},
				}, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
			EnemyUnits: []entity.Unit{
				{ID: "enemy_cmd", Position: -1, Tags: []core.Tag{"command"}, Attributes: map[string]core.Attribute{"health": {Base: 100}}},
				{ID: "enemy1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
			SelectedUnitID: "p1",
			RolledDice: map[string][]entity.RolledDie{
				"p1": {
					{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 3}, {Type: entity.DieDamage, Value: 8}, {Type: entity.DieDamage, Value: 5}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}, FaceIndex: 0, Locked: true, Fired: false},
					{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 3}, {Type: entity.DieShield, Value: 2}, {Type: entity.DieShield, Value: 4}, {Type: entity.DieShield, Value: 3}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}, FaceIndex: 0, Locked: true, Fired: false},
				},
			},
			ActivatedDice: map[string]bool{"p1": false},
			PlayerTargets: map[string]string{},
		},
	}

	// Click 1: target enemy -> damage die fires
	msg1 := model.DiceActivated{SourceUnitID: "p1", TargetUnitID: "enemy1", Timestamp: 1000}
	m1, cmd1 := m.Update(msg1)

	// Damage die should be fired, shield die should not
	dice1 := m1.Combat.RolledDice["p1"]
	if !dice1[0].Fired {
		t.Error("damage die should be Fired after targeting enemy")
	}
	if dice1[1].Fired {
		t.Error("shield die should NOT be Fired after targeting enemy")
	}

	// Should NOT be fully activated yet
	if m1.Combat.ActivatedDice["p1"] {
		t.Error("should not be fully activated after first click")
	}

	// Should have returned a Cmd (effect application)
	if cmd1 == nil {
		t.Fatal("expected effect cmd after first activation")
	}

	// Click 2: target ally -> shield die fires
	msg2 := model.DiceActivated{SourceUnitID: "p1", TargetUnitID: "p1", Timestamp: 2000}
	m2, cmd2 := m1.Update(msg2)

	dice2 := m2.Combat.RolledDice["p1"]
	if !dice2[0].Fired {
		t.Error("damage die should still be Fired")
	}
	if !dice2[1].Fired {
		t.Error("shield die should be Fired after targeting ally")
	}

	// NOW should be fully activated
	if !m2.Combat.ActivatedDice["p1"] {
		t.Error("should be fully activated after second click")
	}

	if cmd2 == nil {
		t.Fatal("expected effect cmd after second activation")
	}
}

func TestHandleDiceActivated_SplitActivation_UnitStaysSelected(t *testing.T) {
	// After first target click on mixed-dice unit, SelectedUnitID should persist.
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:     model.CombatActive,
			DicePhase: model.DicePhasePlayerCommand,
			PlayerUnits: []entity.Unit{
				{ID: "player_cmd", Position: -1, Tags: []core.Tag{"command"}, Dice: []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}}}, Attributes: map[string]core.Attribute{"health": {Base: 100}}},
				{ID: "p1", Position: 0, Dice: []entity.Die{
					{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 3}, {Type: entity.DieDamage, Value: 8}, {Type: entity.DieDamage, Value: 5}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}},
					{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 3}, {Type: entity.DieShield, Value: 2}, {Type: entity.DieShield, Value: 4}, {Type: entity.DieShield, Value: 3}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}},
				}, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
			EnemyUnits: []entity.Unit{
				{ID: "enemy1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
			SelectedUnitID: "p1",
			RolledDice: map[string][]entity.RolledDie{
				"p1": {
					{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 3}, {Type: entity.DieDamage, Value: 8}, {Type: entity.DieDamage, Value: 5}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}, FaceIndex: 0, Locked: true, Fired: false},
					{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 3}, {Type: entity.DieShield, Value: 2}, {Type: entity.DieShield, Value: 4}, {Type: entity.DieShield, Value: 3}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}, FaceIndex: 0, Locked: true, Fired: false},
				},
			},
			ActivatedDice: map[string]bool{"p1": false},
			PlayerTargets: map[string]string{},
		},
	}

	// Click enemy -> fires damage die only
	m1, _ := m.Update(model.DiceActivated{SourceUnitID: "p1", TargetUnitID: "enemy1", Timestamp: 1000})

	if m1.Combat.SelectedUnitID != "p1" {
		t.Errorf("SelectedUnitID = %q, want p1 (unit should stay selected for second target)", m1.Combat.SelectedUnitID)
	}
}

func TestHandleDiceActivated_SplitActivation_FullyDoneAfterBothTargets(t *testing.T) {
	// After both target clicks, ActivatedDice should be true and SelectedUnitID cleared.
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Combat: model.CombatModel{
			Phase:     model.CombatActive,
			DicePhase: model.DicePhasePlayerCommand,
			PlayerUnits: []entity.Unit{
				{ID: "player_cmd", Position: -1, Tags: []core.Tag{"command"}, Dice: []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}}}, Attributes: map[string]core.Attribute{"health": {Base: 100}}},
				{ID: "p1", Position: 0, Dice: []entity.Die{
					{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 3}, {Type: entity.DieDamage, Value: 8}, {Type: entity.DieDamage, Value: 5}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}},
					{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 3}, {Type: entity.DieShield, Value: 2}, {Type: entity.DieShield, Value: 4}, {Type: entity.DieShield, Value: 3}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}},
				}, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
			EnemyUnits: []entity.Unit{
				{ID: "enemy1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
			SelectedUnitID: "p1",
			RolledDice: map[string][]entity.RolledDie{
				"p1": {
					{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 3}, {Type: entity.DieDamage, Value: 8}, {Type: entity.DieDamage, Value: 5}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}, FaceIndex: 0, Locked: true, Fired: false},
					{Faces: []entity.DieFace{{Type: entity.DieShield, Value: 3}, {Type: entity.DieShield, Value: 2}, {Type: entity.DieShield, Value: 4}, {Type: entity.DieShield, Value: 3}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}, FaceIndex: 0, Locked: true, Fired: false},
				},
			},
			ActivatedDice: map[string]bool{"p1": false},
			PlayerTargets: map[string]string{},
		},
	}

	// Click 1: enemy
	m1, _ := m.Update(model.DiceActivated{SourceUnitID: "p1", TargetUnitID: "enemy1", Timestamp: 1000})
	// Click 2: ally
	m2, _ := m1.Update(model.DiceActivated{SourceUnitID: "p1", TargetUnitID: "p1", Timestamp: 2000})

	if !m2.Combat.ActivatedDice["p1"] {
		t.Error("ActivatedDice should be true after both targets clicked")
	}
	if m2.Combat.SelectedUnitID != "" {
		t.Errorf("SelectedUnitID = %q, want empty after full activation", m2.Combat.SelectedUnitID)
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
				{ID: "player_cmd", Position: -1, Tags: []core.Tag{"command"}, Dice: []entity.Die{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}}}, Attributes: map[string]core.Attribute{"health": {Base: 100}}},
			},
			EnemyUnits: []entity.Unit{
				{ID: "enemy1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
			SelectedUnitID: "player_cmd",
			RolledDice: map[string][]entity.RolledDie{
				"player_cmd": {
					{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 3}, {Type: entity.DieDamage, Value: 8}, {Type: entity.DieDamage, Value: 5}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}, FaceIndex: 0, Locked: true, Fired: false},
				},
			},
			ActivatedDice: map[string]bool{"player_cmd": false},
			PlayerTargets: map[string]string{},
		},
	}

	m1, cmd := m.Update(model.DiceActivated{SourceUnitID: "player_cmd", TargetUnitID: "enemy1", Timestamp: 1000})

	if !m1.Combat.ActivatedDice["player_cmd"] {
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
	dmg := func() []entity.RolledDie {
		return []entity.RolledDie{{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0}}
	}
	unit := func(id string, pos int) entity.Unit {
		return entity.Unit{ID: id, Position: pos, Attributes: map[string]core.Attribute{"health": {Name: "health", Base: 10}}}
	}
	// Command units keep combat from ending when e1 dies.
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
			PlayerUnits:         []entity.Unit{unit("A", 0), unit("B", 1), unit("C", 2), cmdUnit("pcmd")},
			EnemyUnits:          []entity.Unit{unit("e1", 0), cmdUnit("ecmd")},
			EnemyTargets:        map[string]string{"e1": "A"},
			EnemyDefenseTargets: map[string]string{},
			RolledDice:          map[string][]entity.RolledDie{"A": dmg(), "B": dmg(), "C": dmg()},
			ActivatedDice:       map[string]bool{},
			PlayerTargets:       map[string]string{},
		},
	}
	m.Combat.UndoStack = []model.UndoSnapshot{createUndoSnapshot(m.Combat)}
	return m
}

// undoActivate drives a real DiceActivated -> Cmd -> UnitDiceEffectsApplied round trip.
func undoActivate(t *testing.T, m Model, src, tgt string) Model {
	t.Helper()
	m.Combat.SelectedUnitID = src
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
	// E: a second enemy regular keeps the fight going after e1 dies.
	m.Combat.EnemyUnits = append(m.Combat.EnemyUnits, entity.CopyUnit(m.Combat.EnemyUnits[0], "e2"))
	m.Combat.EnemyUnits[0].Attributes["health"] = core.Attribute{Name: "health", Base: 3}
	m.Combat.UndoStack = []model.UndoSnapshot{createUndoSnapshot(m.Combat)}
	m = undoActivate(t, m, "A", "e1")
	if _, ok := m.Combat.EnemyTargets["e1"]; ok {
		t.Fatal("expected dead e1 target to be pruned")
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
	six := func(dt entity.DieType) []entity.RolledDie {
		faces := make([]entity.DieFace, 6)
		for i := range faces {
			faces[i] = entity.DieFace{Type: dt, Value: i + 1}
		}
		return []entity.RolledDie{{Faces: faces}}
	}
	m := commandModel()
	m.Combat.RolledDice = map[string][]entity.RolledDie{"A": six(entity.DieDamage), "H": six(entity.DieHeal)}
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
