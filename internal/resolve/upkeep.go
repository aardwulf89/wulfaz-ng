package resolve

import (
	"slices"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// Upkeep returns the end-of-round upkeep events (Ref §12; oracle
// 2026-12-13, item 4). Monsters, then heroes, each in line order: a living
// unit nets its poison against its regen, which ignores shields and
// vulnerable, then its timers tick. Deaths come once, after every unit: each
// unit alive when the upkeep began and at 0 hp or less dies, heroes then
// monsters, as in the death loop.
func Upkeep(combat model.CombatModel) []model.Event {
	var events []model.Event
	emit := func(ev model.Event) {
		events = append(events, ev)
		combat = Apply(combat, []model.Event{ev})
	}
	alive := map[string]bool{}
	for _, u := range slices.Concat(combat.EnemyUnits, combat.PlayerUnits) {
		alive[u.ID] = u.IsAlive()
	}
	for _, u := range slices.Concat(combat.EnemyUnits, combat.PlayerUnits) {
		if !alive[u.ID] {
			continue
		}
		st := combat.Statuses[u.ID]
		switch net := st.Regen - st.Poison; {
		case net > 0:
			emit(model.Event{Kind: model.EventHealed, TargetUnitID: u.ID, Value: net})
		case net < 0:
			emit(model.Event{Kind: model.EventDamaged, TargetUnitID: u.ID, Value: -net})
		}
		emit(model.Event{Kind: model.EventUpkeepTicked, TargetUnitID: u.ID})
	}
	for _, u := range slices.Concat(combat.PlayerUnits, combat.EnemyUnits) {
		if alive[u.ID] && !u.IsAlive() {
			emit(model.Event{Kind: model.EventDied, TargetUnitID: u.ID})
		}
	}
	return events
}

// netPoisonLoss is the hp u loses at upkeep: its poison past its regen
// (Ref §13.3: regen never adds to a projection).
func netPoisonLoss(combat model.CombatModel, u entity.Unit) int {
	st := combat.Statuses[u.ID]
	return max(0, st.Poison-st.Regen)
}
