package renderer

import (
	"image"
	"math"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// placement is where one unit is drawn this frame.
type placement struct {
	Unit   entity.Unit
	Player bool
	Panel  image.Rectangle   // rest panel shifted by the lunge
	Dice   []image.Rectangle // rolled dice in die order; nil when none rolled
}

// bumpedX offsets restX toward the enemy: right for the player side, left for
// the enemy side.
func bumpedX(restX, offset float32, isPlayerSide bool) float32 {
	if isPlayerSide {
		return restX + offset
	}
	return restX - offset
}

// placeCombat places every unit the layout has a panel for: players in slice
// order (commander included), then enemies. The lunge moves a panel and its
// dice together; player dice sit where the lock tween has them.
func placeCombat(l Layout, combat model.CombatModel, diceOut, bump map[string]float32) []placement {
	var ps []placement
	for _, side := range []struct {
		units  []entity.Unit
		player bool
	}{{combat.PlayerUnits, true}, {combat.EnemyUnits, false}} {
		for _, u := range side.units {
			panel, ok := l.Panels[u.ID]
			if !ok {
				continue
			}
			shift := image.Pt(int(math.Round(float64(bumpedX(0, bump[u.ID], side.player)))), 0)
			p := placement{Unit: u, Player: side.player, Panel: panel.Add(shift)}
			if rolled := combat.RolledDice[u.ID]; len(rolled) > 0 {
				out := float32(0)
				if side.player {
					out = diceOut[u.ID]
				}
				a := l.Dice[u.ID]
				for i := range rolled {
					min := a.At(i, out).Add(shift)
					p.Dice = append(p.Dice, image.Rectangle{Min: min, Max: min.Add(image.Pt(DieBoxSize, DieBoxSize))})
				}
			}
			ps = append(ps, p)
		}
	}
	return ps
}

// combatRegions returns the hit regions of the placements: per unit, its
// panel ("unit") and then each die ("die").
func combatRegions(ps []placement) []HitRegion {
	var regions []HitRegion
	for _, p := range ps {
		regions = append(regions, HitRegion{Rect: p.Panel, Type: "unit", UnitID: p.Unit.ID, DieIndex: -1})
		for i, d := range p.Dice {
			regions = append(regions, HitRegion{Rect: d, Type: "die", UnitID: p.Unit.ID, DieIndex: i})
		}
	}
	return regions
}
