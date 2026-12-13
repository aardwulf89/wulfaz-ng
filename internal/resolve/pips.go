package resolve

import (
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// pipLimit bounds computed pips both ways (Ref §4.1).
const pipLimit = 999

// clampPips bounds v to [-pipLimit, pipLimit].
func clampPips(v int) int { return min(max(v, -pipLimit), pipLimit) }

// FacePips returns the computed pips of face index face on unitID's die: the
// effective face's value (Ref §4.1 step 1) with its user-condition keywords
// (step 4) applied in authored order, clamped to ±999. Target-condition
// multipliers (step 5) are per hit and not included. An unknown face is 0.
func FacePips(combat model.CombatModel, unitID string, face int) int {
	faces := EffectiveFaces(combat, unitID)
	if face < 0 || face >= len(faces) {
		return 0
	}
	return userPips(combat, unitID, withCopies(combat, faces[face]), 0)
}

// CurrentPips returns unitID's current effective face and its computed pips.
// A unit with no rolled die shows a blank face of 0 pips.
func CurrentPips(combat model.CombatModel, unitID string) (entity.DieFace, int) {
	return currentPips(combat, unitID, 0)
}

// currentPips is CurrentPips at a projection depth.
func currentPips(combat model.CombatModel, unitID string, depth int) (entity.DieFace, int) {
	f := currentFace(combat, unitID)
	return f, userPips(combat, unitID, f, depth)
}

// currentFace is unitID's current effective face with copycat's copies,
// blank when it has none.
func currentFace(combat model.CombatModel, unitID string) entity.DieFace {
	faces := EffectiveFaces(combat, unitID)
	i := combat.RolledDice[unitID].FaceIndex
	if i < 0 || i >= len(faces) {
		return entity.DieFace{Type: entity.DieBlank}
	}
	return withCopies(combat, faces[i])
}

// userPips is f's value with its ClassUser keywords applied in order on the
// running total. A multiplier xK adds value × (K-1). Deathwish and defy read
// the projection for a hero at depth 0 only, and inside a projection they
// don't nest (Q2 ruling 3). An enemy's read x1 and +0, per the Q2.5
// acceptance. Ref §20 fact 11 has a monster read the projection too [L]; the
// two differ only when a monster's own queued self cost (pain, death, guilt)
// projects it hurt, and no monster side carries deathwish or defy.
//
// echo (Ref §4.1 step 3) runs first wherever it is authored: with a die used
// before it this turn, the value becomes that die's recorded pips (oracle 6).
// pair, trio, chain and inspired read the history at their position.
func userPips(combat model.CombatModel, unitID string, f entity.DieFace, depth int) int {
	v := clampPips(f.Value)
	if prev, ok := lastUse(combat.History); ok && f.Has(entity.KeywordEcho) {
		v = clampPips(prev.Pips)
	}
	u, _ := findUnit(combat, unitID)
	projects := depth == 0 && combat.IsPlayerUnit(unitID)
	var proj *Projection
	projection := func() Projection {
		if proj == nil {
			p := Project(combat)
			proj = &p
		}
		return *proj
	}
	for _, k := range f.Keywords {
		if mult, ok := historyCondition(k, v, f, combat.History); ok {
			v = clampPips(v * mult)
			continue
		}
		switch k {
		case entity.KeywordPristine:
			if health(u) == maxHealth(u) {
				v *= 2
			}
		case entity.KeywordDeathwish:
			if projects && projection().Doomed(unitID) {
				v *= 2
			}
		case entity.KeywordSteel:
			v += u.Attributes["shields"].Base
		case entity.KeywordBloodlust:
			v += damagedOpponents(combat, unitID)
		case entity.KeywordDefy:
			if projects {
				v += projection().Loss[unitID]
			}
		case entity.KeywordCharged:
			if combat.IsPlayerUnit(unitID) {
				v += combat.Mana
			}
		case entity.KeywordEra:
			v += max(0, combat.Round-1) // turns completed (oracle item 4)
		case entity.KeywordPlague:
			v += livingPoison(combat)
		case entity.KeywordInvalid, entity.KeywordDamage, entity.KeywordShield, entity.KeywordHeal,
			entity.KeywordCleave, entity.KeywordDescend, entity.KeywordHeavy, entity.KeywordEliminate,
			entity.KeywordEngage, entity.KeywordCruel, entity.KeywordPain, entity.KeywordSelfHeal,
			entity.KeywordSelfShield, entity.KeywordManaGain, entity.KeywordDeath, entity.KeywordGrowth,
			entity.KeywordDecay, entity.KeywordGroooooowth, entity.KeywordSingleUse, entity.KeywordRampage,
			entity.KeywordRescue, entity.KeywordGuilt, entity.KeywordRepel, entity.KeywordSticky,
			entity.KeywordStasis, entity.KeywordMandatory,
			entity.KeywordPair, entity.KeywordTrio, entity.KeywordChain, entity.KeywordInspired, entity.KeywordFocus,
			entity.KeywordEcho, entity.KeywordCopycat, entity.KeywordCantrip, entity.KeywordDoubleUse, entity.KeywordQuadUse,
			entity.KeywordFierce,
			entity.KeywordPoison, entity.KeywordRegen, entity.KeywordVulnerable, entity.KeywordWeaken, entity.KeywordBoost, entity.KeywordSmith, entity.KeywordPermaBoost, entity.KeywordPetrify, entity.KeywordVitality, entity.KeywordCleanse, entity.KeywordSelfCleanse, entity.KeywordExert, entity.KeywordDuplicate, entity.KeywordInflictPain, entity.KeywordInflictExert, entity.KeywordInflictSingleUse, entity.KeywordInflictDeath:
			// not a user-condition keyword
		}
		v = clampPips(v)
	}
	return v
}

// livingPoison is the poison on every living unit of both teams, the user
// included, gross of regen; fled units are gone (oracle 2026-12-13, item 2).
func livingPoison(combat model.CombatModel) int {
	n := 0
	for _, u := range slices.Concat(combat.PlayerUnits, combat.EnemyUnits) {
		if health(u) > 0 {
			n += combat.Statuses[u.ID].Poison
		}
	}
	return n
}

// targetMultiplied is v with f's target-condition keywords (engage, cruel,
// focus) applied in order against target t (Ref §4.1 step 5). h is the
// history as the action started.
func targetMultiplied(v int, f entity.DieFace, t entity.Unit, h []model.DieUse) int {
	for _, k := range f.Keywords {
		if targetCondition(k, t, h) {
			v = clampPips(v * 2)
		}
	}
	return v
}

// targetCondition reports whether k is a target-condition keyword whose
// condition holds for t, given history h.
func targetCondition(k entity.Keyword, t entity.Unit, h []model.DieUse) bool {
	switch k {
	case entity.KeywordEngage:
		return health(t) == maxHealth(t)
	case entity.KeywordCruel:
		return health(t) <= maxHealth(t)/2
	case entity.KeywordFocus:
		return focused(t, h)
	case entity.KeywordInvalid, entity.KeywordDamage, entity.KeywordShield, entity.KeywordHeal,
		entity.KeywordCleave, entity.KeywordDescend, entity.KeywordHeavy, entity.KeywordEliminate,
		entity.KeywordPristine, entity.KeywordDeathwish, entity.KeywordSteel, entity.KeywordBloodlust,
		entity.KeywordDefy, entity.KeywordCharged, entity.KeywordEra, entity.KeywordPain,
		entity.KeywordSelfHeal, entity.KeywordSelfShield, entity.KeywordManaGain, entity.KeywordDeath,
		entity.KeywordGrowth, entity.KeywordDecay, entity.KeywordGroooooowth, entity.KeywordSingleUse,
		entity.KeywordRampage, entity.KeywordRescue, entity.KeywordGuilt, entity.KeywordRepel,
		entity.KeywordSticky, entity.KeywordStasis, entity.KeywordMandatory,
		entity.KeywordPair, entity.KeywordTrio, entity.KeywordChain, entity.KeywordInspired,
		entity.KeywordEcho, entity.KeywordCopycat, entity.KeywordCantrip, entity.KeywordDoubleUse, entity.KeywordQuadUse,
		entity.KeywordFierce,
		entity.KeywordPoison, entity.KeywordRegen, entity.KeywordVulnerable, entity.KeywordWeaken, entity.KeywordBoost, entity.KeywordSmith, entity.KeywordPermaBoost, entity.KeywordPetrify, entity.KeywordVitality, entity.KeywordCleanse, entity.KeywordSelfCleanse, entity.KeywordExert, entity.KeywordDuplicate, entity.KeywordInflictPain, entity.KeywordInflictExert, entity.KeywordInflictSingleUse, entity.KeywordInflictDeath, entity.KeywordPlague:
	}
	return false
}

// damagedOpponents counts unitID's living opponents below max health.
func damagedOpponents(combat model.CombatModel, unitID string) int {
	foes := combat.EnemyUnits
	if combat.IsEnemyUnit(unitID) {
		foes = combat.PlayerUnits
	}
	n := 0
	for _, u := range foes {
		if u.IsAlive() && health(u) < maxHealth(u) {
			n++
		}
	}
	return n
}

// health is u's health, 0 when it has none.
func health(u entity.Unit) int { return u.Attributes["health"].Base }

// maxHealth is u's max_health, its health when it has none.
func maxHealth(u entity.Unit) int {
	if mh, ok := u.Attributes["max_health"]; ok {
		return mh.Base
	}
	return health(u)
}
