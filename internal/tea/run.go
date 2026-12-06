package tea

import (
	"fmt"
	"maps"
	"math/rand"
	"strings"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// Run structure (Wave 9): event options between fights and tiered fight choice.
// Everything random happens in the Draw* Cmds; applying a drawn option is pure.

var tierOrder = []string{template.TierEasy, template.TierMedium, template.TierHard}

// PicksForTier returns how many event pick screens follow a win at tier.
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

// boardWidth sums combat_width over non-command units (packed board, D11).
func boardWidth(roster []entity.Unit) int {
	w := 0
	for _, u := range roster {
		if !u.IsCommand() {
			w += template.UnitWidth(u)
		}
	}
	return w
}

func isDamaged(u entity.Unit) bool {
	maxHP, ok := u.Attributes["max_health"]
	return ok && u.Attributes["health"].Base < maxHP.Base
}

// upgradeableDice returns indices of dice that have at least one non-blank face.
func upgradeableDice(u entity.Unit) []int {
	var idx []int
	for i, d := range u.Dice {
		for _, f := range d.Faces {
			if f.Type != entity.DieBlank {
				idx = append(idx, i)
				break
			}
		}
	}
	return idx
}

func eventEligible(ev template.EventTemplate, roster []entity.Unit, c template.Content) bool {
	switch ev.Effect.Kind {
	case template.EffectRepair:
		for _, u := range roster {
			if isDamaged(u) {
				return true
			}
		}
	case template.EffectRecruit:
		tmpl, ok := c.Units[ev.Effect.Unit]
		return ok && boardWidth(roster)+template.UnitWidth(tmpl) <= template.BoardWidth
	case template.EffectUpgradeDie:
		for _, u := range roster {
			if len(upgradeableDice(u)) > 0 {
				return true
			}
		}
	}
	return false
}

// resolveEventOption decides an eligible event's random parts and label.
func resolveEventOption(ev template.EventTemplate, roster []entity.Unit, c template.Content, rng *rand.Rand, recruitID string) model.EventOption {
	opt := model.EventOption{
		EventID: ev.ID,
		Label:   ev.Name + " — " + ev.Description,
		Kind:    ev.Effect.Kind,
		Amount:  ev.Effect.Amount,
	}
	switch ev.Effect.Kind {
	case template.EffectRecruit:
		opt.Recruit = instantiate(c, ev.Effect.Unit, recruitID)
	case template.EffectUpgradeDie:
		var candidates []entity.Unit
		for _, u := range roster {
			if len(upgradeableDice(u)) > 0 {
				candidates = append(candidates, u)
			}
		}
		target := candidates[rng.Intn(len(candidates))]
		dice := upgradeableDice(target)
		dieIdx := dice[rng.Intn(len(dice))]
		faceIdx := -1
		for i, f := range target.Dice[dieIdx].Faces {
			if f.Type != entity.DieBlank && (faceIdx < 0 || f.Value < target.Dice[dieIdx].Faces[faceIdx].Value) {
				faceIdx = i
			}
		}
		opt.TargetUnitID, opt.DieIndex, opt.FaceIndex = target.ID, dieIdx, faceIdx
		opt.Label += " (" + target.ID + ")"
	}
	return opt
}

// applyEventOption returns a new roster with the option's effect applied.
func applyEventOption(roster []entity.Unit, opt model.EventOption) []entity.Unit {
	out := make([]entity.Unit, len(roster), len(roster)+1)
	copy(out, roster)
	switch opt.Kind {
	case template.EffectRepair:
		for i, u := range out {
			maxHP, ok := u.Attributes["max_health"]
			if !ok {
				continue
			}
			hp := u.Attributes["health"]
			hp.Base = min(hp.Base+opt.Amount, maxHP.Base)
			out[i] = withAttribute(u, "health", hp)
		}
	case template.EffectRecruit:
		out = append(out, entity.CopyUnit(opt.Recruit, opt.Recruit.ID))
	case template.EffectUpgradeDie:
		for i, u := range out {
			if u.ID != opt.TargetUnitID {
				continue
			}
			dice := entity.CopyDiceSlice(u.Dice)
			dice[opt.DieIndex].Faces[opt.FaceIndex].Value += opt.Amount
			u.Dice = dice
			out[i] = u
		}
	}
	return out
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
		hp := u.Attributes["health"]
		hp.Base = startingHP(u.Attributes["max_health"].Base, died[u.ID])
		u = withAttribute(u, "health", hp)
		if sh, ok := u.Attributes["shields"]; ok {
			sh.Base = 0
			u = withAttribute(u, "shields", sh)
		}
		roster = append(roster, u)
	}
	return roster, died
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
		if _, ok := c.Units[tid]; !ok {
			return nil, fmt.Errorf("starting roster: unknown unit template %q", tid)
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

// DrawEventOptions draws up to 3 distinct eligible event options.
func DrawEventOptions(c template.Content, seed int64, roster []entity.Unit, fight, draw int) model.Cmd {
	return func() model.Msg {
		rng := newRand(drawSeed(seed, fight, draw))
		var eligible []template.EventTemplate
		for _, ev := range c.Events {
			if eventEligible(ev, roster, c) {
				eligible = append(eligible, ev)
			}
		}
		perm := rng.Perm(len(eligible))
		n := min(3, len(eligible))
		opts := make([]model.EventOption, 0, n)
		for i := 0; i < n; i++ {
			id := fmt.Sprintf("recruit_f%d_d%d_o%d", fight, draw, i)
			opts = append(opts, resolveEventOption(eligible[perm[i]], roster, c, rng, id))
		}
		return model.EventOptionsDrawn{Options: opts}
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
		return model.CombatStarted{Combat: newCombat(roster, instantiateEncounter(enc, c)), Tier: enc.Tier}
	}
}

func newCombat(roster, enemies []entity.Unit) model.CombatModel {
	return model.CombatModel{
		Phase:       model.CombatActive,
		PlayerUnits: DeepCopyUnits(roster),
		EnemyUnits:  DeepCopyUnits(enemies),
		Log:         []model.LogLine{{Text: "Combat started"}},
	}
}
