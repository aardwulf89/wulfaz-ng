package resolve

import (
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// EffectiveFaces returns unitID's die faces as they stand in this fight: a
// deep copy of the rolled faces (items already baked in) with the unit's side
// layers applied in order. A face whose rolled face carries stasis ignores
// every layer (oracle item 7). A Blank layer makes a face blank with no
// keywords; a Delta layer changes a non-blank face's value, with no floor
// (oracle item 8). The unit's statuses then apply (statusFaces). A unit with
// no rolled die has no faces (nil).
func EffectiveFaces(combat model.CombatModel, unitID string) []entity.DieFace {
	rd, ok := combat.RolledDice[unitID]
	if !ok {
		return nil
	}
	return statusFaces(layerFaces(combat, unitID, rd), rd.Faces, combat.Statuses[unitID])
}

// duplicateCopy is the side a duplicate on unitID's current face hands its
// team (Q4 fact 13, final review 2): the face with its fight layers, any
// duplicate it already holds and copycat's copies, but without the user's
// own pip deltas, smith and inflicts. Each holder applies its own statuses
// to the copy, so they count once and don't spread.
func duplicateCopy(combat model.CombatModel, unitID string) entity.DieFace {
	rd := combat.RolledDice[unitID]
	if rd.FaceIndex < 0 || rd.FaceIndex >= len(rd.Faces) {
		return entity.DieFace{Type: entity.DieBlank}
	}
	st := combat.Statuses[unitID]
	keep := model.UnitStatus{Timed: slices.DeleteFunc(slices.Clone(st.Timed), func(t model.TimedStatus) bool {
		return t.Kind != model.StatusDuplicate
	})}
	faces := statusFaces(layerFaces(combat, unitID, rd), rd.Faces, keep)
	return withCopies(combat, faces[rd.FaceIndex])
}

// layerFaces is a deep copy of rd's faces with unitID's side layers applied.
func layerFaces(combat model.CombatModel, unitID string, rd entity.RolledDie) []entity.DieFace {
	faces := entity.CopyFaces(rd.Faces)
	for _, l := range combat.SideLayers[unitID] {
		for i := range faces {
			if (l.Face != model.AllFaces && l.Face != i) || rd.Faces[i].Has(entity.KeywordStasis) {
				continue
			}
			switch {
			case l.Blank:
				faces[i] = entity.DieFace{Type: entity.DieBlank}
			case faces[i].Type != entity.DieBlank:
				faces[i].Value += l.Delta
			}
		}
	}
	return faces
}

// statusFaces applies st's turn-scoped side changes to faces, in order
// (Q4 ruling 2): duplicate, petrify, exert, the pip deltas (weaken, boost,
// perma boost, smith), then inflicted keywords. A face whose rolled face
// has stasis ignores them all (oracle 2026-12-13 items 7, 12, 14). The
// deltas change the value keywords read (item 7).
func statusFaces(faces, rolled []entity.DieFace, st model.UnitStatus) []entity.DieFace {
	open := func(i int) bool { return !rolled[i].Has(entity.KeywordStasis) }
	blank := entity.DieFace{Type: entity.DieBlank}
	var dup *model.TimedStatus
	exerted := false
	delta, smith := st.PermaBoost, 0
	var added []entity.Keyword
	for i, t := range st.Timed {
		switch t.Kind {
		case model.StatusDuplicate:
			dup = &st.Timed[i]
		case model.StatusExert:
			exerted = true
		case model.StatusWeaken:
			delta -= t.Value
		case model.StatusBoost:
			delta += t.Value
		case model.StatusSmith:
			smith += t.Value
		case model.StatusInflictPain, model.StatusInflictExert, model.StatusInflictSingleUse, model.StatusInflictDeath:
			if k, ok := inflictKeyword(t.Kind); ok {
				added = append(added, k)
			}
		case model.StatusInvalid, model.StatusPoison, model.StatusRegen, model.StatusVulnerable,
			model.StatusPermaBoost, model.StatusPetrify:
		}
	}
	for i := range faces {
		if !open(i) {
			continue
		}
		if dup != nil {
			faces[i] = dup.Copy
			faces[i].Keywords = slices.Clone(dup.Copy.Keywords)
		}
		if exerted || slices.Contains(st.Petrified, i) {
			faces[i] = blank
			continue
		}
		f := &faces[i]
		if f.Type == entity.DieBlank {
			continue
		}
		f.Value += delta
		if f.Type == entity.DieDamage || f.Type == entity.DieShield || f.Has(entity.KeywordDamage) || f.Has(entity.KeywordShield) {
			f.Value += smith
		}
		for _, k := range added {
			if !f.Has(k) && k.Fits(f.Type) {
				f.Keywords = insertByPriority(f.Keywords, k)
			}
		}
	}
	return faces
}

// inflictKeyword is the keyword inflict status k adds to every side.
func inflictKeyword(k model.StatusKind) (entity.Keyword, bool) {
	switch k {
	case model.StatusInflictPain:
		return entity.KeywordPain, true
	case model.StatusInflictExert:
		return entity.KeywordExert, true
	case model.StatusInflictSingleUse:
		return entity.KeywordSingleUse, true
	case model.StatusInflictDeath:
		return entity.KeywordDeath, true
	case model.StatusInvalid, model.StatusPoison, model.StatusRegen, model.StatusWeaken, model.StatusBoost,
		model.StatusSmith, model.StatusVulnerable, model.StatusPermaBoost, model.StatusPetrify, model.StatusExert,
		model.StatusDuplicate:
	}
	return entity.KeywordInvalid, false
}
