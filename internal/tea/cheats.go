package tea

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// CheatSpec is one cheat the CLI (-cheat) and the game's debug keys share.
type CheatSpec struct {
	Name  string
	Usage string
	Build func(args string) (model.Msg, error)
}

// Cheats lists every cheat, in a fixed order.
func Cheats() []CheatSpec {
	return []CheatSpec{
		{Name: "win", Usage: "win: win the current fight", Build: func(args string) (model.Msg, error) {
			if args != "" {
				return nil, fmt.Errorf("win takes no arguments")
			}
			return model.FightWon{}, nil
		}},
		{Name: "hp", Usage: "hp=<unit>:<n>: set a unit's health in a live fight", Build: func(args string) (model.Msg, error) {
			unit, n, ok := strings.Cut(args, ":")
			hp, err := strconv.Atoi(n)
			if !ok || unit == "" || err != nil {
				return nil, fmt.Errorf("hp wants <unit>:<n>, got %q", args)
			}
			return model.HealthSet{UnitID: unit, HP: hp}, nil
		}},
		{Name: "item", Usage: "item=<id>: put a reward-pool item in the bag", Build: func(args string) (model.Msg, error) {
			if args == "" {
				return nil, fmt.Errorf("item wants an item id")
			}
			return model.ItemGranted{ItemID: args}, nil
		}},
	}
}

// ParseCheat builds the cheat Msg for "name" or "name=args".
func ParseCheat(s string) (model.Msg, error) {
	name, args, _ := strings.Cut(s, "=")
	for _, c := range Cheats() {
		if c.Name == name {
			return c.Build(args)
		}
	}
	return nil, fmt.Errorf("unknown cheat %q", name)
}

func (m Model) handleHealthSet(msg model.HealthSet) (Model, model.Cmd) {
	switch m.Phase {
	case model.PhaseCombat:
		if m.Combat.Phase != model.CombatActive {
			return m, nil
		}
		hp, top, ok := unitHealth(m.Combat.PlayerUnits, msg.UnitID)
		if !ok {
			hp, top, ok = unitHealth(m.Combat.EnemyUnits, msg.UnitID)
		}
		if !ok || hp <= 0 { // no health, or dead: normal play never revives
			return m, nil
		}
		combat := m.Combat
		combat.PlayerUnits = slices.Clone(combat.PlayerUnits)
		combat.EnemyUnits = slices.Clone(combat.EnemyUnits)
		v := min(max(msg.HP, 0), top)
		updateUnitHealth(combat.PlayerUnits, msg.UnitID, v)
		updateUnitHealth(combat.EnemyUnits, msg.UnitID, v)
		combat.EnemyTargets = pruneDeadTargets(combat.EnemyTargets, combat.EnemyUnits, combat.PlayerUnits)
		combat.EnemyDefenseTargets = pruneDeadTargets(combat.EnemyDefenseTargets, combat.EnemyUnits, combat.EnemyUnits)
		m.Combat = combat
		if m.HasUndo {
			m = m.startUndo() // undo replays from its floor: never past a cheat
		}
		if m.checkCombatEnd() != model.VictorNone {
			return m.applyCombatEnd()
		}
		return m, nil
	case model.PhaseMenu, model.PhaseInterCombat, model.PhaseCampaignWon, model.PhaseHub, model.PhaseExpeditionEnded:
		// Between fights: refused. Every fight starts its units at full
		// health, so a roster HP would never be seen.
	}
	return m, nil
}

// unitHealth returns the health and max health of unit id in units, if it
// has both.
func unitHealth(units []entity.Unit, id string) (hp, top int, ok bool) {
	for _, u := range units {
		if u.ID != id {
			continue
		}
		h, okH := u.Attributes["health"]
		mx, okM := u.Attributes["max_health"]
		return h.Base, mx.Base, okH && okM
	}
	return 0, 0, false
}

func (m Model) handleItemGranted(msg model.ItemGranted) (Model, model.Cmd) {
	if m.Phase != model.PhaseInterCombat && m.Phase != model.PhaseCombat && m.Phase != model.PhaseHub {
		return m, nil
	}
	if _, ok := m.Content.Items[msg.ItemID]; !ok {
		return m, nil
	}
	m.Bag = append(slices.Clip(m.Bag), msg.ItemID)
	return m, nil
}
