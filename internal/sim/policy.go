package sim

import (
	"math/rand"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
	"wulfaz/internal/tea"
)

// Policy picks one of the listed actions.
type Policy interface {
	Choose(m tea.Model, acts []tea.Action, rng *rand.Rand) int
}

// ScoreReads names the Model fields Score reads; backstop 4 checks every
// field it names still exists.
var ScoreReads = []string{"Phase", "FightNumber", "Campaign.Cleared", "Expedition.Outcome", "Bag", "Equipped", "PlayerRoster", "Combat.PlayerUnits", "Combat.EnemyUnits"}

// ScoreIgnores names the Model fields (or prefixes) Score leaves out on
// purpose, each with its reason. The report warns about a changed field in
// neither list: a new mechanic the bot's Score cannot see (J1 final review).
var ScoreIgnores = map[string]string{
	"Combat.History":               "the turn's dice-use record: Score reads what the uses did, not the record",
	"Combat.Fled":                  "a fled monster has left EnemyUnits, which Score reads; the list only replays its exit",
	"Combat.SideLayers":            "turn state: a single-use side blanks for the fight; Score reads its outcome in unit health",
	"Combat.Statuses":              "statuses: Score reads their outcome in unit health",
	"ChoiceType":                   "run flow: Score reads where the run got to, not the screens on the way",
	"RewardOptions":                "run flow: Score reads where the run got to, not the screens on the way",
	"NextFight":                    "run flow: Score reads where the run got to, not the screens on the way",
	"HasNextFight":                 "run flow: Score reads where the run got to, not the screens on the way",
	"CurrentEncounterID":           "run flow: Score reads where the run got to, not the screens on the way",
	"DrawCounter":                  "run flow: Score reads where the run got to, not the screens on the way",
	"DiedLastFight":                "run flow: Score reads where the run got to, not the screens on the way",
	"Campaign.Expeditions":         "run flow: Score reads where the run got to, not the screens on the way",
	"Campaign.ZoneID":              "run flow: Score reads where the run got to, not the screens on the way",
	"Campaign.Replay":              "run flow: Score reads where the run got to, not the screens on the way",
	"Campaign.HasSnapshot":         "the expedition's start party: a defeat restores it, and Score reads the outcome",
	"Campaign.Snapshot":            "the expedition's start party: a defeat restores it, and Score reads the outcome",
	"Expedition.ZoneID":            "the results screen's text",
	"Expedition.Fight":             "the results screen's text",
	"Expedition.LostTo":            "the results screen's text",
	"Expedition.Unlocked":          "the results screen's text",
	"Expedition.LevelUps":          "the results screen's text",
	"Expedition.Items":             "the results screen's text",
	"ItemDrag":                     "a drag in progress: the drop changes Bag/Equipped, which Score reads",
	"Combat.ActivatedDice":         "turn state: Score reads its outcome in unit health",
	"Combat.DicePhase":             "turn state: Score reads its outcome in unit health",
	"Combat.EndTurnConfirmPending": "turn state: Score reads its outcome in unit health",
	"Combat.EnemyDefenseTargets":   "turn state: Score reads its outcome in unit health",
	"Combat.EnemyTargets":          "turn state: Score reads its outcome in unit health",
	"Combat.PlayerTargets":         "turn state: Score reads its outcome in unit health",
	"Combat.InitialRerolls":        "turn state: Score reads its outcome in unit health",
	"Combat.RerollsRemaining":      "turn state: Score reads its outcome in unit health",
	"Combat.RolledDice":            "turn state: Score reads its outcome in unit health",
	"Combat.Round":                 "turn state: Score reads its outcome in unit health",
	"Combat.SelectedUnitID":        "turn state: Score reads its outcome in unit health",
	"Combat.SelectedSpell":         "turn state: Score reads its outcome in unit health",
	"Combat.Mana":                  "a resource: Score reads its outcome in unit health once Burst spends it",
	"Combat.UsableDiceRemaining":   "turn state: Score reads its outcome in unit health",
	"Combat.Phase":                 "turn state: Score reads its outcome in unit health",
	"Combat.Victor":                "turn state: Score reads its outcome in unit health",
	"Combat.Log":                   "presentation record: the view's, not the game state",
	"Combat.NextActionSeq":         "presentation record: the view's, not the game state",
	"Combat.Schedule":              "presentation record: the view's, not the game state",
	"Combat.ScheduleTail":          "presentation record: the view's, not the game state",
	"UndoBase":                     "undo bookkeeping: a copy of the round start and the Msgs since",
	"UndoLog":                      "undo bookkeeping: a copy of the round start and the Msgs since",
	"HasUndo":                      "undo bookkeeping: a copy of the round start and the Msgs since",
	"Menu":                         "meta (chaos runs): pause menu, settings, setup; not play",
	"Settings":                     "meta (chaos runs): pause menu, settings, setup; not play",
	"Seed":                         "meta (chaos runs): pause menu, settings, setup; not play",
	"Content":                      "meta (chaos runs): pause menu, settings, setup; not play",
}

// Score is how good m looks to the greedy bot: a won campaign beats
// everything and an expedition lost or abandoned loses to everything; else
// the more zones cleared, the further fight, then the HP race, then items
// and role levels.
func Score(m tea.Model) float64 {
	if m.Phase == model.PhaseCampaignWon {
		return 1e12
	}
	if m.Phase == model.PhaseExpeditionEnded && m.Expedition.Outcome != model.OutcomeCleared {
		return -1e12
	}
	s := 0.0
	for _, ok := range m.Campaign.Cleared {
		if ok {
			s += 1e7
		}
	}
	s += float64(m.FightNumber) * 1e6
	if m.Phase == model.PhaseCombat {
		s += 100 * float64(hpSum(m.Combat.PlayerUnits)-hpSum(m.Combat.EnemyUnits))
	} else {
		s += 100 * float64(hpSum(m.PlayerRoster)) // the last fight's enemies are gone
	}
	for _, slots := range m.Equipped {
		for _, id := range slots {
			if id != "" {
				s += 10
			}
		}
	}
	s += 5 * float64(len(m.Bag))
	for _, u := range m.PlayerRoster {
		s += 20 * float64(m.Content.Lines[u.TemplateID].Level)
	}
	return s
}

func hpSum(units []entity.Unit) int {
	n := 0
	for _, u := range units {
		if a, ok := u.Attributes["health"]; ok && a.Base > 0 {
			n += a.Base
		}
	}
	return n
}

type greedy struct {
	rate float64
}

// NewGreedy returns the default bot (J1.13e). It decides like a player, from
// the listed actions only: in the lock phase it keeps every unit whose dice
// show no blank, then rerolls the rest or locks them; in the command phase
// it takes the select-and-activate pair that scores best, then ends the
// turn; between fights it equips bag items into empty slots and picks the
// best-scoring choice. With probability randomRate it takes a random
// action, except in the hub, where it plays the fixed hub policy (spec N):
// equip, then pickZone. It never takes CampaignLeft (Quit to title would end
// the campaign); it closes a menu it opened and backs out of a confirm.
func NewGreedy(randomRate float64) Policy {
	return &greedy{rate: randomRate}
}

func (g *greedy) Choose(m tea.Model, acts []tea.Action, rng *rand.Rand) int {
	if m.Phase == model.PhaseHub {
		if i, ok := answerMenu(m, acts); ok {
			return i
		}
		return g.hub(m, acts, rng)
	}
	if rng.Float64() < g.rate {
		if i, ok := randomStaying(acts, rng); ok {
			return i
		}
	}
	if i, ok := g.decide(m, acts, rng); ok {
		return i
	}
	return best(m, acts, rng, func(tea.Action) bool { return true })
}

// randomStaying draws a random action that keeps the campaign: any but
// CampaignLeft. With only CampaignLeft listed, ok is false.
func randomStaying(acts []tea.Action, rng *rand.Rand) (int, bool) {
	stay := make([]int, 0, len(acts))
	for i, a := range acts {
		if a.Key().Type != "CampaignLeft" {
			stay = append(stay, i)
		}
	}
	if len(stay) == 0 {
		return 0, false
	}
	return stay[rng.Intn(len(stay))], true
}

// answerMenu backs out of the pause menu (P3b): ConfirmCanceled on a
// confirm, MenuClosed in the open menu. ok is false with neither up.
func answerMenu(m tea.Model, acts []tea.Action) (int, bool) {
	switch {
	case m.Menu.Confirm != model.ConfirmNone:
		return find(acts, "ConfirmCanceled")
	case m.Menu.Open:
		return find(acts, "MenuClosed")
	}
	return -1, false
}

func (g *greedy) decide(m tea.Model, acts []tea.Action, rng *rand.Rand) (int, bool) {
	if i, ok := answerMenu(m, acts); ok {
		return i, true
	}
	c := m.Combat
	switch {
	case m.Phase == model.PhaseCombat && c.DicePhase == model.DicePhasePlayerCommand:
		if c.EndTurnConfirmPending {
			// The prompt guards a misclick: cancel while a useful activation
			// remains (only a random end-turn gets here with one). The prompt
			// is modal, so judge the board a cancel would return to.
			if i, ok := find(acts, "EndTurnCanceled"); ok {
				back := acts[i].Next()
				bacts := tea.ActionsWhere(back, 0, func(k tea.ActionKey) bool {
					return k.Type == "DieSelected" || k.Type == "ManaDieUsed" || k.Type == "SpellSelected" || isActivation(k)
				})
				_, useful := bestSelection(back, bacts, rng)
				for _, typ := range []string{"ManaDieUsed", "SpellSelected"} {
					_, ok := find(bacts, typ)
					useful = useful || ok
				}
				if useful || best(back, bacts, rng, ofType("DiceActivated")) >= 0 {
					return i, true
				}
			}
			return find(acts, "EndTurnConfirmed")
		}
		if !tea.AllPlayerDiceLocked(c) {
			for i, a := range acts {
				if u := a.Key().Unit; a.Key().Type == "DieLockToggled" && keepable(c.RolledDice, u) {
					return i, true
				}
			}
			if i, ok := find(acts, "RerollClicked"); ok {
				return i, true
			}
			return find(acts, "AllDiceLocked")
		}
		if c.SelectedSpell != "" {
			if i := best(m, acts, rng, ofType("SpellCast")); i >= 0 {
				return i, true
			}
			return find(acts, "SpellDeselected")
		}
		if c.SelectedUnitID != "" {
			if i := best(m, acts, rng, ofType("DiceActivated")); i >= 0 {
				return i, true
			}
			return find(acts, "EndTurnRequested")
		}
		// Spec K: pool the mana first (free), then the dice, then Burst
		// while the pool pays for it.
		if i, ok := find(acts, "ManaDieUsed"); ok {
			return i, true
		}
		if i, ok := bestSelection(m, acts, rng); ok {
			return i, true
		}
		if i, ok := find(acts, "SpellSelected"); ok && len(tea.ActionsWhere(acts[i].Next(), 0, func(k tea.ActionKey) bool { return k.Type == "SpellCast" })) > 0 {
			return i, true
		}
		return find(acts, "EndTurnRequested")
	case m.Phase == model.PhaseInterCombat:
		if i, ok := equip(m, acts, rng); ok {
			return i, true
		}
		return bestOf(m, acts, rng, "ChoiceSelected")
	}
	return -1, false // one-step phases: the best-scoring action is the only play
}

// hub is the fixed hub policy (spec N): finish a drag, equip bag items into
// empty slots, then pickZone. It never leaves the campaign.
func (g *greedy) hub(m tea.Model, acts []tea.Action, rng *rand.Rand) int {
	if i, ok := equip(m, acts, rng); ok {
		return i
	}
	if i := pickZone(m, acts, rng); i >= 0 {
		return i
	}
	if i := best(m, acts, rng, func(a tea.Action) bool { return a.Key().Type != "CampaignLeft" }); i >= 0 {
		return i
	}
	return 0
}

// equip drops a dragged item where it scores best, else starts dragging a
// bag item when a slot is empty (best-scoring, ties at random).
func equip(m tea.Model, acts []tea.Action, rng *rand.Rand) (int, bool) {
	if m.ItemDrag.Active {
		return bestOf(m, acts, rng, "ItemDropped")
	}
	if len(m.Bag) > 0 && hasEmptySlot(m) {
		if i := best(m, acts, rng, func(a tea.Action) bool {
			k := a.Key()
			return k.Type == "ItemDragStarted" && k.Loc.Kind == model.ItemLocBag
		}); i >= 0 {
			return i, true
		}
	}
	return -1, false
}

// pickZone is the hub's zone choice (spec N): the last expedition's zone
// again if it is listed and not cleared (a defeat or abandon), else a
// listed uncleared zone of the lowest tier, ties at random; -1 if none.
func pickZone(m tea.Model, acts []tea.Action, rng *rand.Rand) int {
	var low []int
	lowTier := 0
	for i, a := range acts {
		k := a.Key()
		if k.Type != "ZoneSelected" || m.Campaign.Cleared[k.Zone] {
			continue
		}
		if k.Zone == m.Campaign.ZoneID {
			return i
		}
		switch t := m.Content.Route.Tier(k.Zone); {
		case len(low) == 0 || t < lowTier:
			low, lowTier = append(low[:0], i), t
		case t == lowTier:
			low = append(low, i)
		}
	}
	if len(low) == 0 {
		return -1
	}
	return low[rng.Intn(len(low))]
}

// keepable: the unit has a rolled die that is unlocked and not blank.
func keepable(rolled map[string]entity.RolledDie, id string) bool {
	rd, ok := rolled[id]
	return ok && !rd.Locked && rd.Type() != entity.DieBlank
}

func hasEmptySlot(m tea.Model) bool {
	for _, slots := range m.Equipped {
		for _, id := range slots {
			if id == "" {
				return true
			}
		}
	}
	return false
}

// bestSelection looks one step ahead: the DieSelected whose unit then has the
// best-scoring activation.
func bestSelection(m tea.Model, acts []tea.Action, rng *rand.Rand) (int, bool) {
	pick, top := -1, 0.0
	for i, a := range acts {
		if a.Key().Type != "DieSelected" {
			continue
		}
		next := a.Next()
		for _, b := range tea.ActionsWhere(next, 0, isActivation) {
			if s := after(next, b); pick < 0 || s > top || (s == top && rng.Intn(2) == 0) {
				pick, top = i, s
			}
		}
	}
	return pick, pick >= 0
}

// isActivation keeps the look-ahead's listing to the actions it scores:
// probing the rest cost 901MB of a 2.3GB run (J1.13g).
func isActivation(k tea.ActionKey) bool { return k.Type == "DiceActivated" }

func find(acts []tea.Action, typ string) (int, bool) {
	for i, a := range acts {
		if a.Key().Type == typ {
			return i, true
		}
	}
	return -1, false
}

func ofType(typ string) func(tea.Action) bool {
	return func(a tea.Action) bool { return a.Key().Type == typ }
}

func bestOf(m tea.Model, acts []tea.Action, rng *rand.Rand, typ string) (int, bool) {
	i := best(m, acts, rng, ofType(typ))
	return i, i >= 0
}

// best is the index of the best-scoring action keep allows, ties broken at
// random, or -1.
func best(m tea.Model, acts []tea.Action, rng *rand.Rand, keep func(tea.Action) bool) int {
	var top []int
	var score float64
	for i, a := range acts {
		if !keep(a) {
			continue
		}
		switch s := after(m, a); {
		case len(top) == 0 || s > score:
			top, score = append(top[:0], i), s
		case s == score:
			top = append(top, i)
		}
	}
	if len(top) == 0 {
		return -1
	}
	return top[rng.Intn(len(top))]
}

// after scores the Model once a and its Cmd chain have run.
func after(m tea.Model, a tea.Action) float64 {
	r := tea.NewRuntime(m)
	r.Do(a)
	return Score(r.Model())
}

type explorer struct {
	rate  float64
	inner Policy
	taken map[string]int        // by Msg type
	keys  map[tea.ActionKey]int // by exact action, to split ties within a type
}

// NewExplorer returns the chaos bot (J1.10). With probability rate it tours:
// it takes an action of the type it has taken least so far, and of that
// type the exact action it has taken least (ties at random),
// so rare inputs are covered by construction rather than by luck, and
// coverage does not shift when the inner bot changes. It never tours into
// CampaignLeft, which would end the campaign; it may abandon an expedition.
// Otherwise inner chooses. Use one explorer per run.
func NewExplorer(rate float64, inner Policy) Policy {
	return &explorer{rate: rate, inner: inner, taken: map[string]int{}, keys: map[tea.ActionKey]int{}}
}

func (e *explorer) Choose(m tea.Model, acts []tea.Action, rng *rand.Rand) int {
	i := -1
	if rng.Float64() < e.rate {
		var least []int
		lowType, lowKey := 0, 0
		for j, a := range acts {
			k := a.Key()
			if k.Type == "CampaignLeft" {
				continue
			}
			nt, nk := e.taken[k.Type], e.keys[k]
			switch {
			case len(least) == 0 || nt < lowType || (nt == lowType && nk < lowKey):
				least, lowType, lowKey = append(least[:0], j), nt, nk
			case nt == lowType && nk == lowKey:
				least = append(least, j)
			}
		}
		if len(least) > 0 {
			i = least[rng.Intn(len(least))]
		}
	}
	if i < 0 {
		i = e.inner.Choose(m, acts, rng)
	}
	e.taken[acts[i].Key().Type]++
	e.keys[acts[i].Key()]++
	return i
}
