package resolve

import (
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// The dice-use history (Ref §1.3): pair, trio, chain, inspired, focus, echo
// and copycat read the previous dice used this turn (oracle 2026-12-13,
// items 1-9).

// lastUse returns the previous die used this turn, if any.
func lastUse(h []model.DieUse) (model.DieUse, bool) {
	if len(h) == 0 {
		return model.DieUse{}, false
	}
	return h[len(h)-1], true
}

// withCopies is f with copycat's copies (Ref §4.1 step 2): if f has copycat
// and a die was used before it this turn, each of that die's recorded
// keywords not already on f, that fits f, and that isn't descend on a
// cleave face is added, in recorded order. Each goes before f's first
// keyword of a higher Priority, or at the end (oracle 7). Copycat stays.
// One pass: a copied copycat is a duplicate.
func withCopies(combat model.CombatModel, f entity.DieFace) entity.DieFace {
	if f.Type == entity.DieBlank || !f.Has(entity.KeywordCopycat) {
		return f
	}
	prev, ok := lastUse(combat.History)
	if !ok {
		return f
	}
	ks := slices.Clone(f.Keywords)
	for _, k := range prev.Keywords {
		if slices.Contains(ks, k) || !k.Fits(f.Type) {
			continue
		}
		if k == entity.KeywordDescend && slices.Contains(ks, entity.KeywordCleave) {
			continue
		}
		ks = insertByPriority(ks, k)
	}
	f.Keywords = ks
	return f
}

// insertByPriority returns ks (cloned) with k before ks's first keyword of a
// higher priority (Ref §4.1, oracle 7).
func insertByPriority(ks []entity.Keyword, k entity.Keyword) []entity.Keyword {
	i := slices.IndexFunc(ks, func(have entity.Keyword) bool { return have.Priority() > k.Priority() })
	if i < 0 {
		i = len(ks)
	}
	return slices.Insert(slices.Clip(ks), i, k)
}

// sharesKeyword reports whether a and b have a keyword in common.
func sharesKeyword(a, b []entity.Keyword) bool {
	return slices.ContainsFunc(a, func(k entity.Keyword) bool { return slices.Contains(b, k) })
}

// historyCondition reports whether history keyword k holds for running value
// v at its position (oracle 2-4): pair and trio match the previous 1 or 2
// dice's pips, chain shares a keyword with the previous die, and inspired
// needs the previous die's pips above v. ok is false for any other keyword.
func historyCondition(k entity.Keyword, v int, f entity.DieFace, h []model.DieUse) (mult int, ok bool) {
	prev, has := lastUse(h)
	n := len(h)
	var hold bool
	switch k {
	case entity.KeywordPair:
		mult, hold = 2, has && prev.Pips > 0 && prev.Pips == v
	case entity.KeywordTrio:
		mult, hold = 3, n >= 2 && h[n-1].Pips > 0 && h[n-1].Pips == v && h[n-2].Pips == v
	case entity.KeywordChain:
		mult, hold = 2, has && sharesKeyword(prev.Keywords, f.Keywords)
	case entity.KeywordInspired:
		mult, hold = 2, has && prev.Pips > v
	case entity.KeywordInvalid, entity.KeywordDamage, entity.KeywordShield, entity.KeywordHeal,
		entity.KeywordCleave, entity.KeywordDescend, entity.KeywordHeavy, entity.KeywordEliminate,
		entity.KeywordEngage, entity.KeywordCruel, entity.KeywordPristine, entity.KeywordDeathwish,
		entity.KeywordSteel, entity.KeywordBloodlust, entity.KeywordDefy, entity.KeywordCharged,
		entity.KeywordEra, entity.KeywordPain, entity.KeywordSelfHeal, entity.KeywordSelfShield,
		entity.KeywordManaGain, entity.KeywordDeath, entity.KeywordGrowth, entity.KeywordDecay,
		entity.KeywordGroooooowth, entity.KeywordSingleUse, entity.KeywordRampage, entity.KeywordRescue,
		entity.KeywordGuilt, entity.KeywordRepel, entity.KeywordSticky, entity.KeywordStasis,
		entity.KeywordMandatory, entity.KeywordFocus, entity.KeywordEcho, entity.KeywordCopycat,
		entity.KeywordCantrip, entity.KeywordDoubleUse, entity.KeywordQuadUse, entity.KeywordFierce,
		entity.KeywordPoison, entity.KeywordRegen, entity.KeywordVulnerable, entity.KeywordWeaken, entity.KeywordBoost, entity.KeywordSmith, entity.KeywordPermaBoost, entity.KeywordPetrify, entity.KeywordVitality, entity.KeywordCleanse, entity.KeywordSelfCleanse, entity.KeywordExert, entity.KeywordDuplicate, entity.KeywordInflictPain, entity.KeywordInflictExert, entity.KeywordInflictSingleUse, entity.KeywordInflictDeath, entity.KeywordPlague:
		return 0, false
	}
	if !hold {
		mult = 1
	}
	return mult, true
}

// focused reports whether t is the previous die's chosen target (oracle 5).
func focused(t entity.Unit, h []model.DieUse) bool {
	prev, ok := lastUse(h)
	return ok && prev.TargetUnitID != "" && prev.TargetUnitID == t.ID
}

// UseLimit is how many uses unitID's current face takes before its die is
// used, copies included (oracle 12).
func UseLimit(combat model.CombatModel, unitID string) int {
	return currentFace(combat, unitID).UseLimit()
}
