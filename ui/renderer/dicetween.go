package renderer

import (
	"time"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

// Dice lock tween durations (spec B, Q8). Tune by playing.
const (
	DieRollOutDuration = 150 * time.Millisecond // fresh roll: inside -> out
	DieLockDuration    = 80 * time.Millisecond  // lock/unlock toggle
)

// dieTween is one unit's tween of out-ness from `from` to `to`.
type dieTween struct {
	from, to float32
	start    int64 // Unix nanoseconds
	dur      int64 // nanoseconds
}

func (d dieTween) value(now int64) float32 {
	p := float32(1)
	if d.dur > 0 {
		p = float32(now-d.start) / float32(d.dur)
	}
	p = min(max(p, 0), 1)
	q := 1 - p
	eased := 1 - q*q*q // ease-out cubic
	return d.from + (d.to-d.from)*eased
}

// dieRestY returns a die's top Y for a card at cardY with height cardH:
// out=0 centers it in the card, out=1 centers it on the card's top edge.
func dieRestY(cardY, cardH, out float32) float32 {
	inY := cardY + (cardH-DieBoxSize)/2
	outY := cardY - DieBoxSize/2
	return inY + (outY-inY)*out
}

// DiceTweener is view-only state: it diffs player dice lock state frame to
// frame and tweens each unit's dice between inside the card (0, locked) and
// straddling the card's top edge (1, unlocked). It never touches the Model.
type DiceTweener struct {
	fight, round int
	units        map[string]dieTween
}

func NewDiceTweener() *DiceTweener {
	return &DiceTweener{units: make(map[string]dieTween)}
}

// Frame diffs player lock state against the previous call and returns
// out-ness per player unit with dice: 0 = inside card (locked), 1 = straddling top edge.
func (t *DiceTweener) Frame(fightNumber int, combat model.CombatModel, now int64) map[string]float32 {
	// On a new round, a fresh roll starts from wherever the die was (normally
	// inside, since rounds end locked; all-blank rounds can end with dice out).
	// On a new fight, everything starts inside.
	prev := map[string]dieTween{}
	if fightNumber != t.fight || combat.Round != t.round {
		if fightNumber == t.fight {
			prev = t.units
		}
		t.fight, t.round = fightNumber, combat.Round
		t.units = make(map[string]dieTween)
	}

	out := make(map[string]float32)
	for _, u := range combat.PlayerUnits {
		dice := combat.RolledDice[u.ID]
		if len(dice) == 0 {
			continue
		}
		var target float32 = 1
		if entity.IsUnitLocked(dice) {
			target = 0
		}
		tw, seen := t.units[u.ID]
		switch {
		case !seen:
			var from float32
			if p, ok := prev[u.ID]; ok {
				from = p.value(now)
			}
			tw = dieTween{from: from, to: target, start: now, dur: int64(DieRollOutDuration)}
		case tw.to != target:
			tw = dieTween{from: tw.value(now), to: target, start: now, dur: int64(DieLockDuration)}
		}
		v := tw.value(now)
		if v == tw.to {
			// Finished: collapse so a backward wall-clock step can't rewind it.
			tw.from = tw.to
		}
		t.units[u.ID] = tw
		out[u.ID] = v
	}

	for id := range t.units {
		if _, ok := out[id]; !ok {
			delete(t.units, id)
		}
	}
	return out
}
