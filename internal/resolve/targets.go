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
