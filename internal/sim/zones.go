package sim

import (
	"fmt"
	"slices"
	"strings"

	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// ZoneRow is one zone's expeditions over many campaigns (spec N, N3).
// Attempts and Clears are indexed by attempt number: 1st, 2nd, 3rd or later.
// Replays and expeditions won by -fight are not attempts.
type ZoneRow struct {
	Zone            string `json:"zone"`
	Tier            int    `json:"tier"`
	Attempts        [3]int `json:"attempts"`
	Clears          [3]int `json:"clears"`
	FirstPick       int    `json:"first_pick"`        // runs where it was its tier's first played zone
	FirstPickClears int    `json:"first_pick_clears"` // of those, cleared on that expedition
	Replays         int    `json:"replays"`
}

// zoneRows counts each route zone's attempts, clears, first picks and
// replays over logs, in route order. A played expedition is one that is
// neither a replay nor cheated; attempt n of a zone in a run is its nth
// played expedition there.
func zoneRows(logs []RunLog, route template.Route) []ZoneRow {
	rows := make([]ZoneRow, len(route.Zones))
	index := make(map[string]int, len(route.Zones))
	for i, z := range route.Zones {
		rows[i] = ZoneRow{Zone: z.ID, Tier: route.Tier(z.ID)}
		index[z.ID] = i
	}
	for _, l := range logs {
		attempts := map[string]int{}
		picked := map[int]bool{} // tiers whose first played zone is counted
		for _, e := range l.Expeditions {
			i, ok := index[e.Zone]
			if !ok {
				continue
			}
			row := &rows[i]
			if e.Cheated {
				// Not counted, but it took its tier's first pick: a later
				// zone of the tier starts with the cheated zone's gains.
				picked[row.Tier] = true
				continue
			}
			if e.Replay {
				row.Replays++
				continue
			}
			cleared := e.Outcome == model.OutcomeCleared
			bucket := min(attempts[e.Zone], len(row.Attempts)-1)
			attempts[e.Zone]++
			row.Attempts[bucket]++
			if cleared {
				row.Clears[bucket]++
			}
			if !picked[row.Tier] {
				picked[row.Tier] = true
				row.FirstPick++
				if cleared {
					row.FirstPickClears++
				}
			}
		}
	}
	return rows
}

// writeZones writes the zone table and one spread line per tier with at
// least 2 first-picked zones. A rate whose count is 0 prints "-"; a delta
// needs the baseline's row for the zone with a nonzero count behind it.
func writeZones(b *strings.Builder, r, base Report, hasBase bool, threshold float64) {
	p := func(format string, args ...any) { fmt.Fprintf(b, format, args...) }
	baseRows := make(map[string]ZoneRow, len(base.Zones))
	for _, z := range base.Zones {
		baseRows[z.Zone] = z
	}
	cell := func(n, of, baseN, baseOf int, inBase bool) string {
		if of == 0 {
			return "-"
		}
		rate := pct(n, of)
		return fmt.Sprintf("%.1f%s", rate, delta(rate, pct(baseN, baseOf), hasBase && inBase && baseOf > 0, threshold))
	}
	// Columns are right-aligned to their header labels; a delta widens its
	// cell, so rows with deltas drift right.
	p("\n%s\n", zoneHeader)
	tiers := map[int][]ZoneRow{}
	var order []int
	for _, z := range r.Zones {
		o, ok := baseRows[z.Zone]
		attempts, clears := sum(z.Attempts), sum(z.Clears)
		p("%-10s%6d%10d%8s%6s%6s%7s%12d%11s%9d\n", z.Zone, z.Tier, attempts,
			cell(clears, attempts, sum(o.Clears), sum(o.Attempts), ok),
			cell(z.Clears[0], z.Attempts[0], o.Clears[0], o.Attempts[0], ok),
			cell(z.Clears[1], z.Attempts[1], o.Clears[1], o.Attempts[1], ok),
			cell(z.Clears[2], z.Attempts[2], o.Clears[2], o.Attempts[2], ok),
			z.FirstPick,
			cell(z.FirstPickClears, z.FirstPick, o.FirstPickClears, o.FirstPick, ok),
			z.Replays)
		if z.FirstPick > 0 {
			if _, seen := tiers[z.Tier]; !seen {
				order = append(order, z.Tier)
			}
			tiers[z.Tier] = append(tiers[z.Tier], z)
		}
	}
	slices.Sort(order)
	for _, t := range order {
		zs := tiers[t]
		if len(zs) < 2 {
			continue
		}
		p("tier %d first-pick clear:", t)
		lo, hi := 100.0, 0.0
		for _, z := range zs {
			rate := pct(z.FirstPickClears, z.FirstPick)
			lo, hi = min(lo, rate), max(hi, rate)
			p(" %s %.1f%% (%d)", z.Zone, rate, z.FirstPick)
		}
		p("  spread %.1f\n", hi-lo)
	}
}

// zoneHeader labels the zone table; each label ends where its column's
// values end.
const zoneHeader = "zone        tier  attempts  clear%  1st%  2nd%  3rd+%  first-pick  fp-clear%  replays"

func sum(xs [3]int) int { return xs[0] + xs[1] + xs[2] }
