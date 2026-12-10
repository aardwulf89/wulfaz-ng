package tea

import (
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// manaModel is lockedModel at dice use with H's die showing mana 3.
func manaModel() Model {
	m := lockedModel()
	setDieType(&m, "H", entity.DieMana)
	return m
}

// setFaceValue sets the value of unitID's current faces.
func setFaceValue(m *Model, unitID string, v int) {
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	for i := range m.Combat.RolledDice[unitID] {
		m.Combat.RolledDice[unitID][i].Faces = []entity.DieFace{{Type: m.Combat.RolledDice[unitID][i].Type(), Value: v}}
	}
}

// spendA marks A's die fired and A activated, as a used damage die leaves it.
func spendA(m *Model) {
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	m.Combat.RolledDice["A"][0].Fired = true
	m.Combat.ActivatedDice = map[string]bool{"A": true}
}

func isCommandDone(cmd model.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(model.PlayerCommandDone)
	return ok
}

func TestManaDieUsed_AddsValueAndActivates(t *testing.T) {
	got, cmd := manaModel().Update(model.ManaDieUsed{UnitID: "H"})
	if got.Combat.Mana != 3 {
		t.Errorf("Mana = %d, want 3", got.Combat.Mana)
	}
	if !got.Combat.RolledDice["H"][0].Fired {
		t.Error("H's mana die not fired")
	}
	if !got.Combat.ActivatedDice["H"] {
		t.Error("H not activated")
	}
	if last := got.Combat.Log[len(got.Combat.Log)-1].Text; last != "H +3 mana" {
		t.Errorf("last log = %q, want %q", last, "H +3 mana")
	}
	if cmd != nil {
		t.Error("A's die is unused: the turn must not end")
	}
}

func TestManaDieUsed_DoesNotAliasFixture(t *testing.T) {
	m := manaModel()
	m.Update(model.ManaDieUsed{UnitID: "H"})
	if m.Combat.RolledDice["H"][0].Fired || m.Combat.ActivatedDice["H"] {
		t.Error("Update wrote the caller's maps")
	}
}

func TestManaDieUsed_LastDieHoldsTurnWhenAffordable(t *testing.T) {
	m := manaModel()
	spendA(&m)
	got, cmd := m.Update(model.ManaDieUsed{UnitID: "H"})
	if cmd != nil {
		t.Error("Mana 3 affords Burst: the turn must stay open")
	}
	if got.Combat.DicePhase != model.DicePhasePlayerCommand {
		t.Errorf("DicePhase = %v, want PlayerCommand", got.Combat.DicePhase)
	}
}

func TestManaDieUsed_LastDieEndsTurnWhenUnaffordable(t *testing.T) {
	m := manaModel()
	spendA(&m)
	setFaceValue(&m, "H", 1)
	if _, cmd := m.Update(model.ManaDieUsed{UnitID: "H"}); !isCommandDone(cmd) {
		t.Error("Mana 1 can't afford Burst: want PlayerCommandDone")
	}
}

func TestPreviewDone_AllBlankWithManaHoldsTurn(t *testing.T) {
	for _, tc := range []struct {
		name string
		mana int
		done bool
	}{
		{"affordable", 2, false},
		{"unaffordable", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := commandModel()
			m.Combat.DicePhase = model.DicePhasePreview
			setDieType(&m, "A", entity.DieBlank)
			setDieType(&m, "H", entity.DieBlank)
			m.Combat.Mana = tc.mana
			if _, cmd := m.Update(model.PreviewDone{}); isCommandDone(cmd) != tc.done {
				t.Errorf("PlayerCommandDone = %v, want %v", !tc.done, tc.done)
			}
		})
	}
}

func TestRerollRequested_LastRerollAllBlankWithManaHoldsTurn(t *testing.T) {
	m := commandModel()
	m.Combat.RerollsRemaining = 1
	setDieType(&m, "A", entity.DieBlank)
	setDieType(&m, "H", entity.DieBlank)
	m.Combat.Mana = 2
	if _, cmd := m.Update(model.RerollRequested{Results: map[string][]int{"A": {0}}}); cmd != nil {
		t.Error("Mana 2 affords Burst: the turn must stay open")
	}
}

func TestDiceActivated_LastDieHoldsTurnWhenAffordable(t *testing.T) {
	m := selectedModel("A")
	m.Combat.ActivatedDice = map[string]bool{"H": true}
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	m.Combat.RolledDice["H"][0].Fired = true
	m.Combat.Mana = 2
	r := NewRuntime(m)
	if !r.DoKey(KeyFor[model.DiceActivated](ActionKey{Unit: "A", Target: "e1"}), 1) {
		t.Fatal("DiceActivated A>e1 not listed")
	}
	if got := r.Model().Combat.DicePhase; got != model.DicePhasePlayerCommand {
		t.Errorf("DicePhase = %v, want PlayerCommand (Burst affordable)", got)
	}
}

func TestEndTurnRequested_ManaAboveMaxConfirms(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mana    int
		pending bool
	}{
		{"over max", 4, true},
		{"at max", 3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := manaModel()
			spendA(&m)
			m.Combat.ActivatedDice["H"] = true
			m.Combat.Mana = tc.mana
			got, cmd := m.Update(model.EndTurnRequested{UsableDiceCount: 0})
			if got.Combat.EndTurnConfirmPending != tc.pending {
				t.Errorf("EndTurnConfirmPending = %v, want %v", got.Combat.EndTurnConfirmPending, tc.pending)
			}
			if isCommandDone(cmd) == tc.pending {
				t.Errorf("PlayerCommandDone = %v, want %v", !tc.pending, !tc.pending)
			}
		})
	}
}

func TestPlayerCommandDone_CapsMana(t *testing.T) {
	for _, tc := range []struct{ mana, want int }{{5, 3}, {3, 3}, {2, 2}, {0, 0}} {
		m := commandModel()
		m.Combat.Mana = tc.mana
		if got, _ := m.Update(model.PlayerCommandDone{}); got.Combat.Mana != tc.want {
			t.Errorf("Mana %d → %d, want %d", tc.mana, got.Combat.Mana, tc.want)
		}
	}
}

// A new fight's combat is built fresh by newCombat, so mana never carries
// between fights (spec K rule 1).
func TestCombatStart_ManaZero(t *testing.T) {
	m := fightCardModel()
	m.Combat.Mana = 3
	got, _ := m.Update(model.CombatStarted{Combat: newCombat(nil, nil, nil, nil, nil), EncounterID: "z1_a"})
	if got.Combat.Mana != 0 {
		t.Errorf("Mana = %d at fight start, want 0", got.Combat.Mana)
	}
}

func TestUndo_RestoresManaDie(t *testing.T) {
	m, _ := manaModel().Update(model.ManaDieUsed{UnitID: "H"})
	got, _ := m.Update(model.UndoRequested{})
	if got.Combat.Mana != 0 {
		t.Errorf("Mana = %d after undo, want 0", got.Combat.Mana)
	}
	if got.Combat.RolledDice["H"][0].Fired || got.Combat.ActivatedDice["H"] {
		t.Error("H still used after undo")
	}
}

func TestActions_ListsManaDieUsed(t *testing.T) {
	var found bool
	for _, a := range Actions(manaModel(), 0) {
		if k := a.Key(); k.Type == "ManaDieUsed" {
			if k.Unit != "H" {
				t.Errorf("listed ManaDieUsed for %q, want only H", k.Unit)
			}
			found = true
		}
	}
	if !found {
		t.Error("ManaDieUsed H not listed")
	}
}

func TestHasOnlyManaUnfired(t *testing.T) {
	die := func(t entity.DieType, fired bool) entity.RolledDie {
		return entity.RolledDie{Faces: []entity.DieFace{{Type: t, Value: 1}}, Fired: fired}
	}
	for _, tc := range []struct {
		name string
		dice []entity.RolledDie
		want bool
	}{
		{"mana", []entity.RolledDie{die(entity.DieMana, false)}, true},
		{"mana and blank", []entity.RolledDie{die(entity.DieMana, false), die(entity.DieBlank, false)}, true},
		{"mana and damage", []entity.RolledDie{die(entity.DieMana, false), die(entity.DieDamage, false)}, false},
		{"mana fired", []entity.RolledDie{die(entity.DieMana, true)}, false},
		{"blank", []entity.RolledDie{die(entity.DieBlank, false)}, false},
		{"none", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := HasOnlyManaUnfired(tc.dice); got != tc.want {
				t.Errorf("HasOnlyManaUnfired = %v, want %v", got, tc.want)
			}
		})
	}
}
