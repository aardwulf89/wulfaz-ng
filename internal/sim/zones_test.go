package sim

import (
	"encoding/json"
	"strings"
	"testing"

	"wulfaz/internal/model"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

// tierContent is a 3-zone route: a (tier 0), then b and c (tier 1), each
// opened by clearing a.
func tierContent() template.Content {
	c := smallContent()
	c.Route = template.Route{ID: "r", Zones: []template.Zone{
		{ID: "a", Fights: 4},
		{ID: "b", Fights: 4, Requires: []string{"a"}},
		{ID: "c", Fights: 4, Requires: []string{"a"}},
	}}
	return c
}

func exp(n int, zone string, o model.ExpeditionOutcome) ExpeditionRecord {
	return ExpeditionRecord{Expedition: n, Zone: zone, Outcome: o}
}

const (
	won  = model.OutcomeCleared
	lost = model.OutcomeDefeated
	quit = model.OutcomeAbandoned
)

// zoneRow returns the row for zone, failing the test if it is missing.
func zoneRow(t *testing.T, r Report, zone string) ZoneRow {
	t.Helper()
	for _, z := range r.Zones {
		if z.Zone == zone {
			return z
		}
	}
	t.Fatalf("no zone row %q in %+v", zone, r.Zones)
	return ZoneRow{}
}

func wantRow(t *testing.T, r Report, want ZoneRow) {
	t.Helper()
	if got := zoneRow(t, r, want.Zone); got != want {
		t.Errorf("zone row\n got %+v\nwant %+v", got, want)
	}
}

func TestZoneRows_AttemptBuckets(t *testing.T) {
	logs := []RunLog{{Seed: 1, Expeditions: []ExpeditionRecord{
		exp(1, "a", won), exp(2, "b", lost), exp(3, "b", quit), exp(4, "b", lost), exp(5, "b", won), exp(6, "c", won),
	}}}
	r := Aggregate(logs, tierContent())
	if len(r.Zones) != 3 || r.Zones[0].Zone != "a" || r.Zones[1].Zone != "b" || r.Zones[2].Zone != "c" {
		t.Fatalf("zone rows %+v, want a, b, c in route order", r.Zones)
	}
	wantRow(t, r, ZoneRow{Zone: "a", Tier: 0, Attempts: [3]int{1, 0, 0}, Clears: [3]int{1, 0, 0}, FirstPick: 1, FirstPickClears: 1})
	wantRow(t, r, ZoneRow{Zone: "b", Tier: 1, Attempts: [3]int{1, 1, 2}, Clears: [3]int{0, 0, 1}, FirstPick: 1})
	wantRow(t, r, ZoneRow{Zone: "c", Tier: 1, Attempts: [3]int{1, 0, 0}, Clears: [3]int{1, 0, 0}})
}

func TestZoneRows_FirstPick(t *testing.T) {
	logs := []RunLog{
		{Seed: 1, Expeditions: []ExpeditionRecord{exp(1, "a", won), exp(2, "b", lost), exp(3, "c", won), exp(4, "b", won)}},
		{Seed: 2, Expeditions: []ExpeditionRecord{exp(1, "a", won), exp(2, "c", won), exp(3, "b", won)}},
	}
	r := Aggregate(logs, tierContent())
	for zone, want := range map[string][2]int{"a": {2, 2}, "b": {1, 0}, "c": {1, 1}} {
		if z := zoneRow(t, r, zone); z.FirstPick != want[0] || z.FirstPickClears != want[1] {
			t.Errorf("zone %s first pick %d clears %d, want %d %d", zone, z.FirstPick, z.FirstPickClears, want[0], want[1])
		}
	}
}

// Review focus 3: a replay of a cleared zone is no attempt.
func TestZoneRows_ReplaysNotAttempts(t *testing.T) {
	replay := exp(2, "a", lost)
	replay.Replay = true
	logs := []RunLog{{Seed: 1, Expeditions: []ExpeditionRecord{exp(1, "a", won), replay, exp(3, "b", won)}}}
	r := Aggregate(logs, tierContent())
	wantRow(t, r, ZoneRow{Zone: "a", Tier: 0, Attempts: [3]int{1, 0, 0}, Clears: [3]int{1, 0, 0}, FirstPick: 1, FirstPickClears: 1, Replays: 1})
}

// Review focus 5: expeditions won by -fight are left out, as cheated fights are.
func TestZoneRows_CheatedExpeditionsSkipped(t *testing.T) {
	cheated := exp(1, "a", won)
	cheated.Cheated = true
	logs := []RunLog{{Seed: 1, Expeditions: []ExpeditionRecord{cheated, exp(2, "b", lost), exp(3, "b", won)}}}
	r := Aggregate(logs, tierContent())
	wantRow(t, r, ZoneRow{Zone: "a", Tier: 0})
	wantRow(t, r, ZoneRow{Zone: "b", Tier: 1, Attempts: [3]int{1, 1, 0}, Clears: [3]int{0, 1, 0}, FirstPick: 1})
}

func TestAggregate_WinExpeditions(t *testing.T) {
	win := func(n int, cheated bool) RunLog {
		m := tea.Model{Phase: model.PhaseCampaignWon}
		m.Campaign.Expeditions = n
		return RunLog{Seed: int64(n), Final: m, Fights: []FightRecord{{Zone: "a", Fight: 1, Won: true, Cheated: cheated}}}
	}
	r := Aggregate([]RunLog{win(5, false), win(9, false), win(7, true)}, tierContent())
	if r.WinExpeditions != 14 || r.MinWinExpeditions != 5 || r.MaxWinExpeditions != 9 {
		t.Errorf("win expeditions %d min %d max %d, want 14 5 9", r.WinExpeditions, r.MinWinExpeditions, r.MaxWinExpeditions)
	}
}

// textRow returns the report line for zone: the line that starts with the
// zone ID and a space.
func textRow(t *testing.T, txt, zone string) string {
	t.Helper()
	for l := range strings.SplitSeq(txt, "\n") {
		if strings.HasPrefix(l, zone+" ") {
			return l
		}
	}
	t.Fatalf("no row for zone %q in:\n%s", zone, txt)
	return ""
}

func TestReportText_ZoneTableAndTierLine(t *testing.T) {
	r := Report{Runs: 2, CampaignWins: 2, WinExpeditions: 10, MinWinExpeditions: 4, MaxWinExpeditions: 6, Zones: []ZoneRow{
		{Zone: "a", Tier: 0, Attempts: [3]int{2, 0, 0}, Clears: [3]int{2, 0, 0}, FirstPick: 2, FirstPickClears: 2},
		{Zone: "b", Tier: 1, Attempts: [3]int{2, 1, 0}, Clears: [3]int{1, 1, 0}, FirstPick: 2, FirstPickClears: 1},
		{Zone: "c", Tier: 1, Attempts: [3]int{1, 0, 0}, Clears: [3]int{1, 0, 0}, FirstPick: 1, FirstPickClears: 1},
	}}
	txt := r.Text(nil, 2)
	for _, want := range []string{
		"expeditions to a win 5.00 (4..6)",
		"tier  attempts  clear%  1st%  2nd%  3rd+%  first-pick  fp-clear%  replays",
		"tier 1 first-pick clear: b 50.0% (2) c 100.0% (1)  spread 50.0",
	} {
		if !strings.Contains(txt, want) {
			t.Errorf("text misses %q:\n%s", want, txt)
		}
	}
	if strings.Contains(txt, "tier 0 ") {
		t.Errorf("a tier with 1 zone has a spread line:\n%s", txt)
	}
	if row := textRow(t, txt, "b"); !strings.Contains(row, "66.7") || !strings.Contains(row, "50.0") {
		t.Errorf("row b %q, want clear%% 66.7 and 1st%% 50.0", row)
	}
}

func TestReportText_NoWinsDash(t *testing.T) {
	if txt := (Report{Runs: 1}).Text(nil, 2); !strings.Contains(txt, "expeditions to a win -") {
		t.Errorf("text with no wins misses %q:\n%s", "expeditions to a win -", txt)
	}
}

// Review focus 2: a zone never attempted prints dashes, not 0.0% or NaN.
func TestReportText_UnattemptedZoneDashes(t *testing.T) {
	row := textRow(t, (Report{Runs: 1, Zones: []ZoneRow{{Zone: "a"}}}).Text(nil, 2), "a")
	if strings.Contains(row, "0.0") || strings.Contains(row, "NaN") || strings.Count(row, "-") != 5 {
		t.Errorf("row %q, want 5 dashes for its rates and no 0.0 or NaN", row)
	}
}

func TestReportText_ZoneDeltas(t *testing.T) {
	base := Report{Runs: 10, Zones: []ZoneRow{{Zone: "b", Attempts: [3]int{10, 0, 0}, Clears: [3]int{9, 0, 0}, FirstPick: 10, FirstPickClears: 9}}}
	cur := Report{Runs: 10, Zones: []ZoneRow{{Zone: "b", Attempts: [3]int{10, 0, 0}, Clears: [3]int{6, 0, 0}, FirstPick: 10, FirstPickClears: 6}}}
	if row := textRow(t, cur.Text(&base, 2), "b"); strings.Count(row, "-30.0▼") != 3 {
		t.Errorf("row %q, want -30.0▼ on clear%%, 1st%% and fp-clear%%", row)
	}
}

// Review focus 1: a baseline saved before N3 has no zone or expedition
// fields; comparing against it gives no deltas on them.
func TestReportText_OldBaselineNoZoneDeltas(t *testing.T) {
	var base Report
	if err := json.Unmarshal([]byte(`{"runs": 200, "campaign_wins": 200}`), &base); err != nil {
		t.Fatal(err)
	}
	cur := Report{
		Runs: 200, CampaignWins: 200, WinExpeditions: 1000, MinWinExpeditions: 5, MaxWinExpeditions: 5,
		Zones: []ZoneRow{{Zone: "a", Attempts: [3]int{200, 0, 0}, Clears: [3]int{200, 0, 0}, FirstPick: 200, FirstPickClears: 200}},
	}
	txt := cur.Text(&base, 2)
	if row := textRow(t, txt, "a"); strings.ContainsAny(row, "▲▼+") {
		t.Errorf("row %q has a delta against a baseline without zones", row)
	}
	if !strings.Contains(txt, "expeditions to a win 5.00 (5..5)") {
		t.Errorf("campaign line has a delta against a baseline without expedition totals:\n%s", txt)
	}
}

// Final review minor 1: a -fight expedition still takes its tier's first
// pick (uncounted), so a later zone of that tier is no first pick.
func TestZoneRows_CheatedExpeditionTakesTierFirstPick(t *testing.T) {
	a, b := exp(1, "a", won), exp(2, "b", won)
	a.Cheated, b.Cheated = true, true
	logs := []RunLog{{Seed: 1, Expeditions: []ExpeditionRecord{a, b, exp(3, "c", lost), exp(4, "c", won)}}}
	r := Aggregate(logs, tierContent())
	wantRow(t, r, ZoneRow{Zone: "b", Tier: 1})
	wantRow(t, r, ZoneRow{Zone: "c", Tier: 1, Attempts: [3]int{1, 1, 0}, Clears: [3]int{0, 1, 0}})
}

// Final review minor 2: the header's labels end where the values under
// them end (right-aligned columns), for a row with no deltas.
func TestReportText_ZoneTableAligned(t *testing.T) {
	r := Report{Runs: 1, Zones: []ZoneRow{{Zone: "barrows", Tier: 1, Attempts: [3]int{100, 10, 1}, Clears: [3]int{100, 10, 1}, FirstPick: 100, FirstPickClears: 100, Replays: 3}}}
	txt := r.Text(nil, 2)
	var header string
	for l := range strings.SplitSeq(txt, "\n") {
		if strings.HasPrefix(l, "zone ") && strings.Contains(l, "first-pick") {
			header = l
		}
	}
	row := textRow(t, txt, "barrows")
	labels := strings.Fields(header)[1:]
	values := strings.Fields(row)[1:]
	if len(labels) != len(values) {
		t.Fatalf("header %q and row %q differ in columns", header, row)
	}
	hEnd, rEnd := 0, 0
	for i, l := range labels {
		hEnd = strings.Index(header[hEnd:], l) + hEnd + len(l)
		rEnd = strings.Index(row[rEnd:], values[i]) + rEnd + len(values[i])
		if hEnd != rEnd {
			t.Errorf("column %q ends at %d, its value %q at %d:\n%s\n%s", l, hEnd, values[i], rEnd, header, row)
		}
	}
}
