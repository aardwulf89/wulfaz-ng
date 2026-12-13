package tea

import (
	"slices"
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// ===== Shield Expiration Tests =====

func TestRoundEnded_ShieldExpiration(t *testing.T) {
	m := Model{
		Version: 1,
		Seed:    42,
		Combat: model.CombatModel{
			Phase:     model.CombatActive,
			DicePhase: model.DicePhaseRoundEnd,
			Round:     1,
			PlayerUnits: []entity.Unit{
				{
					ID:       "player1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health":  {Base: 50},
						"shields": {Base: 8}, // Should expire
					},
				},
			},
			EnemyUnits: []entity.Unit{
				{ID: "enemy1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}, "shields": {Base: 20}}}, // Should expire
			},
		},
	}

	newM, _ := m.Update(model.RoundEnded{})

	// All shields should be 0
	for _, u := range newM.Combat.PlayerUnits {
		if s, ok := u.Attributes["shields"]; ok && s.Base != 0 {
			t.Errorf("%s shields = %d, want 0", u.ID, s.Base)
		}
	}
	for _, u := range newM.Combat.EnemyUnits {
		if s, ok := u.Attributes["shields"]; ok && s.Base != 0 {
			t.Errorf("%s shields = %d, want 0", u.ID, s.Base)
		}
	}

	// Round should increment immediately
	if newM.Combat.Round != 2 {
		t.Errorf("Round = %d, want 2", newM.Combat.Round)
	}
}

// ===== Combat Loop Tests =====

func TestCombatStarted_TriggersFirstRound(t *testing.T) {
	m := Model{
		Version: 1,
		Phase:   model.PhaseInterCombat,
		Seed:    42,
	}

	combat := model.CombatModel{
		Phase: model.CombatActive,
		PlayerUnits: []entity.Unit{
			{
				ID:       "player1",
				Position: 0,
				Die:      entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 8}, {Type: entity.DieDamage, Value: 12}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}},
				Attributes: map[string]core.Attribute{
					"health": {Base: 100},
				},
			},
		},
		EnemyUnits: []entity.Unit{
			{
				ID:       "enemy1",
				Position: 0,
				Die:      entity.Die{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 5}, {Type: entity.DieDamage, Value: 8}, {Type: entity.DieDamage, Value: 12}, {Type: entity.DieBlank, Value: 0}, {Type: entity.DieBlank, Value: 0}}},
				Attributes: map[string]core.Attribute{
					"health": {Base: 100},
				},
			},
		},
	}

	msg := model.CombatStarted{Combat: combat}
	newM, cmd := m.Update(msg)

	if newM.Phase != model.PhaseCombat {
		t.Errorf("Phase = %v, want PhaseCombat", newM.Phase)
	}
	if newM.FightNumber != 1 {
		t.Errorf("FightNumber = %d, want 1", newM.FightNumber)
	}

	// Should return StartNextRound cmd
	if cmd == nil {
		t.Fatal("expected cmd for first round")
	}
	result := cmd()
	if _, ok := result.(model.RoundStarted); !ok {
		t.Errorf("expected RoundStarted, got %T", result)
	}
}

func TestCheckCombatEnd_MutualWipeIsWin(t *testing.T) {
	dead := func(id string) entity.Unit {
		return entity.Unit{ID: id, Attributes: map[string]core.Attribute{"health": {Base: 0}}}
	}
	m := Model{Combat: model.CombatModel{
		Phase:       model.CombatActive,
		PlayerUnits: []entity.Unit{dead("p1")},
		EnemyUnits:  []entity.Unit{dead("e1")},
	}}
	if got := m.checkCombatEnd(); got != model.VictorPlayer {
		t.Errorf("checkCombatEnd() = %v, want VictorPlayer", got)
	}
}

func TestCheckCombatEnd_Outcomes(t *testing.T) {
	unit := func(id string, hp int) entity.Unit {
		return entity.Unit{ID: id, Attributes: map[string]core.Attribute{"health": {Base: hp}}}
	}
	tests := []struct {
		name    string
		player  []entity.Unit
		enemy   []entity.Unit
		victory model.Victor
	}{
		{"both alive", []entity.Unit{unit("p1", 5)}, []entity.Unit{unit("e1", 5)}, model.VictorNone},
		{"enemy wiped", []entity.Unit{unit("p1", 5)}, []entity.Unit{unit("e1", 0)}, model.VictorPlayer},
		{"player wiped", []entity.Unit{unit("p1", 0)}, []entity.Unit{unit("e1", 5)}, model.VictorEnemy},
		{"mutual wipe - player wins", []entity.Unit{unit("p1", 0)}, []entity.Unit{unit("e1", 0)}, model.VictorPlayer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := Model{Combat: model.CombatModel{Phase: model.CombatActive, PlayerUnits: tt.player, EnemyUnits: tt.enemy}}
			if got := m.checkCombatEnd(); got != tt.victory {
				t.Errorf("checkCombatEnd() = %v, want %v", got, tt.victory)
			}
		})
	}
}

func TestEnemyExecution_AppliesDamage(t *testing.T) {
	m := Model{
		Version: 1,
		Combat: model.CombatModel{
			Phase:               model.CombatActive,
			DicePhase:           model.DicePhaseExecution,
			EnemyTargets:        map[string]string{"enemy1": "player1"},
			EnemyDefenseTargets: map[string]string{},
			PlayerUnits: []entity.Unit{
				{
					ID:       "player1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health": {Base: 100},
					},
				},
			},
			EnemyUnits: []entity.Unit{
				{
					ID:       "enemy1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health": {Base: 50},
					},
				},
			},
		},
	}

	msg := model.ActionResolved{
		SourceUnitID: "enemy1",
		Events: []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "player1", Value: 20},
		},
		Timestamp: 1000,
	}

	newM, _ := m.Update(msg)

	// Check damage applied to player1
	for _, u := range newM.Combat.PlayerUnits {
		if u.ID == "player1" {
			if u.Attributes["health"].Base != 80 {
				t.Errorf("player1 health = %d, want 80", u.Attributes["health"].Base)
			}
		}
	}
}

func TestEnemyExecution_VictoryCheck(t *testing.T) {
	m := Model{
		Version: 1,
		Combat: model.CombatModel{
			Phase:               model.CombatActive,
			DicePhase:           model.DicePhaseExecution,
			EnemyTargets:        map[string]string{"enemy1": "player1"},
			EnemyDefenseTargets: map[string]string{},
			PlayerUnits: []entity.Unit{
				{ID: "player1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 3}}}, // last player unit
			},
			EnemyUnits: []entity.Unit{
				{ID: "enemy1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
		},
	}

	msg := model.ActionResolved{
		SourceUnitID: "enemy1",
		Events: []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "player1", Value: 3},
		},
		Timestamp: 0, // unscheduled; presented kills are gated (see presentation_test.go)
	}

	newM, cmd := m.Update(msg)

	// Defeat detected immediately during execution (not deferred)
	if newM.Combat.Phase != model.CombatResolved {
		t.Errorf("Combat.Phase = %v, want CombatResolved", newM.Combat.Phase)
	}
	if newM.Combat.Victor != "enemy" {
		t.Errorf("Victor = %s, want enemy", newM.Combat.Victor)
	}
	if cmd == nil {
		t.Fatal("expected CombatEnded cmd, got nil")
	}
	if ended, ok := cmd().(model.CombatEnded); !ok || ended.Victor != model.VictorEnemy {
		t.Errorf("expected CombatEnded{VictorEnemy}, got %T", cmd())
	}
}

// ===== Execution Complete Tests =====

func TestExecutionComplete_TransitionsToRoundEnd(t *testing.T) {
	m := Model{
		Version: 1,
		Phase:   model.PhaseCombat,
		Seed:    42,
		Combat: model.CombatModel{
			Phase:     model.CombatActive,
			DicePhase: model.DicePhaseExecution,
			Round:     1,
			PlayerUnits: []entity.Unit{
				{ID: "player1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
			EnemyUnits: []entity.Unit{
				{ID: "enemy1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
		},
	}

	// ExecutionComplete should transition to RoundEnd
	m1, cmd1 := m.Update(model.ExecutionComplete{})
	if m1.Combat.DicePhase != model.DicePhaseRoundEnd {
		t.Errorf("after ExecutionComplete: DicePhase = %v, want DicePhaseRoundEnd", m1.Combat.DicePhase)
	}
	if cmd1 == nil {
		t.Fatal("expected RoundEnded cmd, got nil")
	}

	// Process the RoundEnded
	msg1 := cmd1()
	if _, ok := msg1.(model.RoundEnded); !ok {
		t.Fatalf("expected RoundEnded, got %T", msg1)
	}

	m2, _ := m1.Update(msg1)
	if m2.Combat.Round != 2 {
		t.Errorf("Round = %d, want 2", m2.Combat.Round)
	}
}

// ===== Enemy Defense Results Tests =====

func TestEnemyExecution_DefenseResults(t *testing.T) {
	// Enemy shield/heal dice should apply to enemy allies via ActionResolved.
	m := Model{
		Version: 1,
		Combat: model.CombatModel{
			Phase:               model.CombatActive,
			DicePhase:           model.DicePhaseExecution,
			EnemyTargets:        map[string]string{},
			EnemyDefenseTargets: map[string]string{"enemy2": "enemy1"},
			PlayerUnits: []entity.Unit{
				{
					ID:       "player1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health": {Base: 100},
					},
				},
			},
			EnemyUnits: []entity.Unit{
				{
					ID:       "enemy2",
					Position: 1,
					Attributes: map[string]core.Attribute{
						"health":     {Base: 80},
						"max_health": {Base: 100},
					},
				},
				{
					ID:       "enemy1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health":  {Base: 40},
						"shields": {Base: 0},
					},
				},
			},
		},
	}

	msg := model.ActionResolved{
		SourceUnitID: "enemy2",
		Events: []model.Event{
			{Kind: model.EventShielded, TargetUnitID: "enemy1", Value: 5},
			{Kind: model.EventHealed, TargetUnitID: "enemy2", Value: 10},
		},
		Timestamp: 1000,
	}

	newM, _ := m.Update(msg)

	// Check shields applied to enemy1
	for _, u := range newM.Combat.EnemyUnits {
		if u.ID == "enemy1" {
			if u.Attributes["shields"].Base != 5 {
				t.Errorf("enemy1 shields = %d, want 5", u.Attributes["shields"].Base)
			}
		}
		if u.ID == "enemy2" {
			if u.Attributes["health"].Base != 90 {
				t.Errorf("enemy2 health = %d, want 90", u.Attributes["health"].Base)
			}
		}
	}
}

// ===== Enemy ResolveAction Tests =====

// attrBase is unit id's attribute name in c, 0 when either is missing.
func attrBase(c model.CombatModel, id, name string) int {
	for _, u := range slices.Concat(c.PlayerUnits, c.EnemyUnits) {
		if u.ID == id {
			return u.Attributes[name].Base
		}
	}
	return 0
}

func TestResolveAction_EnemyDamageWithShieldAbsorption(t *testing.T) {
	combat := model.CombatModel{
		PlayerUnits: []entity.Unit{
			{
				ID: "player1",
				Attributes: map[string]core.Attribute{
					"health":  {Base: 50},
					"shields": {Base: 3},
				},
			},
		},
		EnemyUnits: []entity.Unit{
			{
				ID: "enemy1",
				Attributes: map[string]core.Attribute{
					"health": {Base: 40},
				},
			},
		},
		RolledDice: map[string]entity.RolledDie{
			"enemy1": {Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 5}}, FaceIndex: 0},
		},
		EnemyTargets:        map[string]string{"enemy1": "player1"},
		EnemyDefenseTargets: map[string]string{},
	}

	result := ResolveAction(combat, resolve.EnemyAction(combat, "enemy1"), 1000)().(model.ActionResolved)
	after := resolve.Apply(combat, result.Events)

	if result.SourceUnitID != "enemy1" {
		t.Errorf("SourceUnitID = %s, want enemy1", result.SourceUnitID)
	}
	if len(result.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(result.Events))
	}
	r := result.Events[0]
	if r.TargetUnitID != "player1" {
		t.Errorf("TargetUnitID = %s, want player1", r.TargetUnitID)
	}
	if r.ShieldAbsorbed != 3 {
		t.Errorf("ShieldAbsorbed = %d, want 3", r.ShieldAbsorbed)
	}
	if got := attrBase(after, "player1", "shields"); got != 0 {
		t.Errorf("shields after = %d, want 0", got)
	}
	if got := attrBase(after, "player1", "health"); got != 48 {
		t.Errorf("health after = %d, want 48", got)
	}
}

func TestResolveAction_EnemyHealCappedAtMaxHealth(t *testing.T) {
	combat := model.CombatModel{
		EnemyUnits: []entity.Unit{
			{
				ID: "enemy1",
				Attributes: map[string]core.Attribute{
					"health":     {Base: 45},
					"max_health": {Base: 50},
				},
			},
		},
		RolledDice: map[string]entity.RolledDie{
			"enemy1": {Faces: []entity.DieFace{{Type: entity.DieHeal, Value: 10}}, FaceIndex: 0},
		},
		EnemyTargets:        map[string]string{},
		EnemyDefenseTargets: map[string]string{"enemy1": "enemy1"},
	}

	result := ResolveAction(combat, resolve.EnemyAction(combat, "enemy1"), 1000)().(model.ActionResolved)
	after := resolve.Apply(combat, result.Events)

	if len(result.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(result.Events))
	}
	if got := attrBase(after, "enemy1", "health"); got != 50 {
		t.Errorf("health after = %d, want 50 (capped at max_health)", got)
	}
}

func TestResolveAction_EnemyOnlyDamageDice(t *testing.T) {
	combat := model.CombatModel{
		PlayerUnits: []entity.Unit{
			{
				ID: "player1",
				Attributes: map[string]core.Attribute{
					"health": {Base: 100},
				},
			},
		},
		EnemyUnits: []entity.Unit{
			{
				ID: "enemy1",
				Attributes: map[string]core.Attribute{
					"health": {Base: 40},
				},
			},
		},
		RolledDice: map[string]entity.RolledDie{
			"enemy1": {Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, FaceIndex: 0},
		},
		EnemyTargets:        map[string]string{"enemy1": "player1"},
		EnemyDefenseTargets: map[string]string{},
	}

	result := ResolveAction(combat, resolve.EnemyAction(combat, "enemy1"), 1000)().(model.ActionResolved)
	after := resolve.Apply(combat, result.Events)

	if len(result.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(result.Events))
	}
	// The die: 3 dmg -> 97 HP
	if got := attrBase(after, "player1", "health"); got != 97 {
		t.Errorf("health after = %d, want 97", got)
	}
}

func TestResolveAction_EnemyOnlyHealDice(t *testing.T) {
	combat := model.CombatModel{
		EnemyUnits: []entity.Unit{
			{
				ID: "e0",
				Attributes: map[string]core.Attribute{
					"health":     {Base: 80},
					"max_health": {Base: 100},
				},
			},
		},
		RolledDice: map[string]entity.RolledDie{
			"e0": {Faces: []entity.DieFace{{Type: entity.DieHeal, Value: 5}}, FaceIndex: 0},
		},
		EnemyTargets:        map[string]string{},
		EnemyDefenseTargets: map[string]string{"e0": "e0"},
	}

	result := ResolveAction(combat, resolve.EnemyAction(combat, "e0"), 1000)().(model.ActionResolved)
	after := resolve.Apply(combat, result.Events)

	if len(result.Events) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(result.Events))
	}
	if result.Events[0].Kind != model.EventHealed {
		t.Errorf("Kind = %v, want heal", result.Events[0].Kind)
	}
	if got := attrBase(after, "e0", "health"); got != 85 {
		t.Errorf("health after = %d, want 85", got)
	}
}

// ===== Dead Unit Target Pruning Tests =====

func TestPruneDeadTargets(t *testing.T) {
	alive := func(id string) entity.Unit {
		return entity.Unit{ID: id, Attributes: map[string]core.Attribute{"health": {Base: 10}}}
	}
	dead := func(id string) entity.Unit {
		return entity.Unit{ID: id, Attributes: map[string]core.Attribute{"health": {Base: 0}}}
	}

	tests := []struct {
		name    string
		targets map[string]string
		sources []entity.Unit
		dests   []entity.Unit
		want    map[string]string
	}{
		{
			name:    "empty map unchanged",
			targets: map[string]string{},
			sources: []entity.Unit{alive("s1")},
			dests:   []entity.Unit{alive("d1")},
			want:    map[string]string{},
		},
		{
			name:    "all alive unchanged",
			targets: map[string]string{"s1": "d1", "s2": "d2"},
			sources: []entity.Unit{alive("s1"), alive("s2")},
			dests:   []entity.Unit{alive("d1"), alive("d2")},
			want:    map[string]string{"s1": "d1", "s2": "d2"},
		},
		{
			name:    "dead source removed",
			targets: map[string]string{"alive1": "dest1", "dead1": "dest2"},
			sources: []entity.Unit{alive("alive1"), dead("dead1")},
			dests:   []entity.Unit{alive("dest1"), alive("dest2")},
			want:    map[string]string{"alive1": "dest1"},
		},
		{
			name:    "dead dest removed",
			targets: map[string]string{"src1": "alive1", "src2": "dead1"},
			sources: []entity.Unit{alive("src1"), alive("src2")},
			dests:   []entity.Unit{alive("alive1"), dead("dead1")},
			want:    map[string]string{"src1": "alive1"},
		},
		{
			name:    "both dead clears all",
			targets: map[string]string{"dead1": "dead2"},
			sources: []entity.Unit{dead("dead1")},
			dests:   []entity.Unit{dead("dead2")},
			want:    map[string]string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pruneDeadTargets(tt.targets, tt.sources, tt.dests)
			if len(got) != len(tt.want) {
				t.Fatalf("len = %d, want %d; got %v", len(got), len(tt.want), got)
			}
			for k, v := range tt.want {
				if got[k] != v {
					t.Errorf("got[%q] = %q, want %q", k, got[k], v)
				}
			}
		})
	}
}

func TestEnemyExecution_SkipsDeadSource(t *testing.T) {
	// Bug 1: Dead enemy (killed during player command) should not execute.
	// enemy1 is dead (HP=0) but has a target entry. After processing any
	// ActionResolved, pruning should remove enemy1's entry so
	// advanceEnemyExecution skips it.
	m := Model{
		Version: 1,
		Combat: model.CombatModel{
			Phase:     model.CombatActive,
			DicePhase: model.DicePhaseExecution,
			EnemyTargets: map[string]string{
				"enemy1": "player1", // enemy1 is dead, should be pruned
				"enemy2": "player1", // enemy2 is alive, should execute
			},
			EnemyDefenseTargets: map[string]string{},
			PlayerUnits: []entity.Unit{
				{
					ID:       "player1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health": {Base: 50},
					},
				},
			},
			EnemyUnits: []entity.Unit{
				{
					ID:       "enemy1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health": {Base: 0}, // Dead!
					},
				},
				{
					ID:       "enemy2",
					Position: 1,
					Attributes: map[string]core.Attribute{
						"health": {Base: 30},
					},
				},
			},
		},
	}

	// Simulate enemy2 executing (which triggers pruning). enemy2 deals 5 damage to player1.
	msg := model.ActionResolved{
		SourceUnitID: "enemy2",
		Events: []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "player1", Value: 5},
		},
		Timestamp: 1000,
	}

	newM, _ := m.Update(msg)

	// enemy1's target entry should have been pruned (dead source).
	// enemy2→player1 survives (both alive).
	if _, ok := newM.Combat.EnemyTargets["enemy1"]; ok {
		t.Error("dead enemy1 should be pruned from EnemyTargets")
	}
	if len(newM.Combat.EnemyTargets) != 1 {
		t.Errorf("EnemyTargets len = %d, want 1", len(newM.Combat.EnemyTargets))
	}
}

func TestEnemyExecution_SkipsDeadTarget_ChainKill(t *testing.T) {
	// Bug 2: enemy1 kills player1, then enemy2 should not target the dead player1.
	// After enemy1's results are applied, pruning removes enemy2→player1 entry.
	m := Model{
		Version: 1,
		Combat: model.CombatModel{
			Phase:     model.CombatActive,
			DicePhase: model.DicePhaseExecution,
			EnemyTargets: map[string]string{
				"enemy1": "player1", // enemy1 just killed player1
				"enemy2": "player1", // enemy2 also targets player1 — should be pruned
			},
			EnemyDefenseTargets: map[string]string{},
			PlayerUnits: []entity.Unit{
				{
					ID:       "player1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health": {Base: 10}, // Will die from enemy1's attack
					},
				},
				{ID: "player2", Position: 2, Attributes: map[string]core.Attribute{"health": {Base: 50}}}, // survivor keeps the fight going
			},
			EnemyUnits: []entity.Unit{
				{
					ID:       "enemy1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health": {Base: 40},
					},
				},
				{
					ID:       "enemy2",
					Position: 1,
					Attributes: map[string]core.Attribute{
						"health": {Base: 30},
					},
				},
			},
		},
	}

	// enemy1's effects kill player1 (HP 10 → 0)
	msg := model.ActionResolved{
		SourceUnitID: "enemy1",
		Events: []model.Event{
			{Kind: model.EventDamaged, TargetUnitID: "player1", Value: 10},
		},
		Timestamp: 1000,
	}

	newM, cmd := m.Update(msg)

	// Both entries pruned: enemy1→player1 (dead dest) and enemy2→player1 (dead dest).
	if len(newM.Combat.EnemyTargets) != 0 {
		t.Errorf("EnemyTargets len = %d, want 0; got %v", len(newM.Combat.EnemyTargets), newM.Combat.EnemyTargets)
	}

	// With no targets left, execution should transition to DicePhaseRoundEnd.
	if cmd != nil {
		t.Errorf("expected nil cmd (all remaining targets pruned), got non-nil")
	}
	if newM.Combat.DicePhase != model.DicePhaseRoundEnd {
		t.Errorf("DicePhase = %v, want DicePhaseRoundEnd", newM.Combat.DicePhase)
	}
}

func TestEnemyExecution_SkipsDeadDefenseTarget(t *testing.T) {
	// Bug 2 (defense variant): enemy2 has heal targeting dead enemy1.
	// Pruning should remove the entry.
	m := Model{
		Version: 1,
		Combat: model.CombatModel{
			Phase:               model.CombatActive,
			DicePhase:           model.DicePhaseExecution,
			EnemyTargets:        map[string]string{},
			EnemyDefenseTargets: map[string]string{"enemy2": "enemy1"},
			PlayerUnits: []entity.Unit{
				{
					ID:       "player1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health": {Base: 100},
					},
				},
			},
			EnemyUnits: []entity.Unit{
				{
					ID:       "enemy2",
					Position: 1,
					Attributes: map[string]core.Attribute{
						"health": {Base: 100},
					},
				},
				{
					ID:       "enemy1",
					Position: 0,
					Attributes: map[string]core.Attribute{
						"health": {Base: 0}, // Dead!
					},
				},
			},
		},
	}

	// Process a no-op ActionResolved to trigger pruning
	msg := model.ActionResolved{
		SourceUnitID: "enemy2",
		Events:       nil,
		Timestamp:    1000,
	}

	newM, _ := m.Update(msg)

	if len(newM.Combat.EnemyDefenseTargets) != 0 {
		t.Errorf("EnemyDefenseTargets len = %d, want 0; got %v",
			len(newM.Combat.EnemyDefenseTargets), newM.Combat.EnemyDefenseTargets)
	}
}
