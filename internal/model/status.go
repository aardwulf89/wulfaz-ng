package model

import (
	"maps"
	"slices"
	"strconv"

	"wulfaz/internal/entity"
)

// StatusKind is one kind of per-unit status (spec Q, phase Q4; Ref §8.2).
type StatusKind int

// The status kinds. The values are saved: append, never renumber.
const (
	StatusInvalid StatusKind = iota
	StatusPoison
	StatusRegen
	StatusWeaken
	StatusBoost
	StatusSmith
	StatusVulnerable
	StatusPermaBoost
	StatusPetrify
	StatusExert
	StatusDuplicate
	StatusInflictPain
	StatusInflictExert
	StatusInflictSingleUse
	StatusInflictDeath
)

var statusWords = map[StatusKind]string{
	StatusPoison:           "poison",
	StatusRegen:            "regen",
	StatusWeaken:           "weaken",
	StatusBoost:            "boost",
	StatusSmith:            "smith",
	StatusVulnerable:       "vulnerable",
	StatusPermaBoost:       "perma boost",
	StatusPetrify:          "petrify",
	StatusExert:            "exert",
	StatusDuplicate:        "duplicate",
	StatusInflictPain:      "inflict pain",
	StatusInflictExert:     "inflict exert",
	StatusInflictSingleUse: "inflict single use",
	StatusInflictDeath:     "inflict death",
}

// String returns the status's display word ("poison", "inflict pain"), or
// "invalid" for StatusInvalid and unknown kinds.
func (k StatusKind) String() string {
	if w, ok := statusWords[k]; ok {
		return w
	}
	return "invalid"
}

// HasValue reports whether a status of kind k carries an amount: exert,
// duplicate and the inflicts don't.
func (k StatusKind) HasValue() bool {
	switch k {
	case StatusExert, StatusDuplicate, StatusInflictPain, StatusInflictExert, StatusInflictSingleUse,
		StatusInflictDeath, StatusInvalid:
		return false
	case StatusPoison, StatusRegen, StatusWeaken, StatusBoost, StatusSmith, StatusVulnerable, StatusPermaBoost,
		StatusPetrify:
		return true
	}
	return false
}

// IsDebuff reports whether a status of kind k hurts its holder.
func (k StatusKind) IsDebuff() bool {
	switch k {
	case StatusPoison, StatusWeaken, StatusVulnerable, StatusPetrify, StatusExert, StatusInflictPain,
		StatusInflictExert, StatusInflictSingleUse, StatusInflictDeath:
		return true
	case StatusInvalid, StatusRegen, StatusBoost, StatusSmith, StatusPermaBoost, StatusDuplicate:
		return false
	}
	return false
}

// Label is a status's display text: its word, with value when it has one
// ("poison 2", "exert").
func (k StatusKind) Label(value int) string {
	if !k.HasValue() {
		return k.String()
	}
	return k.String() + " " + strconv.Itoa(value)
}

// PetrifyOrder is the face order petrify fills: the 1st, 3rd, 5th, 4th, 6th
// and 2nd sides (Ref §8.2).
var PetrifyOrder = [6]int{0, 2, 4, 3, 5, 1}

// UnitStatus is one unit's statuses in a fight.
type UnitStatus struct {
	Poison     int // permanent; netted against Regen at upkeep
	Regen      int // permanent
	PermaBoost int // pips on every non-blank side, for the fight
	// Petrified is the faces turned to stone, in petrify order; -1 is a
	// surplus entry past the sixth, which cleanse removes first.
	Petrified []int
	// Timed is the statuses that end at an upkeep tick, oldest first.
	Timed []TimedStatus
	// Cleanse is what is left of this turn's cleanse; it blocks new
	// debuffs until the upkeep tick clears it.
	Cleanse CleanseBudget
}

// TimedStatus is one status that ends at an upkeep tick.
type TimedStatus struct {
	Kind     StatusKind
	Value    int  // weaken, boost, smith, vulnerable
	SkipTick bool // the next upkeep tick passes it by
	// Copy is StatusDuplicate's side.
	Copy entity.DieFace
}

// CleanseBudget is the cleanse a unit has left this turn, per status type.
type CleanseBudget struct{ Poison, Weaken, Petrify, Inflict int }

// Total is the summed Value of s's timed statuses of kind k.
func (s UnitStatus) Total(k StatusKind) int {
	n := 0
	for _, t := range s.Timed {
		if t.Kind == k {
			n += t.Value
		}
	}
	return n
}

// StatusEntry is one status a unit shows: its kind, its amount (the stone
// count for petrify; 0 for a kind without a value) and whether the next
// upkeep tick passes it by.
type StatusEntry struct {
	Kind     StatusKind
	Value    int
	SkipTick bool
}

// Entries lists s's statuses in display order: poison, regen, the timed
// statuses with a value, perma boost, petrify (its stones), then the timed
// statuses without one. Timed statuses keep their order; zero amounts are
// left out. The hover line and the board's status marker both read it.
func (s UnitStatus) Entries() []StatusEntry {
	var out []StatusEntry
	add := func(k StatusKind, v int) {
		if v > 0 {
			out = append(out, StatusEntry{Kind: k, Value: v})
		}
	}
	timed := func(valued bool) {
		for _, t := range s.Timed {
			if t.Kind.HasValue() == valued {
				out = append(out, StatusEntry{Kind: t.Kind, Value: t.Value, SkipTick: t.SkipTick})
			}
		}
	}
	add(StatusPoison, s.Poison)
	add(StatusRegen, s.Regen)
	timed(true)
	add(StatusPermaBoost, s.PermaBoost)
	stones := 0
	for _, f := range s.Petrified {
		if f >= 0 {
			stones++
		}
	}
	add(StatusPetrify, stones)
	timed(false)
	return out
}

// Has reports whether s has a timed status of kind k.
func (s UnitStatus) Has(k StatusKind) bool {
	return slices.ContainsFunc(s.Timed, func(t TimedStatus) bool { return t.Kind == k })
}

// IsZero reports whether s holds no status at all.
func (s UnitStatus) IsZero() bool {
	return s.Poison == 0 && s.Regen == 0 && s.PermaBoost == 0 && len(s.Petrified) == 0 && len(s.Timed) == 0 &&
		s.Cleanse == CleanseBudget{}
}

// Clone returns a copy of s that shares no backing array with it.
func (s UnitStatus) Clone() UnitStatus {
	s.Petrified = slices.Clone(s.Petrified)
	s.Timed = slices.Clone(s.Timed)
	for i := range s.Timed {
		s.Timed[i].Copy.Keywords = slices.Clone(s.Timed[i].Copy.Keywords)
	}
	return s
}

// CopyStatuses deep-copies m. It returns a non-nil map.
func CopyStatuses(m map[string]UnitStatus) map[string]UnitStatus {
	out := make(map[string]UnitStatus, len(m)+1)
	for id, s := range maps.All(m) {
		out[id] = s.Clone()
	}
	return out
}
