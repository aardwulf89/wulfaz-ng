package sim

import (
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
			if !ok || e.Cheated {
				continue
			}
			row := &rows[i]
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
