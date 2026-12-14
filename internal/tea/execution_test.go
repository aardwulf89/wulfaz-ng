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
			DicePhase: model.DicePhaseRoundEnd, // since Q4 only round end sends it
			Round:     1,
			PlayerUnits: []entity.Unit{
				{ID: "player1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
			EnemyUnits: []entity.Unit{
				{ID: "enemy1", Position: 0, Attributes: map[string]core.Attribute{"health": {Base: 50}}},
			},
		},
	}

	// ExecutionComplete stays at RoundEnd and asks for RoundEnded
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
	if len(presentedEvents(result.Events)) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(result.Events))
	}
	r := presentedEvents(result.Events)[0]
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

	if len(presentedEvents(result.Events)) != 1 {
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

	if len(presentedEvents(result.Events)) != 1 {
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

	if len(presentedEvents(result.Events)) != 1 {
		t.Fatalf("len(Events) = %d, want 1", len(result.Events))
	}
	if presentedEvents(result.Events)[0].Kind != model.EventHealed {
		t.Errorf("Kind = %v, want heal", presentedEvents(result.Events)[0].Kind)
	}
	if got := attrBase(after, "e0", "health"); got != 85 {
		t.Errorf("health after = %d, want 85", got)
	}
}

// ===== Dead Unit Target Pruning Tests =====

// execModel is commandModel in the enemy phase with heroes A, H, Z (10 hp)
// and enemies e1, e2 (10 hp), each with a 3-pip damage side. targets commits
// the enemies' attacks.
func execModel(targets map[string]string) Model {
	m := commandModel()
	m.Combat.DicePhase = model.DicePhaseExecution
	z := setHealth(m.Combat.PlayerUnits[1], 10)
	z.ID = "Z"
	m.Combat.PlayerUnits = append(slices.Clone(m.Combat.PlayerUnits), z)
	e2 := setHealth(m.Combat.EnemyUnits[0], 10)
	e2.ID = "e2"
	m.Combat.EnemyUnits = append(slices.Clone(m.Combat.EnemyUnits), e2)
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	for _, id := range []string{"e1", "e2"} {
		m.Combat.RolledDice[id] = entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 3}}, Locked: true}
	}
	m.Combat.EnemyTargets = targets
	return m
}

// runExecution plays the enemy phase from its first click and returns the
// end Model and every ActionResolved it produced.
func runExecution(m Model) (Model, []model.ActionResolved) {
	r := NewRuntime(m)
	var got []model.ActionResolved
	r.SetObserver(func(msg model.Msg) {
		if ar, ok := msg.(model.ActionResolved); ok {
			got = append(got, ar)
		}
	})
	r.dispatch(model.ExecutionAdvanceClicked{Timestamp: 1})
	return r.Model(), got
}

func TestEnemyExecution_E21(t *testing.T) {
	m := execModel(map[string]string{"e1": "A", "e2": "H"})
	m.Combat.EnemyUnits[0] = setHealth(m.Combat.EnemyUnits[0], 0) // the heroes killed e1
	m.Combat.PlayerUnits[1] = withAttribute(m.Combat.PlayerUnits[1], "shields", core.Attribute{Name: "shields", Base: 3})
	got, acts := runExecution(m)
	if len(acts) != 1 || acts[0].SourceUnitID != "e2" {
		t.Fatalf("actions = %+v, want one from e2", acts)
	}
	if ev := presentedEvents(acts[0].Events); len(ev) != 1 || ev[0].TargetUnitID != "H" || ev[0].ShieldAbsorbed != 3 {
		t.Errorf("e2's events = %+v, want 3 on H, all absorbed", ev)
	}
	if hp := findUnitByID(got.Combat, "H").Attributes["health"].Base; hp != 10 {
		t.Errorf("H hp = %d, want 10", hp)
	}
	if len(got.Combat.EnemyTargets) != 2 {
		t.Errorf("EnemyTargets = %v, want both entries kept", got.Combat.EnemyTargets)
	}
	if !got.Combat.RolledDice["e2"].Fired {
		t.Error("e2 acted: want its die fired")
	}
}

func TestEnemyExecution_DeadTargetSlot(t *testing.T) {
	m := execModel(map[string]string{"e1": "H", "e2": "H"})
	m.Combat.RolledDice["e1"] = entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 20}}, Locked: true}
	m.Combat.RolledDice["e2"] = entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordCleave}}}, Locked: true}
	got, acts := runExecution(m)
	if len(acts) != 2 {
		t.Fatalf("actions = %+v, want two", acts)
	}
	for _, ev := range acts[1].Events {
		if ev.TargetUnitID == "H" {
			t.Errorf("e2 hit dead H: %+v", ev)
		}
	}
	for id, want := range map[string]int{"A": 8, "Z": 8} {
		if hp := findUnitByID(got.Combat, id).Attributes["health"].Base; hp != want {
			t.Errorf("%s hp = %d, want %d", id, hp, want)
		}
	}
}

func TestEnemyExecution_DeadSourceInert(t *testing.T) {
	m := execModel(map[string]string{"e1": "A", "e2": "A"})
	m.Combat.EnemyUnits[0] = setHealth(m.Combat.EnemyUnits[0], 0)
	_, acts := runExecution(m)
	for _, ar := range acts {
		if ar.SourceUnitID == "e1" {
			t.Errorf("dead e1 produced %+v", ar)
		}
	}
}

// logHas reports whether c's log holds the line text.
func logHas(c model.CombatModel, text string) bool {
	return slices.ContainsFunc(c.Log, func(l model.LogLine) bool { return l.Text == text })
}

// fierceOn returns m in the hero phase with A's die a 3-pip fierce damage
// side used on target, every die locked.
func fierceOn(t *testing.T, m Model, target string) Model {
	t.Helper()
	m.Combat.DicePhase = model.DicePhasePlayerCommand
	rd := m.Combat.RolledDice["A"]
	rd.Faces = []entity.DieFace{{Type: entity.DieDamage, Value: 3, Keywords: []entity.Keyword{entity.KeywordFierce}}}
	m.Combat.RolledDice["A"] = rd
	setLocked(&m, "A", true)
	setLocked(&m, "H", true)
	return useDie(t, m.startUndo(), "A", target)
}

func TestEnemyExecution_FledInert(t *testing.T) {
	m := execModel(map[string]string{"e1": "A", "e2": "H"})
	m.Combat.EnemyUnits[0] = setHealth(m.Combat.EnemyUnits[0], 5)
	m = fierceOn(t, m, "e1")
	if findUnitByID(m.Combat, "e1") != nil {
		t.Fatal("e1 did not flee")
	}
	m.Combat.DicePhase = model.DicePhaseExecution
	history := len(m.Combat.History)
	got, acts := runExecution(m)
	if len(acts) != 1 || acts[0].SourceUnitID != "e2" {
		t.Fatalf("actions = %+v, want one from e2", acts)
	}
	for _, u := range got.Combat.History[history:] {
		if u.UnitID == "e1" {
			t.Errorf("history holds an e1 use: %+v", u)
		}
	}
	if hp := findUnitByID(got.Combat, "A").Attributes["health"].Base; hp != 10 {
		t.Errorf("A hp = %d, want 10", hp)
	}
	if !logHas(got.Combat, "e1 flees") || logHas(got.Combat, "e1 dies") {
		t.Errorf("log = %+v, want e1 flees and no e1 dies", got.Combat.Log)
	}
}

func TestFlee_LastMonsterWins(t *testing.T) {
	m := commandModel()
	m.Combat.EnemyUnits = []entity.Unit{setHealth(m.Combat.EnemyUnits[0], 3)}
	m.Combat.DicePhase = model.DicePhasePlayerCommand
	rd := m.Combat.RolledDice["A"]
	rd.Faces = []entity.DieFace{{Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordFierce}}} // 3 hp - 2 = 1, at most 2
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	m.Combat.RolledDice["A"] = rd
	setLocked(&m, "A", true)
	setLocked(&m, "H", true)
	m, _ = m.startUndo().Update(model.DieSelected{UnitID: "A"})
	m, cmd := m.Update(model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1})
	got, end := m.Update(cmd())
	if end == nil {
		t.Fatal("no Cmd after the last monster fled")
	}
	if ce, ok := end().(model.CombatEnded); !ok || ce.Victor != model.VictorPlayer {
		t.Errorf("Msg = %+v, want CombatEnded for the player", end())
	}
	if !logHas(got.Combat, "e1 flees") || logHas(got.Combat, "e1 dies") {
		t.Errorf("log = %+v, want e1 flees and no e1 dies", got.Combat.Log)
	}
}
