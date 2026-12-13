package tea

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// Expedition structure (specs H, N): a zone's fights, the last its boss;
// the reward screen RewardDueAfter names after each win, then the next
// fight's card. Everything random happens in the Draw* Cmds; applying a
// drawn option is pure.

// RewardDue is the reward screen an expedition fight earns (spec N).
type RewardDue int

// Reward screens. DueNone is the zero value: no screen.
const (
	DueNone      RewardDue = iota
	DueLevelUp             // level-ups, else items
	DueItems               // items, else level-ups
	DueItemsOnly           // items, never level-ups (a replay)
)

// RewardDueAfter is the reward for winning fight of a zone of fights fights:
// counting from the expedition's start, a level-up after an odd fight and
// items after an even one or the boss. A replay of a cleared zone skips the
// level-ups and never falls back to one (spec N).
func RewardDueAfter(fight, fights int, replay bool) RewardDue {
	levelUp := fight%2 == 1 && fight < fights
	switch {
	case levelUp && replay:
		return DueNone
	case levelUp:
		return DueLevelUp
	case replay:
		return DueItemsOnly
	default:
		return DueItems
	}
}

// FightLabel is fight n's place in its expedition, "Fight 2/4 — Borderlands",
// or "" when the zone is unknown or n is outside it.
func FightLabel(c template.Content, zoneID string, n int) string {
	zone, ok := c.Route.Zone(zoneID)
	if !ok || n < 1 || n > zone.Fights {
		return ""
	}
	return fmt.Sprintf("Fight %d/%d — %s", n, zone.Fights, zone.Name)
}

func drawSeed(seed int64, fight, draw int) int64 {
	return seed + int64(fight)*1_000_003 + int64(draw)*7_919 + 104_729
}

func newRand(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }

// applyRewardOption applies a picked reward option. It returns the new roster
// and the new bag; neither input is modified. An item option appends its item
// to the end of the bag (spec G Q4); a level-up replaces its target unit.
func applyRewardOption(roster []entity.Unit, bag []string, died map[string]bool, opt model.RewardOption) ([]entity.Unit, []string) {
	out := slices.Clone(roster)
	switch opt.Kind {
	case model.KindItem:
		return out, append(slices.Clone(bag), opt.ItemID)
	case model.KindLevelUp:
		for i, u := range out {
			if u.ID == opt.TargetUnitID {
				out[i] = levelUpUnit(u, opt.LevelUpTemplate, died[u.ID])
			}
		}
	}
	return out, bag
}

// levelUpUnit replaces old with a copy of the next-level template tmpl. It
// keeps old's ID and Position; HP is the next fight's starting HP from the
// new max (the died flag survives the level-up); shields are 0. Equipped
// items are keyed by unit ID, so they stay (spec G Q1).
func levelUpUnit(old, tmpl entity.Unit, died bool) entity.Unit {
	u := entity.CopyUnit(tmpl, old.ID)
	u.Position = old.Position
	return nextFightVitals(u, died)
}

// levelUpEligible returns the roster's units that can level (their
// template has a role line with a non-empty next-level pool), keeping only
// those at the lowest level among them (spec E Q7), in roster order.
func levelUpEligible(c template.Content, roster []entity.Unit) []entity.Unit {
	var can []entity.Unit
	low := 0
	for _, u := range roster {
		line, ok := c.Lines[u.TemplateID]
		if !ok || len(c.Pool(line.Role, line.Level+1)) == 0 {
			continue
		}
		can = append(can, u)
		if low == 0 || line.Level < low {
			low = line.Level
		}
	}
	var out []entity.Unit
	for _, u := range can {
		if c.Lines[u.TemplateID].Level == low {
			out = append(out, u)
		}
	}
	return out
}

// drawLevelUpOptions offers up to 2 eligible units, each with a candidate
// drawn from its role's next-level pool (spec E Q8). RNG order: one Perm over
// the eligible units, then one Intn per offered unit's pool.
func drawLevelUpOptions(c template.Content, roster []entity.Unit, rng *rand.Rand) []model.RewardOption {
	eligible := levelUpEligible(c, roster)
	perm := rng.Perm(len(eligible))
	var opts []model.RewardOption
	for _, i := range perm[:min(2, len(perm))] {
		u := eligible[i]
		line := c.Lines[u.TemplateID]
		pool := c.Pool(line.Role, line.Level+1)
		tid := pool[rng.Intn(len(pool))]
		opts = append(opts, model.RewardOption{
			Label:           fmt.Sprintf("Level up — %s: %s → %s (level %d)", u.ID, u.TemplateID, tid, line.Level+1),
			Kind:            model.KindLevelUp,
			TargetUnitID:    u.ID,
			LevelUpTemplate: instantiate(c, tid, tid),
		})
	}
	return opts
}

// startingHP is a unit's HP at the start of the next fight: full, or half
// (floor, minimum 1) if it died in the fight just won (spec E Q2).
func startingHP(maxHP int, died bool) int {
	if !died {
		return maxHP
	}
	return max(1, maxHP/2)
}

// rosterAfterWin rebuilds the roster from the pre-fight roster, in its order:
// no unit is lost (spec E: no permadeath). A unit died if it is missing from
// combatUnits (removed at round end) or present and not alive. Each unit gets
// startingHP and zero shields. In-fight changes other than HP are dropped,
// since HP resets every fight. Returns the new roster and the died flag per unit.
func rosterAfterWin(prevRoster, combatUnits []entity.Unit) ([]entity.Unit, map[string]bool) {
	alive := make(map[string]bool, len(combatUnits))
	for _, u := range combatUnits {
		alive[u.ID] = u.IsAlive()
	}
	roster := make([]entity.Unit, 0, len(prevRoster))
	died := make(map[string]bool, len(prevRoster))
	for _, u := range prevRoster {
		u = entity.CopyUnit(u, u.ID)
		died[u.ID] = !alive[u.ID]
		roster = append(roster, nextFightVitals(u, died[u.ID]))
	}
	return roster, died
}

// nextFightVitals sets a unit's health to its starting HP for the next
// fight (spec E Q2) and its shields, if any, to 0.
func nextFightVitals(u entity.Unit, died bool) entity.Unit {
	hp := u.Attributes["health"]
	hp.Base = startingHP(u.Attributes["max_health"].Base, died)
	u = withAttribute(u, "health", hp)
	if sh, ok := u.Attributes["shields"]; ok {
		sh.Base = 0
		u = withAttribute(u, "shields", sh)
	}
	return u
}

func withAttribute(u entity.Unit, name string, attr core.Attribute) entity.Unit {
	attrs := maps.Clone(u.Attributes)
	attrs[name] = attr
	u.Attributes = attrs
	return u
}

func instantiate(c template.Content, templateID, instanceID string) entity.Unit {
	u := entity.CopyUnit(c.Units[templateID], instanceID)
	u.TemplateID = templateID
	return u
}

// StartingRoles are the template IDs of the player's five level-1 role units,
// in roster order (spec E Q3).
var StartingRoles = []string{"warrior", "archer", "knight", "cleric", "rogue"}

// StartingRoster builds the run's fixed party: player_1..player_5 from
// StartingRoles at board positions 0, 2, 4, 6, 8. No equipment. Errors name a
// missing template.
func StartingRoster(c template.Content) ([]entity.Unit, error) {
	var roster []entity.Unit
	for i, tid := range StartingRoles {
		t, ok := c.Units[tid]
		if !ok {
			return nil, fmt.Errorf("starting roster: unknown unit template %q", tid)
		}
		if attr := template.MissingHPAttribute(t); attr != "" {
			return nil, fmt.Errorf("starting roster: unit template %q has no %s", tid, attr)
		}
		if line, ok := c.Lines[tid]; !ok || line.Level != 1 {
			return nil, fmt.Errorf("starting roster: unit template %q is not a level-1 role template", tid)
		}
		u := instantiate(c, tid, fmt.Sprintf("player_%d", i+1))
		u.Position = 2 * i
		roster = append(roster, u)
	}
	return roster, nil
}

// instantiateEncounter builds the enemy board units, enemy_1..enemy_n.
func instantiateEncounter(enc template.EncounterTemplate, c template.Content) []entity.Unit {
	var units []entity.Unit
	for i, tid := range enc.Units {
		units = append(units, instantiate(c, tid, fmt.Sprintf("enemy_%d", i+1)))
	}
	return units
}

// encounterPool returns the encounters of zone with the given boss flag,
// sorted by ID (Content.Encounters is sorted).
func encounterPool(c template.Content, zone string, boss bool) []template.EncounterTemplate {
	var out []template.EncounterTemplate
	for _, e := range c.Encounters {
		if e.Zone == zone && e.Boss == boss {
			out = append(out, e)
		}
	}
	return out
}

// drawItemOptions offers up to 3 distinct item templates, uniformly, from all
// items (spec G Q4). RNG order: one Perm over the sorted item IDs. roster is
// unused; it keeps the shape of drawLevelUpOptions.
func drawItemOptions(c template.Content, _ []entity.Unit, rng *rand.Rand) []model.RewardOption {
	ids := slices.Sorted(maps.Keys(c.Items))
	perm := rng.Perm(len(ids))
	var opts []model.RewardOption
	for _, i := range perm[:min(3, len(perm))] {
		it := c.Items[ids[i]]
		opts = append(opts, model.RewardOption{
			Kind:   model.KindItem,
			Label:  it.Name + " — " + it.Description,
			ItemID: it.ID,
		})
	}
	return opts
}

// DrawRewardOptions draws one reward screen (spec E Q8, spec G Q4): level-up
// options when levelUpDue, else items; if the due type yields no option, the
// other type, from the same RNG. Empty Options means neither was eligible
// (D10 skip).
func DrawRewardOptions(c template.Content, seed int64, roster []entity.Unit, due RewardDue, fight, draw int) model.Cmd {
	return func() model.Msg {
		rng := newRand(drawSeed(seed, fight, draw))
		first, second := drawItemOptions, drawLevelUpOptions
		switch due {
		case DueLevelUp:
			first, second = drawLevelUpOptions, drawItemOptions
		case DueItemsOnly:
			second = nil
		case DueNone:
			return model.RewardOptionsDrawn{}
		case DueItems:
		}
		opts := first(c, roster, rng)
		if len(opts) == 0 && second != nil {
			opts = second(c, roster, rng)
		}
		return model.RewardOptionsDrawn{Options: opts}
	}
}

// DrawNextFight draws fight of an expedition into zoneID (specs H, N): an
// encounter from the zone's normal pool, or the boss pool for its last
// fight. A pool of more than one leaves out prevEncounterID, so a fight
// never repeats the one before it when it can. RNG order: one Intn over the
// pool. It returns nil for an unknown zone or a fight outside it.
func DrawNextFight(c template.Content, seed int64, zoneID string, fight, draw int, prevEncounterID string) model.Cmd {
	return func() model.Msg {
		zone, ok := c.Route.Zone(zoneID)
		if !ok || fight < 1 || fight > zone.Fights {
			return nil
		}
		boss := fight == zone.Fights
		pool := encounterPool(c, zone.ID, boss)
		if len(pool) > 1 {
			pool = slices.DeleteFunc(slices.Clone(pool), func(e template.EncounterTemplate) bool { return e.ID == prevEncounterID })
		}
		if len(pool) == 0 {
			return nil
		}
		enc := pool[newRand(drawSeed(seed, fight, draw)).Intn(len(pool))]
		return model.NextFightDrawn{Fight: model.FightOption{
			EncounterID: enc.ID,
			Name:        enc.Name,
			ZoneName:    zone.Name,
			Fight:       fight,
			Fights:      zone.Fights,
			Boss:        boss,
			EnemyUnits:  instantiateEncounter(enc, c),
		}}
	}
}

// NextFightUnit returns the unit a roster unit fights as next (spec G Q1):
// a unit with slots' items folded in, at the starting HP of its
// effective max (half if it died last fight).
// It is pure and never aliases u. The party view shows this unit.
func NextFightUnit(u entity.Unit, slots [2]string, items map[string]template.ItemTemplate, died bool) entity.Unit {
	eff := template.EffectiveUnit(u, slots, items)
	hp := eff.Attributes["health"]
	hp.Base = startingHP(eff.Attributes["max_health"].Base, died)
	return withAttribute(eff, "health", hp)
}

// newCombat builds a fight from the roster and the enemies. Each player
// unit fights as its effective unit (spec G Q1): the roster unit with
// its equipped items folded in, at the starting HP of its effective max.
// Enemies are copied unfolded.
func newCombat(roster, enemies []entity.Unit, equipped map[string][2]string, items map[string]template.ItemTemplate, died map[string]bool) model.CombatModel {
	players := make([]entity.Unit, len(roster))
	for i, u := range roster {
		players[i] = NextFightUnit(u, equipped[u.ID], items, died[u.ID])
	}
	return model.CombatModel{
		Phase:       model.CombatActive,
		PlayerUnits: players,
		EnemyUnits:  DeepCopyUnits(enemies),
		Log:         []model.LogLine{{Text: "Combat started"}},
	}
}
