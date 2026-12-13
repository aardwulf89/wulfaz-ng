package resolve

import (
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// hitTargets returns the units action hits: the chosen target first, then
// the units its cleave or descend adds, top to bottom (ruling: hit order).
//
// The line the neighbors come from:
//   - an enemy hitting a hero uses every unit in PlayerUnits, the start-of-
//     round line: a hero who died this turn keeps its slot, takes nothing and
//     blocks the reach (Ref §20; oracle item 3);
//   - every other action uses the target team's living units (oracle item 2).
//
// cleave adds the units directly above and below; descend the one below;
// both together hit the union. A spell or an action with no target hits
// only its target, or nothing.
func hitTargets(combat model.CombatModel, action model.Action) []string {
	target := action.TargetUnitID
	if target == "" {
		return nil
	}
	out := []string{target}
	if action.Spell != "" {
		return out
	}
	f := currentFace(combat, action.SourceUnitID)
	cleave, descend := f.Has(entity.KeywordCleave), f.Has(entity.KeywordDescend)
	if !cleave && !descend {
		return out
	}
	line := lineOf(combat, action.SourceUnitID, target)
	i := slices.Index(line, target)
	if i < 0 {
		return out
	}
	if cleave && i > 0 {
		out = append(out, line[i-1])
	}
	if i+1 < len(line) {
		out = append(out, line[i+1])
	}
	return out
}

// lineOf is the ids of target's team that source's neighbors come from.
func lineOf(combat model.CombatModel, source, target string) []string {
	team := combat.EnemyUnits
	slots := false
	if combat.IsPlayerUnit(target) {
		team = combat.PlayerUnits
		slots = combat.IsEnemyUnit(source)
	}
	ids := make([]string, 0, len(team))
	for _, u := range team {
		if slots || u.IsAlive() {
			ids = append(ids, u.ID)
		}
	}
	return ids
}

// aliveIn reports whether unit id is in combat and alive.
func aliveIn(combat model.CombatModel, id string) bool {
	u, ok := findUnit(combat, id)
	return ok && u.IsAlive()
}

// LegalTargets lists the units hero unitID's current face may target, in
// line order. It lists nothing for a dead unit, a unit with no rolled die, a
// blank or mana face, or a face of 0 or fewer pips. A damage face targets
// living enemies; a shield or heal face living heroes. eliminate keeps the
// units with the least current hp and heavy those with the most; ties all
// qualify.
func LegalTargets(combat model.CombatModel, unitID string) []string {
	if !aliveIn(combat, unitID) {
		return nil
	}
	if _, ok := combat.RolledDice[unitID]; !ok {
		return nil
	}
	f, pips := CurrentPips(combat, unitID)
	if pips <= 0 {
		return nil
	}
	var team []entity.Unit
	switch f.Type {
	case entity.DieDamage:
		team = combat.EnemyUnits
	case entity.DieShield, entity.DieHeal:
		team = combat.PlayerUnits
	case entity.DieBlank, entity.DieMana:
		return nil
	}
	var living []entity.Unit
	for _, u := range team {
		if u.IsAlive() {
			living = append(living, u)
		}
	}
	if f.Has(entity.KeywordEliminate) {
		living = extremeHP(living, func(a, b int) bool { return a < b })
	}
	if f.Has(entity.KeywordHeavy) {
		living = extremeHP(living, func(a, b int) bool { return a > b })
	}
	ids := make([]string, 0, len(living))
	for _, u := range living {
		ids = append(ids, u.ID)
	}
	return ids
}

// extremeHP keeps the units whose health no other unit beats by better.
func extremeHP(units []entity.Unit, better func(a, b int) bool) []entity.Unit {
	if len(units) == 0 {
		return nil
	}
	best := health(units[0])
	for _, u := range units[1:] {
		if better(health(u), best) {
			best = health(u)
		}
	}
	var out []entity.Unit
	for _, u := range units {
		if health(u) == best {
			out = append(out, u)
		}
	}
	return out
}

// Usable reports whether hero unitID's die can still be used this turn: the
// unit is alive, its die is rolled and not activated, and its face is a mana
// face of more than 0 pips or has a legal target.
func Usable(combat model.CombatModel, unitID string) bool {
	if !aliveIn(combat, unitID) || combat.ActivatedDice[unitID] {
		return false
	}
	if _, ok := combat.RolledDice[unitID]; !ok {
		return false
	}
	if f, pips := CurrentPips(combat, unitID); f.Type == entity.DieMana {
		return pips > 0
	}
	return len(LegalTargets(combat, unitID)) > 0
}

// CantripTargets is the pool a cantrip on hero unitID picks its target from,
// in line order (Ref §10, oracle 13). A mana face fires on its user. Of the
// legal targets, the recommended ones are: for damage, all; for shield, the
// heroes projected to take damage from queued enemy actions; for heal, the
// heroes below max health. A face with the damage or mana gain keyword
// recommends all. cleave adds the legal units directly above and below a
// recommended target, descend the one directly above (its descend reaches
// the target; ruling: cantrip descend). With nothing recommended, the pool is
// every legal target.
func CantripTargets(combat model.CombatModel, unitID string) []string {
	f, pips := CurrentPips(combat, unitID)
	if f.Type == entity.DieMana {
		if pips > 0 && aliveIn(combat, unitID) {
			return []string{unitID}
		}
		return nil
	}
	legal := LegalTargets(combat, unitID)
	if len(legal) == 0 {
		return nil
	}
	recommend := func(string) bool { return true }
	if !f.Has(entity.KeywordDamage) && !f.Has(entity.KeywordManaGain) {
		switch f.Type {
		case entity.DieShield:
			loss := Project(combat).Loss
			recommend = func(id string) bool { return loss[id] > 0 }
		case entity.DieHeal:
			recommend = func(id string) bool {
				u, _ := findUnit(combat, id)
				return health(u) < maxHealth(u)
			}
		case entity.DieDamage, entity.DieBlank, entity.DieMana:
		}
	}
	line := lineOf(combat, unitID, legal[0]) // the target team's living units
	pool := map[string]bool{}
	for _, id := range legal {
		if !recommend(id) {
			continue
		}
		pool[id] = true
		i := slices.Index(line, id)
		if i > 0 && (f.Has(entity.KeywordCleave) || f.Has(entity.KeywordDescend)) {
			pool[line[i-1]] = true
		}
		if i >= 0 && i+1 < len(line) && f.Has(entity.KeywordCleave) {
			pool[line[i+1]] = true
		}
	}
	var out []string
	for _, id := range legal {
		if pool[id] {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return legal
	}
	return out
}
