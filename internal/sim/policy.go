package sim

import (
	"math/rand"
	"reflect"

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
var ScoreReads = []string{"Phase", "FightNumber", "Result", "Bag", "Equipped", "PlayerRoster", "Combat.PlayerUnits", "Combat.EnemyUnits"}

// Score is how good m looks to the greedy bot: a won run beats everything
// and a lost one loses to everything; else the further fight, then the HP
// race, then items and role levels.
func Score(m tea.Model) float64 {
	if m.Phase == model.PhaseRunEnded {
		if m.Result.Victory {
			return 1e12
		}
		return -1e12
	}
	s := float64(m.FightNumber) * 1e6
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
		if u.IsCommand() {
			continue
		}
		if a, ok := u.Attributes["health"]; ok && a.Base > 0 {
			n += a.Base
		}
	}
	return n
}

type greedy struct {
	rate    float64
	fight   int
	visited map[bucket][]tea.Model
}

// NewGreedy returns the default bot: best-scoring action, a random one with
// probability randomRate, never back into a state seen this fight.
func NewGreedy(randomRate float64) Policy {
	return &greedy{rate: randomRate, fight: -1}
}

func (g *greedy) Choose(m tea.Model, acts []tea.Action, rng *rand.Rand) int {
	if m.FightNumber != g.fight || g.visited == nil {
		g.fight, g.visited = m.FightNumber, map[bucket][]tea.Model{}
	}
	if !g.seen(m) {
		b := bucketOf(m)
		g.visited[b] = append(g.visited[b], m)
	}
	if rng.Float64() < g.rate {
		return rng.Intn(len(acts))
	}
	type cand struct {
		i     int
		score float64
	}
	var fresh, all []cand
	for i, a := range acts {
		r := tea.NewRuntime(m)
		r.Do(a)
		next := r.Model()
		c := cand{i, Score(next)}
		all = append(all, c)
		if !g.seen(next) {
			fresh = append(fresh, c)
		}
	}
	if len(fresh) == 0 {
		fresh = all
	}
	var best []cand
	for _, c := range fresh {
		switch {
		case len(best) == 0 || c.score > best[0].score:
			best = append(best[:0], c)
		case c.score == best[0].score:
			best = append(best, c)
		}
	}
	return best[rng.Intn(len(best))].i
}

// seen reports whether a model deep-equal to m was visited this fight.
func (g *greedy) seen(m tea.Model) bool {
	for _, v := range g.visited[bucketOf(m)] {
		if reflect.DeepEqual(v, m) {
			return true
		}
	}
	return false
}

// bucket is a cheap coarse view of a model: deep-equal models share one, so
// seen only deep-compares within a bucket.
type bucket struct {
	phase                       model.GamePhase
	combat                      model.CombatPhase
	dice                        model.DicePhase
	round                       int
	selected                    string
	drag                        model.ItemDragState
	bag, sched                  int
	cursor                      int
	choice                      model.ChoiceType
	rerolls, activated, targets int
	undo, log, seq              int
	hp, foeHP                   int
}

func bucketOf(m tea.Model) bucket {
	return bucket{
		phase: m.Phase, combat: m.Combat.Phase, dice: m.Combat.DicePhase, round: m.Combat.Round,
		selected: m.Combat.SelectedUnitID, drag: m.ItemDrag, bag: len(m.Bag), sched: len(m.Combat.Schedule),
		cursor: m.Combat.PauseMenuCursor, choice: m.ChoiceType,
		rerolls: m.Combat.RerollsRemaining, activated: len(m.Combat.ActivatedDice), targets: len(m.Combat.PlayerTargets),
		undo: len(m.Combat.UndoStack), log: len(m.Combat.Log), seq: m.Combat.NextActionSeq,
		hp: hpSum(m.Combat.PlayerUnits), foeHP: hpSum(m.Combat.EnemyUnits),
	}
}
