package resolve

import (
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// EffectiveFaces returns unitID's die faces as they stand in this fight: a
// deep copy of the rolled faces (items already baked in) with the unit's side
// layers applied in order. A face whose rolled face carries stasis ignores
// every layer (oracle item 7). A Blank layer makes a face blank with no
// keywords; a Delta layer changes a non-blank face's value, with no floor
// (oracle item 8). A unit with no rolled die has no faces (nil).
func EffectiveFaces(combat model.CombatModel, unitID string) []entity.DieFace {
	rd, ok := combat.RolledDice[unitID]
	if !ok {
		return nil
	}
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
