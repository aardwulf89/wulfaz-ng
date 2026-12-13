package resolve

import (
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// ChooseEnemyTarget picks the hero enemy unitID's damage face targets
// (Ref §13.3). combat.EnemyTargets holds the earlier monsters' commitments,
// so the projection sees them. roll stands in for the random draw: each
// choice takes candidates[roll mod len]. It returns "" when no hero lives.
//
//   - eliminate or heavy: the living hero with the least or most projected
//     hp; a doomed hero still counts (E20).
//   - otherwise four passes, the first that leaves anyone wins:
//     1. heroes not projected dead, shaped by cleave and descend;
//     2. every living hero, shaped;
//     3. heroes not projected dead, unshaped;
//     4. every living hero.
func ChooseEnemyTarget(combat model.CombatModel, unitID string, roll int) string {
	var living []string
	for _, u := range combat.PlayerUnits {
		if u.IsAlive() {
			living = append(living, u.ID)
		}
	}
	if len(living) == 0 {
		return ""
	}
	proj := Project(combat)
	f := currentFace(combat, unitID)
	switch {
	case f.Has(entity.KeywordEliminate):
		return pick(extremeProjected(living, proj, func(a, b int) bool { return a < b }), roll)
	case f.Has(entity.KeywordHeavy):
		return pick(extremeProjected(living, proj, func(a, b int) bool { return a > b }), roll)
	}
	var safe []string
	for _, id := range living {
		if !proj.Doomed(id) {
			safe = append(safe, id)
		}
	}
	cleave, descend := f.Has(entity.KeywordCleave), f.Has(entity.KeywordDescend)
	for _, cands := range [][]string{
		shapeForReach(safe, cleave, descend),
		shapeForReach(living, cleave, descend),
		safe,
		living,
	} {
		if len(cands) > 0 {
			return pick(cands, roll)
		}
	}
	return ""
}

// shapeForReach trims a candidate list for a side's reach: cleave needs 3
// and drops the first and last; descend then needs 2 and drops the last.
// It returns nil when a requirement fails.
func shapeForReach(ids []string, cleave, descend bool) []string {
	if cleave {
		if len(ids) < 3 {
			return nil
		}
		ids = ids[1 : len(ids)-1]
	}
	if descend {
		if len(ids) < 2 {
			return nil
		}
		ids = ids[:len(ids)-1]
	}
	return ids
}

// extremeProjected keeps the ids whose projected hp no other id beats.
func extremeProjected(ids []string, proj Projection, better func(a, b int) bool) []string {
	best := proj.HP[ids[0]]
	for _, id := range ids[1:] {
		if better(proj.HP[id], best) {
			best = proj.HP[id]
		}
	}
	var out []string
	for _, id := range ids {
		if proj.HP[id] == best {
			out = append(out, id)
		}
	}
	return out
}

// pick is cands[roll mod len(cands)], for any sign of roll.
func pick(cands []string, roll int) string {
	n := len(cands)
	return cands[((roll%n)+n)%n]
}
