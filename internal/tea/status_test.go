package tea

import (
	"reflect"
	"slices"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// setSide gives unitID's rolled die and template die the one side f.
func setSide(m *Model, unitID string, f entity.DieFace) {
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	rd := m.Combat.RolledDice[unitID]
	rd.Faces = []entity.DieFace{f}
	rd.FaceIndex = 0
	m.Combat.RolledDice[unitID] = rd
}

// enemyRound plays an enemy phase with targets, its upkeep included, from a
// fresh set of unfired enemy dice.
func enemyRound(t *testing.T, m Model, targets map[string]string) Model {
	t.Helper()
	m.Combat.DicePhase = model.DicePhaseExecution
	m.Combat.EnemyTargets = targets
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	for _, e := range m.Combat.EnemyUnits {
		rd := m.Combat.RolledDice[e.ID]
		rd.Fired = false
		m.Combat.RolledDice[e.ID] = rd
	}
	got, _ := runExecution(m)
	if got.Combat.Phase == model.CombatActive && got.Combat.DicePhase != model.DicePhaseRoundEnd {
		t.Fatalf("after the enemy phase: dice phase %d, want round end", got.Combat.DicePhase)
	}
	return got
}

// heroUses resolves unitID's die on target in place, as a command would.
func heroUses(m Model, unitID, target string) Model {
	m.Combat = resolve.Apply(m.Combat, resolve.Resolve(m.Combat, model.Action{SourceUnitID: unitID, TargetUnitID: target}))
	return m
}

func sidePips(m Model, unitID string) (entity.DieFace, int) {
	return resolve.CurrentPips(m.Combat, unitID)
}

func TestEnemyExecution_RunsUpkeep(t *testing.T) {
	for _, tc := range []struct {
		name    string
		targets map[string]string
	}{
		{"after the enemy actions", map[string]string{"e1": "A", "e2": "H"}},
		{"with no enemy acting", map[string]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := execModel(tc.targets)
			m.Combat.Statuses = map[string]model.UnitStatus{"e1": {Poison: 1}}
			r := NewRuntime(m)
			var kinds []string
			r.SetObserver(func(msg model.Msg) {
				if _, ok := msg.(model.ActionResolved); ok {
					kinds = append(kinds, "action")
				}
				if _, ok := msg.(model.UpkeepResolved); ok {
					kinds = append(kinds, "upkeep")
				}
			})
			r.dispatch(model.ExecutionAdvanceClicked{Timestamp: 1})
			got := r.Model()
			if n := len(kinds); n == 0 || kinds[n-1] != "upkeep" || slices.Index(kinds, "upkeep") != n-1 {
				t.Errorf("msgs = %v, want the actions then one upkeep", kinds)
			}
			if got.Combat.DicePhase != model.DicePhaseRoundEnd {
				t.Errorf("dice phase %d, want round end", got.Combat.DicePhase)
			}
			if hp := findUnitByID(got.Combat, "e1").Attributes["health"].Base; hp != 9 {
				t.Errorf("e1 hp = %d, want 9 (poison 1)", hp)
			}
		})
	}
}

func TestUpkeepResolved_PoisonKills(t *testing.T) {
	m := execModel(map[string]string{})
	m.Combat.EnemyUnits[0] = setHealth(m.Combat.EnemyUnits[0], 2)
	m.Combat.Statuses = map[string]model.UnitStatus{"e1": {Poison: 3}}
	m = enemyRound(t, m, map[string]string{})
	if !logHas(m.Combat, "e1 dies") {
		t.Errorf("log = %v, want e1 dies", m.Combat.Log)
	}
	m, _ = m.Update(model.RoundEnded{})
	if slices.ContainsFunc(m.Combat.EnemyUnits, func(u entity.Unit) bool { return u.ID == "e1" }) {
		t.Error("e1 still in the line after round end")
	}
	if _, ok := m.Combat.Statuses["e1"]; ok {
		t.Errorf("e1's statuses kept: %+v", m.Combat.Statuses)
	}
}

func TestUpkeepResolved_BothSidesDieWins(t *testing.T) {
	m := execModel(map[string]string{})
	st := map[string]model.UnitStatus{}
	for _, u := range slices.Concat(m.Combat.PlayerUnits, m.Combat.EnemyUnits) {
		st[u.ID] = model.UnitStatus{Poison: 99}
	}
	m.Combat.Statuses = st
	got, _ := runExecution(m)
	if got.Combat.Phase != model.CombatResolved || got.Combat.Victor != model.VictorPlayer.String() {
		t.Errorf("phase %d victor %q, want resolved, player", got.Combat.Phase, got.Combat.Victor)
	}
}

func TestStatusTimeline(t *testing.T) {
	d := func(v int, ks ...entity.Keyword) entity.DieFace {
		return entity.DieFace{Type: entity.DieDamage, Value: v, Keywords: ks}
	}
	t.Run("monster weaken on hero", func(t *testing.T) {
		m := execModel(map[string]string{})
		setSide(&m, "e1", d(1, entity.KeywordWeaken))
		m = enemyRound(t, m, map[string]string{"e1": "A"}) // round 1
		if _, pips := sidePips(m, "A"); pips != 2 {
			t.Fatalf("round 2: A's side %d pips, want 2 (weakened)", pips)
		}
		m = enemyRound(t, m, map[string]string{}) // round 2 ends
		if _, pips := sidePips(m, "A"); pips != 3 {
			t.Errorf("round 3: A's side %d pips, want 3", pips)
		}
	})
	t.Run("hero weaken on monster", func(t *testing.T) {
		m := execModel(map[string]string{})
		setSide(&m, "A", d(1, entity.KeywordWeaken))
		m = heroUses(m, "A", "e1") // round 1 hero turn
		m = enemyRound(t, m, map[string]string{"e1": "Z"})
		if hp := findUnitByID(m.Combat, "Z").Attributes["health"].Base; hp != 8 {
			t.Errorf("Z hp = %d, want 8 (e1 weakened to 2 this round)", hp)
		}
		if _, pips := sidePips(m, "e1"); pips != 3 {
			t.Errorf("round 2: e1's side %d pips, want 3", pips)
		}
	})
	t.Run("vulnerable from monster", func(t *testing.T) {
		m := execModel(map[string]string{})
		setSide(&m, "e1", d(1, entity.KeywordVulnerable))
		m = enemyRound(t, m, map[string]string{"e1": "A"})
		if v := m.Combat.Statuses["A"].Total(model.StatusVulnerable); v != 0 {
			t.Errorf("round 2: A vulnerable %d, want 0 (quirk Q3)", v)
		}
	})
	t.Run("exert round 2 to 4", func(t *testing.T) {
		m := execModel(map[string]string{})
		setSide(&m, "A", d(3, entity.KeywordExert))
		m = heroUses(m, "A", "e1")                // round 2 hero turn
		m = enemyRound(t, m, map[string]string{}) // round 2 ends
		m, _ = m.Update(model.RoundEnded{})
		m, _ = m.Update(model.RoundStarted{Round: 3, UnitRolls: map[string]int{"A": 0, "H": 0, "Z": 0, "e1": 0, "e2": 0}})
		if f, _ := sidePips(m, "A"); f.Type != entity.DieBlank {
			t.Fatalf("round 3: A's side %+v, want blank", f)
		}
		if !m.Combat.RolledDice["A"].Locked {
			t.Error("round 3: A's exerted die not auto-locked")
		}
		m.Combat.DicePhase = model.DicePhasePlayerCommand
		m, _ = m.Update(model.DieLockToggled{UnitID: "A"})
		if m.Combat.RolledDice["A"].Locked {
			t.Error("round 3: A's exerted die can't be unlocked")
		}
		m = enemyRound(t, m, map[string]string{}) // round 3 ends
		if f, _ := sidePips(m, "A"); f.Type != entity.DieDamage {
			t.Errorf("round 4: A's side %+v, want its damage side back", f)
		}
	})
	t.Run("inflict from monster", func(t *testing.T) {
		m := execModel(map[string]string{})
		setSide(&m, "e1", d(1, entity.KeywordInflictPain))
		m = enemyRound(t, m, map[string]string{"e1": "A"}) // round 1
		before := findUnitByID(m.Combat, "A").Attributes["health"].Base
		setSide(&m, "A", d(2))
		m = heroUses(m, "A", "e2") // round 2 use: pain 2
		if hp := findUnitByID(m.Combat, "A").Attributes["health"].Base; hp != before-2 {
			t.Errorf("round 2: A hp %d, want %d (pain from the inflict)", hp, before-2)
		}
		m = enemyRound(t, m, map[string]string{})
		if m.Combat.Statuses["A"].Has(model.StatusInflictPain) {
			t.Error("round 3: inflict pain still on A")
		}
	})
}

func TestUndo_RestoresStatuses(t *testing.T) {
	m := lockedModel()
	m.Combat.Statuses = map[string]model.UnitStatus{"e1": {Timed: []model.TimedStatus{{Kind: model.StatusWeaken, Value: 1}}}}
	setSide(&m, "A", entity.DieFace{Type: entity.DieDamage, Value: 2, Keywords: []entity.Keyword{entity.KeywordWeaken}})
	setSide(&m, "H", entity.DieFace{Type: entity.DieHeal, Value: 1, Keywords: []entity.Keyword{entity.KeywordCleanse}})
	m.Combat.Mana = 99 // Burst stays affordable: the turn doesn't end on its own
	m = m.startUndo()
	want := model.CopyStatuses(m.Combat.Statuses)
	m = settle(m, model.DieSelected{UnitID: "A"})
	m = settle(m, model.DiceActivated{SourceUnitID: "A", TargetUnitID: "e1", Timestamp: 1})
	m = settle(m, model.DieSelected{UnitID: "H"})
	m = settle(m, model.DiceActivated{SourceUnitID: "H", TargetUnitID: "A", Timestamp: 2})
	if m.Combat.Statuses["e1"].Total(model.StatusWeaken) != 3 {
		t.Fatalf("weaken = %+v, want 3 merged", m.Combat.Statuses)
	}
	m = settle(m, model.UndoRequested{})
	if got := m.Combat.Statuses; got["e1"].Total(model.StatusWeaken) != 3 || got["A"].Cleanse != (model.CleanseBudget{}) {
		t.Errorf("after one undo statuses = %+v, want e1's merged weaken 3 and no cleanse on A", got)
	}
	m = settle(m, model.UndoRequested{})
	if !reflect.DeepEqual(m.Combat.Statuses, want) {
		t.Errorf("after undo statuses = %+v, want %+v", m.Combat.Statuses, want)
	}
}

// A monster whose side does nothing plays no beat: no schedule entry, so no
// lunge or impact sound with nothing to show (Q4 final review 3).
func TestEnemyExecution_RecordOnlyPlaysNoBeat(t *testing.T) {
	m := execModel(map[string]string{"e1": "A", "e2": "H"})
	m.Combat.Statuses = map[string]model.UnitStatus{"e1": {Timed: []model.TimedStatus{{Kind: model.StatusWeaken, Value: 3}}}}
	got, acts := runExecution(m)
	if len(acts) != 2 {
		t.Fatalf("actions = %d, want 2 (e1 still acts, record-only)", len(acts))
	}
	var srcs []string
	for _, e := range got.Combat.Schedule {
		srcs = append(srcs, e.SourceUnitID)
	}
	if !slices.Equal(srcs, []string{"e2"}) {
		t.Errorf("schedule sources = %v, want [e2]", srcs)
	}
}
