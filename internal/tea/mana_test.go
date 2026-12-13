package tea

import (
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/resolve"
)

// manaModel is lockedModel at dice use with H's die showing mana 3.
func manaModel() Model {
	m := lockedModel()
	setDieType(&m, "H", entity.DieMana)
	return m
}

// setFaceValue sets the value of unitID's current face.
func setFaceValue(m *Model, unitID string, v int) {
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	if rd, ok := m.Combat.RolledDice[unitID]; ok {
		rd.Faces = []entity.DieFace{{Type: rd.Type(), Value: v}}
		m.Combat.RolledDice[unitID] = rd
	}
}

// spendA marks A's die fired and A activated, as a used damage die leaves it.
func spendA(m *Model) {
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	rd := m.Combat.RolledDice["A"]
	rd.Fired = true
	m.Combat.RolledDice["A"] = rd
	m.Combat.ActivatedDice = map[string]bool{"A": true}
}

func isCommandDone(cmd model.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(model.PlayerCommandDone)
	return ok
}

// settle runs msg through Update and the whole Cmd chain that follows.
func settle(m Model, msg model.Msg) Model {
	r := NewRuntime(m)
	r.dispatch(msg)
	return r.Model()
}

func TestManaDieUsed_AddsValueAndActivates(t *testing.T) {
	got := settle(manaModel(), model.ManaDieUsed{UnitID: "H", Timestamp: 1})
	if got.Combat.Mana != 3 {
		t.Errorf("Mana = %d, want 3", got.Combat.Mana)
	}
	if !got.Combat.RolledDice["H"].Fired {
		t.Error("H's mana die not fired")
	}
	if !got.Combat.ActivatedDice["H"] {
		t.Error("H not activated")
	}
	if last := got.Combat.Log[len(got.Combat.Log)-1].Text; last != "H +3 mana" {
		t.Errorf("last log = %q, want %q", last, "H +3 mana")
	}
	if got.Combat.DicePhase != model.DicePhasePlayerCommand {
		t.Error("A's die is unused: the turn must not end")
	}
}

func TestManaDieUsed_ResolvesThroughEngine(t *testing.T) {
	m := manaModel()
	setFaceKeywords(&m, "H", entity.KeywordGrowth)
	got := settle(m, model.ManaDieUsed{UnitID: "H", Timestamp: 1})
	if got.Combat.Mana != 3 {
		t.Errorf("Mana = %d, want 3", got.Combat.Mana)
	}
	var logged bool
	for _, e := range got.Combat.Log {
		logged = logged || e.Text == "H +3 mana"
	}
	if !logged {
		t.Errorf("log %+v has no %q", got.Combat.Log, "H +3 mana")
	}
	if _, pips := resolve.CurrentPips(got.Combat, "H"); pips != 4 {
		t.Errorf("next use pips = %d, want 4", pips)
	}
}

func TestManaDieUsed_DoesNotAliasFixture(t *testing.T) {
	m := manaModel()
	m.Update(model.ManaDieUsed{UnitID: "H"})
	if m.Combat.RolledDice["H"].Fired || m.Combat.ActivatedDice["H"] {
		t.Error("Update wrote the caller's maps")
	}
}

func TestManaDieUsed_LastDieHoldsTurnWhenAffordable(t *testing.T) {
	m := manaModel()
	spendA(&m)
	got := settle(m, model.ManaDieUsed{UnitID: "H", Timestamp: 1})
	if got.Combat.DicePhase != model.DicePhasePlayerCommand {
		t.Errorf("DicePhase = %v, want PlayerCommand", got.Combat.DicePhase)
	}
}

func TestManaDieUsed_LastDieEndsTurnWhenUnaffordable(t *testing.T) {
	m := manaModel()
	spendA(&m)
	setFaceValue(&m, "H", 1)
	if got := settle(m, model.ManaDieUsed{UnitID: "H", Timestamp: 1}); got.Combat.DicePhase == model.DicePhasePlayerCommand {
		t.Error("Mana 1 can't afford Burst: want the turn to end")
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
	if _, cmd := m.Update(model.RerollRequested{Results: map[string]int{"A": 0}}); cmd != nil {
		t.Error("Mana 2 affords Burst: the turn must stay open")
	}
}

func TestDiceActivated_LastDieHoldsTurnWhenAffordable(t *testing.T) {
	m := selectedModel("A")
	m.Combat.ActivatedDice = map[string]bool{"H": true}
	m.Combat.RolledDice = entity.CopyRolledDiceMap(m.Combat.RolledDice)
	h := m.Combat.RolledDice["H"]
	h.Fired = true
	m.Combat.RolledDice["H"] = h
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
	m := settle(manaModel(), model.ManaDieUsed{UnitID: "H", Timestamp: 1})
	got, _ := m.Update(model.UndoRequested{})
	if got.Combat.Mana != 0 {
		t.Errorf("Mana = %d after undo, want 0", got.Combat.Mana)
	}
	if got.Combat.RolledDice["H"].Fired || got.Combat.ActivatedDice["H"] {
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

func TestManaReady(t *testing.T) {
	die := func(t entity.DieType, fired bool) entity.RolledDie {
		return entity.RolledDie{Faces: []entity.DieFace{{Type: t, Value: 1}}, Fired: fired}
	}
	for _, tc := range []struct {
		name string
		rd   entity.RolledDie
		want bool
	}{
		{"mana", die(entity.DieMana, false), true},
		{"mana fired", die(entity.DieMana, true), false},
		{"blank", die(entity.DieBlank, false), false},
		{"none", entity.RolledDie{}, false},
		{"mana of 0 pips", entity.RolledDie{Faces: []entity.DieFace{{Type: entity.DieMana}}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := commandModel().Combat
			c.RolledDice = map[string]entity.RolledDie{"H": tc.rd}
			if tc.name == "none" {
				c.RolledDice = nil
			}
			if got := ManaReady(c, "H"); got != tc.want {
				t.Errorf("ManaReady = %v, want %v", got, tc.want)
			}
		})
	}
}

// burstModel is lockedModel with 3 mana: Burst affordable at dice use.
func burstModel() Model {
	m := lockedModel()
	m.Combat.Mana = 3
	return m
}

func selectBurst(m *Model) { m.Combat.SelectedSpell = model.SpellBurst }

// cast runs SpellSelected then SpellCast on target through the runtime, Cmds included.
func cast(t *testing.T, m Model, target string) Model {
	t.Helper()
	r := NewRuntime(m)
	if !r.DoKey(KeyFor[model.SpellSelected](ActionKey{Spell: model.SpellBurst}), 1) {
		t.Fatal("SpellSelected burst not listed")
	}
	if !r.DoKey(KeyFor[model.SpellCast](ActionKey{Spell: model.SpellBurst, Target: target}), 1) {
		t.Fatalf("SpellCast burst>%s not listed", target)
	}
	return r.Model()
}

func unitAttr(m Model, id, attr string) int {
	u := findUnitByID(m.Combat, id)
	if u == nil {
		return -1
	}
	return u.Attributes[attr].Base
}

func TestSpellCast_DamagesEnemy(t *testing.T) {
	got := cast(t, burstModel(), "e1")
	if hp := unitAttr(got, "e1", "health"); hp != 8 {
		t.Errorf("e1 health = %d, want 8", hp)
	}
	if got.Combat.Mana != 1 {
		t.Errorf("Mana = %d, want 1", got.Combat.Mana)
	}
	if got.Combat.SelectedSpell != "" {
		t.Errorf("SelectedSpell = %q after cast, want empty", got.Combat.SelectedSpell)
	}
	if last := got.Combat.Log[len(got.Combat.Log)-1].Text; last != "Burst -> e1: damage 2" {
		t.Errorf("last log = %q, want %q", last, "Burst -> e1: damage 2")
	}
}

func TestSpellCast_ShieldAbsorbs(t *testing.T) {
	m := burstModel()
	m.Combat.EnemyUnits = DeepCopyUnits(m.Combat.EnemyUnits)
	updateUnitShields(m.Combat.EnemyUnits, "e1", 1)
	got := cast(t, m, "e1")
	if hp, sh := unitAttr(got, "e1", "health"), unitAttr(got, "e1", "shields"); hp != 9 || sh != 0 {
		t.Errorf("e1 health/shields = %d/%d, want 9/0", hp, sh)
	}
}

func TestSpellCast_ShieldsHero(t *testing.T) {
	got := cast(t, burstModel(), "A")
	if sh := unitAttr(got, "A", "shields"); sh != 2 {
		t.Errorf("A shields = %d, want 2", sh)
	}
	if hp := unitAttr(got, "A", "health"); hp != 10 {
		t.Errorf("A health = %d, want 10", hp)
	}
}

func TestSpellSelected_ClearsDieSelection(t *testing.T) {
	m := selectedModel("A")
	m.Combat.Mana = 3
	got, _ := m.Update(model.SpellSelected{Spell: model.SpellBurst})
	if got.Combat.SelectedUnitID != "" || got.Combat.SelectedSpell != model.SpellBurst {
		t.Errorf("selection = %q/%q, want \"\"/burst", got.Combat.SelectedUnitID, got.Combat.SelectedSpell)
	}
}

func TestDieSelected_ClearsSpell(t *testing.T) {
	m := burstModel()
	selectBurst(&m)
	got, _ := m.Update(model.DieSelected{UnitID: "A"})
	if got.Combat.SelectedSpell != "" || got.Combat.SelectedUnitID != "A" {
		t.Errorf("selection = %q/%q, want A/\"\"", got.Combat.SelectedUnitID, got.Combat.SelectedSpell)
	}
}

func TestUnlockAll_ClearsSpell(t *testing.T) {
	m := burstModel()
	selectBurst(&m)
	if got, _ := m.Update(model.UnlockAllDiceRequested{}); got.Combat.SelectedSpell != "" {
		t.Errorf("SelectedSpell = %q after unlocking, want empty", got.Combat.SelectedSpell)
	}
}

func TestSpellCast_LastActionEndsTurnWhenBroke(t *testing.T) {
	m := burstModel()
	m.Combat.Mana = 2
	spendA(&m)
	m.Combat.ActivatedDice["H"] = true
	if got := cast(t, m, "e1"); got.Combat.DicePhase != model.DicePhaseExecution {
		t.Errorf("DicePhase = %v, want Execution (Mana 0, all dice used)", got.Combat.DicePhase)
	}
}

func TestSpellCast_KeepsTurnWhileAffordable(t *testing.T) {
	m := burstModel()
	m.Combat.Mana = 4
	spendA(&m)
	m.Combat.ActivatedDice["H"] = true
	if got := cast(t, m, "e1"); got.Combat.DicePhase != model.DicePhasePlayerCommand {
		t.Errorf("DicePhase = %v, want PlayerCommand (Mana 2 left)", got.Combat.DicePhase)
	}
}

func TestUndo_RestoresBurstCast(t *testing.T) {
	m := cast(t, burstModel().startUndo(), "e1") // the floor holds the 3 mana
	got, _ := m.Update(model.UndoRequested{})
	if got.Combat.Mana != 3 {
		t.Errorf("Mana = %d after undo, want 3", got.Combat.Mana)
	}
	if hp := unitAttr(got, "e1", "health"); hp != 10 {
		t.Errorf("e1 health = %d after undo, want 10", hp)
	}
}

func TestBurstShown(t *testing.T) {
	withManaFace := func(m *Model) {
		m.Combat.PlayerUnits = DeepCopyUnits(m.Combat.PlayerUnits)
		m.Combat.PlayerUnits[1].Die = entity.Die{Faces: []entity.DieFace{{Type: entity.DieMana, Value: 1}}}
	}
	for _, tc := range []struct {
		name   string
		edit   func(*Model)
		shown  bool
		afford bool
	}{
		{"no mana, no faces", func(*Model) {}, false, false},
		{"mana face", withManaFace, true, false},
		{"mana 1", func(m *Model) { m.Combat.Mana = 1 }, true, false},
		{"mana 2", func(m *Model) { m.Combat.Mana = 2 }, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := lockedModel()
			tc.edit(&m)
			if got := BurstShown(m.Combat); got != tc.shown {
				t.Errorf("BurstShown = %v, want %v", got, tc.shown)
			}
			if got := CanAffordBurst(m.Combat); got != tc.afford {
				t.Errorf("CanAffordBurst = %v, want %v", got, tc.afford)
			}
		})
	}
}

func TestActionKey_SpellLabel(t *testing.T) {
	k := KeyOf(model.SpellCast{Spell: model.SpellBurst, TargetUnitID: "e1"})
	if k.Spell != model.SpellBurst || k.Target != "e1" {
		t.Errorf("KeyOf = %+v", k)
	}
	for _, a := range Actions(func() Model { m := burstModel(); selectBurst(&m); return m }(), 0) {
		if a.Key() == k {
			if got := a.Label(); got != "SpellCast burst>e1" {
				t.Errorf("Label = %q, want %q", got, "SpellCast burst>e1")
			}
			return
		}
	}
	t.Error("SpellCast burst>e1 not listed")
}
