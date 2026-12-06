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

func eventEligible(ev template.EventTemplate, roster []entity.Unit) bool {
	if ev.Effect.Kind != template.EffectUpgradeDie {
		return false
	}
	for _, u := range roster {
		if len(upgradeableDice(u)) > 0 {
			return true
		}
	}
	return false
}

// dieSlot names one die of one unit: a face-upgrade target, used at most once
// per reward screen.
type dieSlot struct {
	UnitID string
	Die    int
}

// resolveEventOption picks an upgrade target as spec A did (a random unit, then
// a random die, then that die's lowest non-blank face, first index on ties),
// among dice not yet used on this screen. It reports false when no unit has an
// unused upgradeable die. It does not write into used.
func resolveEventOption(ev template.EventTemplate, roster []entity.Unit, used map[dieSlot]bool, rng *rand.Rand) (model.EventOption, bool) {
	free := func(u entity.Unit) []int {
		var idx []int
		for _, i := range upgradeableDice(u) {
			if !used[dieSlot{u.ID, i}] {
				idx = append(idx, i)
			}
		}
		return idx
	}
	var candidates []entity.Unit
	for _, u := range roster {
		if len(free(u)) > 0 {
			candidates = append(candidates, u)
		}
	}
	if len(candidates) == 0 {
		return model.EventOption{}, false
	}
	target := candidates[rng.Intn(len(candidates))]
	dice := free(target)
	dieIdx := dice[rng.Intn(len(dice))]
	faceIdx := weakestFace(target.Dice[dieIdx])
	return model.EventOption{
		EventID:      ev.ID,
		Label:        fmt.Sprintf("%s — %s (%s, die %d)", ev.Name, ev.Description, target.ID, dieIdx+1),
		Kind:         ev.Effect.Kind,
		Amount:       ev.Effect.Amount,
		TargetUnitID: target.ID,
		DieIndex:     dieIdx,
		FaceIndex:    faceIdx,
	}, true
}

// applyEventOption returns a new roster with the option's face upgrade applied.
func applyEventOption(roster []entity.Unit, opt model.EventOption) []entity.Unit {
	out := make([]entity.Unit, len(roster))
	copy(out, roster)
	if opt.Kind != template.EffectUpgradeDie {
		return out
	}
	for i, u := range out {
		if u.ID != opt.TargetUnitID {
			continue
		}
		dice := entity.CopyDiceSlice(u.Dice)
		dice[opt.DieIndex].Faces[opt.FaceIndex].Value += opt.Amount
		u.Dice = dice
		out[i] = u
	}
	return out
}

// applyRewardOption applies a picked reward option. It returns the new roster
// and the new face-upgrade records; neither input is modified. An upgrade_die
// option raises its face and appends its record to the target's (spec E Q9).
func applyRewardOption(roster []entity.Unit, ups map[string][]model.FaceUpgrade, died map[string]bool, opt model.EventOption) ([]entity.Unit, map[string][]model.FaceUpgrade) {
	switch opt.Kind {
	case template.EffectUpgradeDie:
		out := maps.Clone(ups)
		if out == nil {
			out = map[string][]model.FaceUpgrade{}
		}
		rec := model.FaceUpgrade{Die: opt.DieIndex, Face: opt.FaceIndex, Amount: opt.Amount}
		out[opt.TargetUnitID] = append(slices.Clone(ups[opt.TargetUnitID]), rec)
		return applyEventOption(roster, opt), out
	case model.KindLevelUp:
		out := slices.Clone(roster)
		for i, u := range out {
			if u.ID == opt.TargetUnitID {
				out[i] = levelUpUnit(u, opt.LevelUpTemplate, died[u.ID], ups[u.ID])
			}
		}
		return out, ups
	}
	return slices.Clone(roster), ups
}

// levelUpUnit replaces old with a copy of the next-level template tmpl. It
// keeps old's ID and Position; HP is the next fight's starting HP from the
// new max (the died flag survives the level-up); shields are 0; recorded face
// upgrades are re-applied (spec E Q9).
func levelUpUnit(old, tmpl entity.Unit, died bool, ups []model.FaceUpgrade) entity.Unit {
	u := entity.CopyUnit(tmpl, old.ID)
	u.Position = old.Position
	u = nextFightVitals(u, died)
	u.Dice = reapplyFaceUpgrades(u.Dice, ups)
	return u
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
func drawLevelUpOptions(c template.Content, roster []entity.Unit, rng *rand.Rand) []model.EventOption {
	eligible := levelUpEligible(c, roster)
	perm := rng.Perm(len(eligible))
	var opts []model.EventOption
	for _, i := range perm[:min(2, len(perm))] {
		u := eligible[i]
		line := c.Lines[u.TemplateID]
		pool := c.Pool(line.Role, line.Level+1)
		tid := pool[rng.Intn(len(pool))]
		opts = append(opts, model.EventOption{
			Label:           fmt.Sprintf("Level up — %s: %s → %s (level %d)", u.ID, u.TemplateID, tid, line.Level+1),
			Kind:            model.KindLevelUp,
			TargetUnitID:    u.ID,
			LevelUpTemplate: instantiate(c, tid, tid),
		})
	}
	return opts
}

// weakestFace returns the index of the die's lowest non-blank face (first on
// ties), or -1 if every face is blank.
func weakestFace(d entity.Die) int {
	idx := -1
	for i, f := range d.Faces {
		if f.Type != entity.DieBlank && (idx < 0 || f.Value < d.Faces[idx].Value) {
			idx = i
		}
	}
	return idx
}

// reapplyFaceUpgrades returns a copy of dice with each recorded upgrade
// applied in order (spec E Q9): to the recorded face if it exists and is not
// blank, else to that die's weakest non-blank face; a missing die or an
// all-blank die takes no effect.
func reapplyFaceUpgrades(dice []entity.Die, ups []model.FaceUpgrade) []entity.Die {
	out := entity.CopyDiceSlice(dice)
	for _, up := range ups {
		if up.Die < 0 || up.Die >= len(out) {
			continue
		}
		faces := out[up.Die].Faces
		face := up.Face
		if face < 0 || face >= len(faces) || faces[face].Type == entity.DieBlank {
			face = weakestFace(out[up.Die])
		}
		if face < 0 {
			continue
		}
		faces[face].Value += up.Amount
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

// drawFaceOptions draws up to 3 face-upgrade options with distinct (unit, die)
// targets (spec E). Each option picks its event uniformly from the eligible
// events, so an event may repeat with another target. RNG order per option:
// event, unit, die.
func drawFaceOptions(c template.Content, roster []entity.Unit, rng *rand.Rand) []model.EventOption {
	var eligible []template.EventTemplate
	for _, ev := range c.Events {
		if eventEligible(ev, roster) {
			eligible = append(eligible, ev)
		}
	}
	used := map[dieSlot]bool{}
	var opts []model.EventOption
	for len(eligible) > 0 && len(opts) < 3 {
		opt, ok := resolveEventOption(eligible[rng.Intn(len(eligible))], roster, used, rng)
		if !ok {
			break
		}
		used[dieSlot{opt.TargetUnitID, opt.DieIndex}] = true
		opts = append(opts, opt)
	}
	return opts
}

// DrawRewardOptions draws one reward screen (spec E Q8): level-up options when
// levelUpDue, else face upgrades; if the due type yields no option, the other
// type, from the same RNG. Empty Options means neither was eligible (D10 skip).
func DrawRewardOptions(c template.Content, seed int64, roster []entity.Unit, levelUpDue bool, fight, draw int) model.Cmd {
	return func() model.Msg {
		rng := newRand(drawSeed(seed, fight, draw))
		first, second := drawFaceOptions, drawLevelUpOptions
		if levelUpDue {
			first, second = drawLevelUpOptions, drawFaceOptions
		}
		opts := first(c, roster, rng)
		if len(opts) == 0 {
			opts = second(c, roster, rng)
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
