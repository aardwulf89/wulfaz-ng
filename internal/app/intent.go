package app

import (
	"image"

	"wulfaz/internal/model"
	"wulfaz/ui/renderer"
)

// intentFadeNanos is how long an enemy's arrow takes to fade from 1 to 0 after
// its round lands (4/3 s).
const intentFadeNanos = int64(4e9) / 3

// intentState is the view's per-unit arrow strength (spec M R2/G3). It is
// app-layer state: the Model never sees it.
type intentState struct {
	full    map[string]bool  // units held at strength 1
	landed  map[string]int64 // unit -> when its fade began
	fight   int
	round   int
	seen    bool // a (fight, round) has been observed
	holding bool // the hold was on last frame
}

func newIntentState() *intentState {
	return &intentState{full: map[string]bool{}, landed: map[string]int64{}}
}

// observe starts the landing fade for every living enemy with dice the first
// time it sees a (fight, round) in the preview phase.
func (s *intentState) observe(fight int, combat model.CombatModel, now int64) {
	if combat.DicePhase != model.DicePhasePreview {
		return
	}
	if s.seen && s.fight == fight && s.round == combat.Round {
		return
	}
	s.seen, s.fight, s.round = true, fight, combat.Round
	for _, e := range combat.EnemyUnits {
		_, rolled := combat.RolledDice[e.ID]
		if e.IsAlive() && (e.HasDie() || rolled) {
			delete(s.full, e.ID)
			s.landed[e.ID] = now
		}
	}
}

// holdActive reports whether every player arrow is held on: the target button
// in any dice phase, or Tab while the player commands (confirm included);
// never under the menu (P3b).
func holdActive(combat model.CombatModel, menuUp, tabHeld, buttonHeld bool) bool {
	if combat.Phase != model.CombatActive || menuUp {
		return false
	}
	if buttonHeld && combat.DicePhase != model.DicePhaseNone {
		return true
	}
	return tabHeld && combat.DicePhase == model.DicePhasePlayerCommand
}

// setHold runs every frame. While active it keeps every living player unit
// full, whatever panel closed since; on the falling edge it clears every
// player unit, whatever turned it on.
func (s *intentState) setHold(active bool, combat model.CombatModel) {
	falling := s.holding && !active
	s.holding = active
	for _, u := range combat.PlayerUnits {
		switch {
		case active && u.IsAlive():
			s.on(u.ID)
		case falling:
			s.off(u.ID)
		}
	}
}

// on pins id at strength 1 with no fade.
func (s *intentState) on(id string) {
	s.full[id] = true
	delete(s.landed, id)
}

// off sets id to 0.
func (s *intentState) off(id string) {
	delete(s.full, id)
	delete(s.landed, id)
}

// allOff zeroes every unit, fades included, and releases the hold so a button
// held across fights triggers it again.
func (s *intentState) allOff() {
	s.holding = false
	clear(s.full)
	clear(s.landed)
}

// leaveCombat zeroes every unit outside combat and forgets the (fight, round)
// seen: a new run restarts at fight 1, round 1, whose landing must fade again.
// allOff keeps it, since a panel close mid-round must not restart the fade.
func (s *intentState) leaveCombat() {
	s.allOff()
	s.seen = false
}

// strengths maps each unit with a nonzero arrow to its strength at now.
func (s *intentState) strengths(now int64) map[string]float32 {
	out := make(map[string]float32, len(s.full)+len(s.landed))
	for id, at := range s.landed {
		v := 1 - float32(now-at)/float32(intentFadeNanos)
		if v > 0 {
			out[id] = min(v, 1)
		}
	}
	for id := range s.full {
		out[id] = 1
	}
	return out
}

// targetRegionAt reports whether the target button is the first region
// under pt: a light panel drawn over it takes the click instead.
func targetRegionAt(regions []renderer.HitRegion, pt image.Point) bool {
	r, ok := regionAt(regions, pt)
	return ok && r.Type == "target"
}
