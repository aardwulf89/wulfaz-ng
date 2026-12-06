package app

import "wulfaz/internal/model"

// impactTracker counts scheduled actions whose impact time has newly passed.
type impactTracker struct {
	fight   int
	lastSeq int
}

// Due returns how many entries have Seq > lastSeq and Impact() <= now, then
// advances lastSeq. It resets when the fight changes.
func (t *impactTracker) Due(fight int, schedule []model.ScheduledAction, now int64) int {
	if fight != t.fight {
		t.fight = fight
		t.lastSeq = 0
	}
	n := 0
	maxSeq := t.lastSeq
	for _, e := range schedule {
		if e.Seq > t.lastSeq && e.Impact() <= now {
			n++
			if e.Seq > maxSeq {
				maxSeq = e.Seq
			}
		}
	}
	t.lastSeq = maxSeq
	return n
}
