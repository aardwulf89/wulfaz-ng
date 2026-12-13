package template

import (
	"maps"

	"wulfaz/internal/entity"
)

// EffectiveUnit returns u with its equipped items applied (spec G Q1, Q10):
// slot 0's item effects in order, then slot 1's, on the unit's die and max_health.
// It is pure and returns a deep copy. An empty slot ("") or an unknown item
// ID is skipped. Face
// values are clamped at 0 after each effect, and max_health at 1; health is
// left alone (combat sets it from the effective max).
func EffectiveUnit(u entity.Unit, slots [2]string, items map[string]ItemTemplate) entity.Unit {
	out := entity.CopyUnit(u, u.ID)
	for _, id := range slots {
		it, ok := items[id]
		if id == "" || !ok {
			continue
		}
		for _, e := range it.Effects {
			out = applyItemEffect(out, e)
		}
	}
	return out
}

// applyItemEffect applies one effect to out, which the caller owns.
func applyItemEffect(out entity.Unit, e ItemEffect) entity.Unit {
	if e.Kind == ItemMaxHP {
		attr, ok := out.Attributes["max_health"]
		if !ok {
			return out
		}
		attr.Base = max(1, attr.Base+e.Amount)
		attrs := maps.Clone(out.Attributes)
		attrs["max_health"] = attr
		out.Attributes = attrs
		return out
	}
	if !out.HasDie() {
		return out
	}
	faces := out.Die.Faces
	for _, i := range selectFaces(faces, e) {
		if faces[i].Has(entity.KeywordStasis) {
			continue // D21: items never change a stasis side
		}
		switch e.Kind {
		case ItemSetSide:
			faces[i] = entity.DieFace{Type: entity.DieType(e.Type), Value: e.Value}
		case ItemAddPips:
			if faces[i].Type != entity.DieBlank {
				faces[i].Value += e.Amount
			}
		}
		faces[i].Value = max(0, faces[i].Value)
	}
	return out
}

// selectFaces returns the face indices e's selector picks, reading faces as
// they stand now.
func selectFaces(faces []entity.DieFace, e ItemEffect) []int {
	var idx []int
	for i, f := range faces {
		switch {
		case e.Side == SideAll,
			e.Side != "" && SideIndex[e.Side] == i,
			e.Match != "" && string(f.Type) == e.Match:
			idx = append(idx, i)
		}
	}
	return idx
}
