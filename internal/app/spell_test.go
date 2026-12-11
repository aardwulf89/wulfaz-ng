package app

import (
	"image"
	"strings"
	"testing"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/ui/renderer"
)

// spellFixture is dice use with a mana-face unit m, a damage unit a, an
// enemy e1 and the Burst button region.
func spellFixture() ([]renderer.HitRegion, model.CombatModel) {
	regions := []renderer.HitRegion{
		{Rect: image.Rect(0, 0, 80, 100), Type: "unit", UnitID: "m", DieIndex: -1},
		{Rect: image.Rect(0, 100, 80, 200), Type: "unit", UnitID: "a", DieIndex: -1},
		{Rect: image.Rect(200, 0, 280, 100), Type: "unit", UnitID: "e1", DieIndex: -1},
		{Rect: image.Rect(100, 300, 160, 320), Type: "spell", DieIndex: -1},
	}
	combat := model.CombatModel{
		DicePhase:   model.DicePhasePlayerCommand,
		PlayerUnits: []entity.Unit{alive("m"), alive("a")},
		EnemyUnits:  []entity.Unit{alive("e1")},
		RolledDice: map[string][]entity.RolledDie{
			"m": rolled(true, entity.DieMana),
			"a": rolled(true, entity.DieDamage),
		},
		ActivatedDice: map[string]bool{},
		Mana:          2,
	}
	return regions, combat
}

func TestActivationClick_ManaFaceUsesDie(t *testing.T) {
	regions, combat := spellFixture()
	k, ok := activationClick(regions, image.Pt(40, 50), combat, 0)
	assertMsg(t, k, ok, model.ManaDieUsed{UnitID: "m"})
}

func TestActivationClick_ManaFaceWhileDieSelected(t *testing.T) {
	regions, combat := spellFixture()
	combat.SelectedUnitID = "a"
	k, ok := activationClick(regions, image.Pt(40, 50), combat, 0)
	assertMsg(t, k, ok, model.ManaDieUsed{UnitID: "m"})
}

func TestActivationClick_SpellRegionSelectsBurst(t *testing.T) {
	regions, combat := spellFixture()
	k, ok := activationClick(regions, image.Pt(120, 310), combat, 0)
	assertMsg(t, k, ok, model.SpellSelected{Spell: model.SpellBurst})
}

func TestActivationClick_SpellRegionDeselects(t *testing.T) {
	regions, combat := spellFixture()
	combat.SelectedSpell = model.SpellBurst
	k, ok := activationClick(regions, image.Pt(120, 310), combat, 0)
	assertMsg(t, k, ok, model.SpellDeselected{})
}

func TestActivationClick_BurstTargetsEnemy(t *testing.T) {
	regions, combat := spellFixture()
	combat.SelectedSpell = model.SpellBurst
	k, ok := activationClick(regions, image.Pt(240, 50), combat, 0)
	assertMsg(t, k, ok, model.SpellCast{Spell: model.SpellBurst, TargetUnitID: "e1"})
}

func TestActivationClick_BurstTargetsHero(t *testing.T) {
	regions, combat := spellFixture()
	combat.SelectedSpell = model.SpellBurst
	k, ok := activationClick(regions, image.Pt(40, 150), combat, 0)
	assertMsg(t, k, ok, model.SpellCast{Spell: model.SpellBurst, TargetUnitID: "a"})
}

func TestRightClick_DeselectsSpell(t *testing.T) {
	regions, combat := spellFixture()
	combat.SelectedSpell = model.SpellBurst
	k, ok := rightClickAction(regions, image.Pt(500, 500), combat)
	assertMsg(t, k, ok, model.SpellDeselected{})
}

func TestSpellKey_TogglesBurst(t *testing.T) {
	_, combat := spellFixture()
	k, ok := spellKeyAction(combat)
	assertMsg(t, k, ok, model.SpellSelected{Spell: model.SpellBurst})
	combat.SelectedSpell = model.SpellBurst
	k, ok = spellKeyAction(combat)
	assertMsg(t, k, ok, model.SpellDeselected{})
}

func TestSpellKey_IgnoredWhileRolling(t *testing.T) {
	_, combat := spellFixture()
	combat.RolledDice["a"] = rolled(false, entity.DieDamage)
	k, ok := spellKeyAction(combat)
	assertNoMsg(t, k, ok)
}

func TestSlotAction_ManaFaceUsesDie(t *testing.T) {
	_, combat := spellFixture()
	k, ok := slotAction(combat, 1, false, 0)
	assertMsg(t, k, ok, model.ManaDieUsed{UnitID: "m"})
}

func TestSlotAction_BurstDefaultsToEnemies(t *testing.T) {
	combat := keyCombat(false)
	combat.Mana = 2
	combat.SelectedSpell = model.SpellBurst
	k, ok := slotAction(combat, 1, false, 0)
	assertMsg(t, k, ok, model.SpellCast{Spell: model.SpellBurst, TargetUnitID: "e1"})
	k, ok = slotAction(combat, 1, true, 0)
	assertMsg(t, k, ok, model.SpellCast{Spell: model.SpellBurst, TargetUnitID: "a"})
	k, ok = slotAction(combat, commanderSlot, false, 0)
	assertNoMsg(t, k, ok)
}

func TestBackspace_DeselectsSpell(t *testing.T) {
	_, combat := spellFixture()
	combat.SelectedSpell = model.SpellBurst
	k, ok := backspaceAction(combat, 3)
	assertMsg(t, k, ok, model.SpellDeselected{})
}

func TestCombatHint_ManaOverMax(t *testing.T) {
	_, combat := spellFixture()
	combat.Mana = 4
	combat.EndTurnConfirmPending = true
	if got := combatHint(combat, 0, 0); !strings.Contains(got, "You can only keep 3 max mana") {
		t.Errorf("hint = %q, want the max mana warning", got)
	}
	combat.Mana = 3
	if got := combatHint(combat, 0, 0); strings.Contains(got, "max mana") {
		t.Errorf("hint = %q, want no warning at 3 mana", got)
	}
}

func TestActivationHint_ShowsBurstKey(t *testing.T) {
	_, combat := spellFixture()
	if got := activationHint(combat, 0); !strings.Contains(got, "Q - Burst") {
		t.Errorf("hint = %q, want Q - Burst", got)
	}
	combat.Mana = 0
	combat.RolledDice["m"] = rolled(true, entity.DieDamage)
	combat.PlayerUnits = []entity.Unit{alive("a")}
	if got := activationHint(combat, 0); strings.Contains(got, "Burst") {
		t.Errorf("hint = %q, want no Burst when it isn't shown", got)
	}
}

func TestActivationClick_HealDieTargetsManaUnit(t *testing.T) {
	regions, combat := spellFixture()
	combat.RolledDice["a"] = rolled(true, entity.DieHeal)
	combat.SelectedUnitID = "a"
	k, ok := activationClick(regions, image.Pt(40, 50), combat, 0)
	assertMsg(t, k, ok, model.DiceActivated{SourceUnitID: "a", TargetUnitID: "m"})
}
