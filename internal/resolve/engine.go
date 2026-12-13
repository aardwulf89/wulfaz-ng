package resolve

import (
	"maps"
	"slices"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// The engine (spec Q, D7, D13): Resolve turns an action into events, and
// Apply folds events into the combat. Both are pure. Every player die,
// enemy die and spell resolves here, so the effect math lives in one place.

// Resolve returns the events action has on combat. It does no validation:
// Update checks the action before it asks for a resolve. The face is the
// source's rolled die as it shows, fired or not. A blank face, a mana face,
// an unknown spell or an action with no target resolves to no events.
func Resolve(combat model.CombatModel, action model.Action) []model.Event {
	if action.TargetUnitID == "" {
		return nil // an enemy whose target map has no entry for its face
	}
	f, ok := actionFace(combat, action)
	if !ok {
		return nil
	}
	ev := model.Event{TargetUnitID: action.TargetUnitID, Value: f.Value}
	switch f.Type {
	case entity.DieDamage:
		ev.Kind = model.EventDamaged
		if shields := shieldsOf(combat, action.TargetUnitID); f.Value > 0 && shields > 0 {
			ev.ShieldAbsorbed = min(f.Value, shields)
		}
	case entity.DieShield:
		ev.Kind = model.EventShielded
	case entity.DieHeal:
		ev.Kind = model.EventHealed
	case entity.DieBlank, entity.DieMana:
		return nil
	default:
		return nil
	}
	return []model.Event{ev}
}

// actionFace is the face action resolves: the source's rolled face for a
// die; for Burst, damage on an enemy and shield on anything else.
func actionFace(combat model.CombatModel, action model.Action) (entity.DieFace, bool) {
	switch action.Spell {
	case "":
		return combat.RolledDice[action.SourceUnitID].CurrentFace(), true
	case model.SpellBurst:
		if combat.IsEnemyUnit(action.TargetUnitID) {
			return entity.DieFace{Type: entity.DieDamage, Value: model.BurstValue}, true
		}
		return entity.DieFace{Type: entity.DieShield, Value: model.BurstValue}, true
	}
	return entity.DieFace{}, false
}

// shieldsOf is unit id's shields, 0 when it or the attribute is missing.
func shieldsOf(combat model.CombatModel, id string) int {
	u, ok := findUnit(combat, id)
	if !ok {
		return 0
	}
	return u.Attributes["shields"].Base
}

// findUnit returns the unit with id, searching players then enemies.
func findUnit(combat model.CombatModel, id string) (entity.Unit, bool) {
	for _, units := range [][]entity.Unit{combat.PlayerUnits, combat.EnemyUnits} {
		if i := slices.IndexFunc(units, func(u entity.Unit) bool { return u.ID == id }); i >= 0 {
			return units[i], true
		}
	}
	return entity.Unit{}, false
}

// Apply returns combat with events applied in order. It is the only code
// that changes a unit's health and shields, the party's mana, side layers
// and readied dice for an action, and it never writes into its input: it
// clones every slice and map it writes. An unknown target or an
// EventInvalid changes nothing.
func Apply(combat model.CombatModel, events []model.Event) model.CombatModel {
	if len(events) == 0 {
		return combat
	}
	combat.PlayerUnits = slices.Clone(combat.PlayerUnits)
	combat.EnemyUnits = slices.Clone(combat.EnemyUnits)
	ownLayers, ownDice := false, false
	for _, ev := range events {
		switch ev.Kind {
		case model.EventManaGained:
			combat.Mana += ev.Value
		case model.EventPipsChanged, model.EventSideBlanked:
			if !ownLayers {
				combat.SideLayers = cloneLayers(combat.SideLayers)
				ownLayers = true
			}
			l := model.SideLayer{Face: ev.Face, Delta: ev.Value}
			if ev.Kind == model.EventSideBlanked {
				l = model.SideLayer{Face: ev.Face, Blank: true}
			}
			combat.SideLayers[ev.TargetUnitID] = append(combat.SideLayers[ev.TargetUnitID], l)
		case model.EventDieReadied:
			if !ownDice {
				combat.RolledDice = maps.Clone(combat.RolledDice)
				combat.ActivatedDice = maps.Clone(combat.ActivatedDice)
				ownDice = true
			}
			if rd, ok := combat.RolledDice[ev.TargetUnitID]; ok {
				rd.Fired = false
				combat.RolledDice[ev.TargetUnitID] = rd
			}
			if combat.ActivatedDice != nil {
				combat.ActivatedDice[ev.TargetUnitID] = false
			}
		case model.EventDamaged, model.EventShielded, model.EventHealed, model.EventDied:
			for _, units := range [][]entity.Unit{combat.PlayerUnits, combat.EnemyUnits} {
				if i := slices.IndexFunc(units, func(u entity.Unit) bool { return u.ID == ev.TargetUnitID }); i >= 0 {
					units[i].Attributes = applyEvent(units[i].Attributes, ev)
					break
				}
			}
		case model.EventInvalid:
		}
	}
	return combat
}

// cloneLayers copies m and each unit's layer slice, so appends never reach
// the input. It returns a non-nil map.
func cloneLayers(m map[string][]model.SideLayer) map[string][]model.SideLayer {
	out := make(map[string][]model.SideLayer, len(m)+1)
	for k, v := range m {
		out[k] = slices.Clone(v)
	}
	return out
}

// applyEvent returns a copy of attrs with a unit event applied. Health has
// no floor: a unit goes below 0 mid-action and a dead unit keeps it (oracle
// 2026-12-13, item 1).
func applyEvent(attrs map[string]core.Attribute, ev model.Event) map[string]core.Attribute {
	switch ev.Kind {
	case model.EventDamaged:
		attrs = core.CopyAttributes(attrs)
		if h, ok := attrs["health"]; ok {
			h.Base -= ev.Value - ev.ShieldAbsorbed
			attrs["health"] = h
		}
		if s, ok := attrs["shields"]; ok {
			s.Base -= ev.ShieldAbsorbed
			attrs["shields"] = s
		}
	case model.EventShielded:
		attrs = core.CopyAttributes(attrs)
		if s, ok := attrs["shields"]; ok {
			s.Base += ev.Value
			attrs["shields"] = s
		} else if ev.Value > 0 {
			attrs["shields"] = core.Attribute{Name: "shields", Base: ev.Value, Min: 0}
		}
	case model.EventHealed:
		attrs = core.CopyAttributes(attrs)
		if h, ok := attrs["health"]; ok {
			top := h.Base
			if mh, ok := attrs["max_health"]; ok {
				top = mh.Base
			}
			h.Base = min(h.Base+ev.Value, top)
			attrs["health"] = h
		}
	case model.EventDied:
		attrs = core.CopyAttributes(attrs)
		if h, ok := attrs["health"]; ok {
			h.Base = min(h.Base, 0)
			attrs["health"] = h
		}
	case model.EventInvalid, model.EventManaGained, model.EventPipsChanged, model.EventSideBlanked, model.EventDieReadied:
	}
	return attrs
}
