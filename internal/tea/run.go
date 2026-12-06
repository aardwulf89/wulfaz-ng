package tea

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strings"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// Run structure (Wave 9): reward screens between fights and tiered fight choice.
// Everything random happens in the Draw* Cmds; applying a drawn option is pure.

var tierOrder = []string{template.TierEasy, template.TierMedium, template.TierHard}

// PicksForTier returns how many reward screens follow a win at tier.
func PicksForTier(tier string) int {
	switch tier {
	case template.TierEasy:
		return 1
	case template.TierMedium:
		return 2
	case template.TierHard:
		return 3
	}
	return 0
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

// levelUpEligible returns the roster's regular units that can level (their
// template has a role line with a non-empty next-level pool), keeping only
// those at the lowest level among them (spec E Q7), in roster order.
func levelUpEligible(c template.Content, roster []entity.Unit) []entity.Unit {
	var can []entity.Unit
	low := 0
	for _, u := range roster {
		line, ok := c.Lines[u.TemplateID]
		if u.IsCommand() || !ok || len(c.Pool(line.Role, line.Level+1)) == 0 {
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
// no unit is lost (spec E: no permadeath). A non-command unit died if it is
// missing from combatUnits (removed at round end) or present and not alive.
// Each such unit gets startingHP and zero shields; commanders are copied
// unchanged. In-fight changes other than HP are dropped, since HP resets
// every fight. Returns the new roster and the died flag per non-command unit.
func rosterAfterWin(prevRoster, combatUnits []entity.Unit) ([]entity.Unit, map[string]bool) {
	alive := make(map[string]bool, len(combatUnits))
	for _, u := range combatUnits {
		alive[u.ID] = u.IsAlive()
	}
	roster := make([]entity.Unit, 0, len(prevRoster))
	died := make(map[string]bool, len(prevRoster))
	for _, u := range prevRoster {
		u = entity.CopyUnit(u, u.ID)
		if u.IsCommand() {
			roster = append(roster, u)
			continue
		}
		died[u.ID] = !alive[u.ID]
		roster = append(roster, nextFightVitals(u, died[u.ID]))
	}
	return roster, died
}

// nextFightVitals sets a regular unit's health to its starting HP for the next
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
var StartingRoles = []string{"brawler", "gunner", "guardian", "medic", "vanguard"}

// StartingRoster builds the run's fixed party: the player command unit
// (player_cmd, off-board), then player_1..player_5 from StartingRoles at board
// positions 0, 2, 4, 6, 8. No equipment. Errors name a missing template.
func StartingRoster(c template.Content) ([]entity.Unit, error) {
	if _, ok := c.Units["player_command"]; !ok {
		return nil, fmt.Errorf("starting roster: unknown unit template %q", "player_command")
	}
	cmd := instantiate(c, "player_command", "player_cmd")
	cmd.Position = -1
	roster := []entity.Unit{cmd}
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

// instantiateEncounter builds enemy units: command first, then board units.
func instantiateEncounter(enc template.EncounterTemplate, c template.Content) []entity.Unit {
	cmd := instantiate(c, enc.Command, "enemy_cmd")
	cmd.Position = -1
	units := []entity.Unit{cmd}
	for i, tid := range enc.Units {
		units = append(units, instantiate(c, tid, fmt.Sprintf("enemy_%d", i+1)))
	}
	return units
}

func fightLabel(enc template.EncounterTemplate, picks int) string {
	names := make([]string, len(enc.Units))
	for i, tid := range enc.Units {
		names[i] = strings.ReplaceAll(tid, "_", " ")
	}
	tier := strings.ToUpper(enc.Tier[:1]) + enc.Tier[1:]
	noun := "picks"
	if picks == 1 {
		noun = "pick"
	}
	return fmt.Sprintf("%s — %s (%s) → %d %s", tier, enc.Name, strings.Join(names, ", "), picks, noun)
}

func encountersOfTier(c template.Content, tier string) []template.EncounterTemplate {
	var out []template.EncounterTemplate
	for _, e := range c.Encounters {
		if e.Tier == tier {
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
func DrawRewardOptions(c template.Content, seed int64, roster []entity.Unit, levelUpDue bool, fight, draw int) model.Cmd {
	return func() model.Msg {
		rng := newRand(drawSeed(seed, fight, draw))
		first, second := drawItemOptions, drawLevelUpOptions
		if levelUpDue {
			first, second = drawLevelUpOptions, drawItemOptions
		}
		opts := first(c, roster, rng)
		if len(opts) == 0 {
			opts = second(c, roster, rng)
		}
		return model.RewardOptionsDrawn{Options: opts}
	}
}

// DrawFightOptions draws one encounter per tier (easy, medium, hard).
func DrawFightOptions(c template.Content, seed int64, fight, draw int) model.Cmd {
	return func() model.Msg {
		rng := newRand(drawSeed(seed, fight, draw))
		var opts []model.FightOption
		for _, tier := range tierOrder {
			pool := encountersOfTier(c, tier)
			if len(pool) == 0 {
				continue
			}
			enc := pool[rng.Intn(len(pool))]
			picks := PicksForTier(tier)
			opts = append(opts, model.FightOption{
				EncounterID: enc.ID,
				Label:       fightLabel(enc, picks),
				Tier:        tier,
				Picks:       picks,
				EnemyUnits:  instantiateEncounter(enc, c),
			})
		}
		return model.FightOptionsDrawn{Options: opts}
	}
}

// DrawFirstFight starts the run's first fight against a random easy encounter.
func DrawFirstFight(c template.Content, seed int64, roster []entity.Unit) model.Cmd {
	return func() model.Msg {
		pool := encountersOfTier(c, template.TierEasy)
		enc := pool[newRand(drawSeed(seed, 0, 0)).Intn(len(pool))]
		// The run starts with empty slots: nothing to fold.
		return model.CombatStarted{Combat: newCombat(roster, instantiateEncounter(enc, c), nil, c.Items, nil), Tier: enc.Tier}
	}
}

// NextFightUnit returns the unit a roster unit fights as next (spec G Q1):
// a regular unit with slots' items folded in, at the starting HP of its
// effective max (half if it died last fight); a commander copied unfolded.
// It is pure and never aliases u. The party view shows this unit.
func NextFightUnit(u entity.Unit, slots [2]string, items map[string]template.ItemTemplate, died bool) entity.Unit {
	if u.IsCommand() {
		return entity.CopyUnit(u, u.ID)
	}
	eff := template.EffectiveUnit(u, slots, items)
	hp := eff.Attributes["health"]
	hp.Base = startingHP(eff.Attributes["max_health"].Base, died)
	return withAttribute(eff, "health", hp)
}

// newCombat builds a fight from the roster and the enemies. Each regular
// player unit fights as its effective unit (spec G Q1): the roster unit with
// its equipped items folded in, at the starting HP of its effective max.
// Commanders and enemies are copied unfolded.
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
