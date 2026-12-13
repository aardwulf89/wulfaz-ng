package sim

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"strings"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

const (
	defaultStepCap   = 20000
	defaultCheckEach = 3
)

// Config is one simulated run.
type Config struct {
	Seed       int64
	RandomRate float64 // the bot's random-action rate; CLI default 0.1
	Chaos      bool    // also take meta actions (pause, abandon, settings)
	StepCap    int     // 0 = 20000
	Until      int     // stop after this step (replay); 0 = run to the end
	JumpTo     int     // J1.11; 0 = off
	CheckEach  int     // determinism and mutation checks per (Msg type, phase) per run; 0 = 3
	Cheats     []model.Msg
}

// Step is one action the driver took.
type Step struct {
	N     int
	Label string
	Type  string
	Meta  bool
	Now   int64
}

// FightRecord is one fight the run entered.
type FightRecord struct {
	Fight     int
	Encounter string
	Won       bool
	Items     []string // item IDs held (bag and slots) when the fight started
	Roster    []string // roster template IDs when the fight started
	Cheated   bool     // won by the FightWon cheat (-fight); left out of win rates
}

// RewardRecord is one reward screen and the pick.
type RewardRecord struct {
	Fight   int
	Kind    string
	Options []string
	Picked  int
}

// RunLog is everything one run did.
type RunLog struct {
	Seed       int64
	Steps      []Step
	Fights     []FightRecord
	Rewards    []RewardRecord
	MsgCounts  map[string]int
	Violations []Violation
	Changed    map[string]bool // Model leaf paths any step changed
	Abandoned  bool            // the run ended by ExpeditionAbandoned, back in the menu
	Checked    map[string]int  // "Type@phase.dice" → determinism and mutation checks run
	Final      tea.Model
}

// Run plays one seeded run headless to its end (spec J): the runtime on a
// fake clock, the policy choosing among the listed actions.
func Run(c template.Content, cfg Config, p Policy) RunLog {
	stepCap := cfg.StepCap
	if stepCap <= 0 {
		stepCap = defaultStepCap
	}
	log := RunLog{Seed: cfg.Seed, MsgCounts: map[string]int{}, Changed: map[string]bool{}, Checked: map[string]int{}}
	checkEach := cfg.CheckEach
	if checkEach <= 0 {
		checkEach = defaultCheckEach
	}
	rng := rand.New(rand.NewSource(cfg.Seed ^ 0x5eed))
	fresh := tea.Model{Version: 1, Phase: model.PhaseMenu}
	r := tea.NewRuntime(fresh)
	step, action := 0, ""
	r.SetObserver(func(msg model.Msg) {
		name := reflect.TypeOf(msg).Name()
		log.MsgCounts[name]++
		// Code properties hold per Msg type and phase, not per step: check the
		// first checkEach of each (J1.13f; user ruling over spec J's every step).
		pre := r.Model()
		if key := fmt.Sprintf("%s@%d.%d", name, pre.Phase, pre.Combat.DicePhase); log.Checked[key] < checkEach {
			log.Checked[key]++
			log.add(step, action, checkMsg(pre, msg))
		}
	})
	roster, err := tea.StartingRoster(c)
	if err != nil {
		log.violate(0, "", "setup", err.Error())
		log.Final = r.Model()
		return log
	}
	if err = r.Send(model.CampaignStarted{Seed: cfg.Seed, Content: c, Roster: roster}); err != nil {
		log.violate(0, "", "setup", err.Error())
	}
	log.add(0, "CampaignStarted", checkModel(r.Model()))
	log.add(0, "CampaignStarted", checkSerialize(r.Model()))
	contentBytes, err := json.Marshal(r.Model().Content)
	if err != nil {
		log.violate(0, "CampaignStarted", "serialize", "content: "+err.Error())
	}
	// Cheats apply in order, each at the first state that accepts it, from
	// the first fight card on, skipping fights -fight wins by cheat: items
	// land before fight 1, HP once a played fight is live. One never
	// accepted is a violation (J1.11, J1 final review).
	pending := cfg.Cheats
	var now int64
	for step = 1; !over(r.Model().Phase) && (cfg.Until == 0 || step <= cfg.Until); step++ {
		if step > stepCap {
			log.violate(step, "", "step-cap", fmt.Sprintf("run not over after %d steps", stepCap))
			break
		}
		m := r.Model()
		if len(pending) > 0 && (m.Phase != model.PhaseCombat || m.FightNumber >= cfg.JumpTo) && r.Cheat(pending[0]) == nil {
			typ := strings.TrimPrefix(fmt.Sprintf("%T", pending[0]), "model.")
			action = "cheat " + typ
			pending = pending[1:]
			log.Steps = append(log.Steps, Step{N: step, Label: action, Type: typ, Now: now})
			post := r.Model()
			for _, f := range ChangedFields(m, post) {
				log.Changed[f] = true
			}
			log.add(step, action, checkModel(post))
			log.recordFight(m, post)
			continue
		}
		if cfg.JumpTo > 0 && m.Phase == model.PhaseCombat && m.Combat.Phase == model.CombatActive && m.FightNumber < cfg.JumpTo {
			// -fight N: win the way there; the bot still picks the rewards.
			action = "cheat FightWon"
			if err := r.Cheat(model.FightWon{}); err != nil {
				log.violate(step, action, "cheat", err.Error())
				break
			}
			log.Fights[len(log.Fights)-1].Cheated = true
			log.Steps = append(log.Steps, Step{N: step, Label: action, Type: "FightWon", Now: now})
			post := r.Model()
			for _, f := range ChangedFields(m, post) {
				log.Changed[f] = true
			}
			log.add(step, action, checkModel(post))
			log.recordFight(m, post)
			continue
		}
		acts := playable(tea.Actions(m, now), cfg.Chaos)
		if len(acts) == 0 {
			log.violate(step, "", "stuck", fmt.Sprintf("no actions in phase %d", m.Phase))
			break
		}
		a := acts[p.Choose(m, acts, rng)]
		action = a.Label()
		log.recordReward(m, a)
		r.Do(a)
		log.Steps = append(log.Steps, Step{N: step, Label: action, Type: a.Key().Type, Meta: a.Category() == tea.CategoryMeta, Now: now})
		now += 1_000_000 // 1 ms: timestamps only stamp the presentation record
		post := r.Model()
		changed := ChangedFields(m, post)
		for _, f := range changed {
			log.Changed[f] = true
		}
		if len(changed) == 0 {
			log.violate(step, action, "dead-action", "the action left the model unchanged")
		}
		log.add(step, action, checkModel(post))
		log.recordFight(m, post)
	}
	log.Final = r.Model()
	if len(pending) > 0 && cfg.Until == 0 {
		log.violate(step, "cheat", "cheat", fmt.Sprintf("rejected in every state of the run: %T%+v", pending[0], pending[0]))
	}
	log.add(step, "", checkSerialize(log.Final))
	if log.Final.Phase == model.PhaseMenu {
		// Abandoned: the menu drops the run's content by design, so the
		// content check has nothing to read; the menu must be a fresh one.
		log.Abandoned = true
		if diff := leaked(log.Final, fresh); len(diff) > 0 {
			log.violate(step, action, "leak", fmt.Sprintf("the menu after abandoning differs from a fresh one in %v", diff))
		}
		return log
	}
	log.add(step, "", checkContent(contentBytes, log.Final.Content))
	if log.Final.Phase == model.PhaseCampaignWon {
		action = "TitleReturned"
		if r.DoKey(tea.KeyFor[model.TitleReturned](tea.ActionKey{}), now) {
			if diff := leaked(r.Model(), fresh); len(diff) > 0 {
				log.violate(step, action, "leak", fmt.Sprintf("the title after the run differs from a fresh one in %v", diff))
			}
		} else {
			log.violate(step, action, "leak", "TitleReturned not listed after the run ended")
		}
	}
	return log
}

// over: the run has ended (won or lost) or was abandoned to the menu. The
// loop starts after CampaignStarted, so the menu only comes back by abandoning.
func over(p model.GamePhase) bool {
	return p == model.PhaseCampaignWon || p == model.PhaseMenu
}

// playable drops meta actions unless chaos is on.
func playable(acts []tea.Action, chaos bool) []tea.Action {
	if chaos {
		return acts
	}
	out := acts[:0:0]
	for _, a := range acts {
		if a.Category() == tea.CategoryPlay {
			out = append(out, a)
		}
	}
	return out
}

// add records vs at step and action.
func (l *RunLog) add(step int, action string, vs []Violation) {
	for _, v := range vs {
		l.violate(step, action, v.Rule, v.Detail)
	}
}

func (l *RunLog) violate(step int, action, rule, detail string) {
	l.Violations = append(l.Violations, Violation{Seed: l.Seed, Step: step, Action: action, Rule: rule, Detail: detail})
}

// recordFight notes a fight starting (entering combat) and how it ended
// (leaving combat: a won fight leaves for the next choice or a won run).
func (l *RunLog) recordFight(before, after tea.Model) {
	in, was := after.Phase == model.PhaseCombat, before.Phase == model.PhaseCombat
	switch {
	case in && (!was || after.FightNumber != before.FightNumber):
		l.Fights = append(l.Fights, FightRecord{
			Fight:     after.FightNumber,
			Encounter: after.CurrentEncounterID,
			Items:     heldItems(after),
			Roster:    rosterIDs(after),
		})
	case was && !in && len(l.Fights) > 0:
		l.Fights[len(l.Fights)-1].Won = after.Phase == model.PhaseInterCombat ||
			(after.Phase == model.PhaseCampaignWon && after.Result.Victory)
	}
}

// recordReward notes a pick on a reward screen.
func (l *RunLog) recordReward(m tea.Model, a tea.Action) {
	if m.Phase != model.PhaseInterCombat || m.ChoiceType != model.ChoiceReward || a.Key().Type != "ChoiceSelected" || len(m.RewardOptions) == 0 {
		return
	}
	rec := RewardRecord{Fight: m.FightNumber, Kind: m.RewardOptions[0].Kind, Picked: a.Key().Index}
	for _, o := range m.RewardOptions {
		id := o.ItemID
		if o.Kind != model.KindItem {
			id = o.LevelUpTemplate.TemplateID
		}
		rec.Options = append(rec.Options, id)
	}
	l.Rewards = append(l.Rewards, rec)
}

func heldItems(m tea.Model) []string {
	items := append([]string(nil), m.Bag...)
	for _, u := range m.PlayerRoster {
		for _, id := range m.Equipped[u.ID] {
			if id != "" {
				items = append(items, id)
			}
		}
	}
	return items
}

func rosterIDs(m tea.Model) []string {
	out := make([]string, 0, len(m.PlayerRoster))
	for _, u := range m.PlayerRoster {
		out = append(out, u.TemplateID)
	}
	return out
}
