package sim

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"wulfaz/internal/model"
	"wulfaz/internal/template"
)

// ModelDir is the internal/model source directory Aggregate scans for Input
// Msg names (set by the CLI and tests, relative to their working directory).
var ModelDir = "internal/model"

// Report is many campaigns aggregated, every row keyed by a Content ID.
// "Win rate" is per fight unless it says campaign; "held" means at fight
// start.
type Report struct {
	Runs            int         `json:"runs"`
	FirstSeed       int64       `json:"first_seed"`
	LastSeed        int64       `json:"last_seed"`
	Violations      int         `json:"violations"`
	FirstViolations []Violation `json:"first_violations,omitempty"`
	CampaignWins    int         `json:"campaign_wins"`
	Stalled         int         `json:"stalled"` // campaigns stopped at the expedition cap
	MeanCleared     float64     `json:"mean_zones_cleared"`
	// WinExpeditions sums Final.Campaign.Expeditions over the counted
	// campaign wins; Min and Max bound it (spec N, N3).
	WinExpeditions    int            `json:"win_expeditions"`
	MinWinExpeditions int            `json:"min_win_expeditions"`
	MaxWinExpeditions int            `json:"max_win_expeditions"`
	Zones             []ZoneRow      `json:"zones"`
	ManaDiceUsed      int            `json:"mana_dice_used"` // ManaDieUsed steps over all runs (spec K)
	BurstCasts        int            `json:"burst_casts"`    // SpellCast steps over all runs
	Fights            []FightRow     `json:"fights"`
	Encounters        []EncRow       `json:"encounters"`
	Items             []ItemRow      `json:"items"`
	Roles             []RoleRow      `json:"roles"`
	NeverSeen         NeverSeen      `json:"never_seen"`
	NeverTaken        []string       `json:"never_taken"`
	Checks            map[string]int `json:"checks"` // Msg type → determinism and mutation checks run
	ScoreWarning      []string       `json:"score_warning"`
	Errors            []string       `json:"errors,omitempty"`
}

// FightRow is one fight of a zone's expeditions: played fights there that
// were won or lost, the wins, and the defeats.
type FightRow struct {
	Zone    string `json:"zone"`
	Fight   int    `json:"fight"`
	Entered int    `json:"entered"`
	Won     int    `json:"won"`
	DiedAt  int    `json:"died_at"`
}

// fightKey keys a FightRow.
type fightKey struct {
	zone  string
	fight int
}

// EncRow is one encounter: fights against it and fights won.
type EncRow struct {
	ID   string `json:"id"`
	Seen int    `json:"seen"`
	Won  int    `json:"won"`
}

// ItemRow is one item: reward offers and picks, fights started holding it
// and those won.
type ItemRow struct {
	ID         string `json:"id"`
	Offered    int    `json:"offered"`
	Picked     int    `json:"picked"`
	HeldFights int    `json:"held_fights"`
	HeldWins   int    `json:"held_wins"`
}

// RoleRow is one role template: fights started with it in the roster, wins.
type RoleRow struct {
	ID     string `json:"id"`
	Label  string `json:"label"` // "role L<level>"
	Fights int    `json:"fights"`
	Wins   int    `json:"wins"`
}

// NeverSeen lists Content IDs no run met.
type NeverSeen struct {
	Encounters []string `json:"encounters"`
	Items      []string `json:"items"`
	Roles      []string `json:"roles"`
}

// Aggregate folds logs into a report over c.
func Aggregate(logs []RunLog, c template.Content) Report {
	r := Report{Runs: len(logs)}
	if len(logs) > 0 {
		r.FirstSeed, r.LastSeed = logs[0].Seed, logs[len(logs)-1].Seed
	}
	fights := map[fightKey]*FightRow{}
	encs := map[string]*EncRow{}
	for _, e := range c.Encounters {
		encs[e.ID] = &EncRow{ID: e.ID}
	}
	items := map[string]*ItemRow{}
	for id := range c.Items {
		items[id] = &ItemRow{ID: id}
	}
	roles := map[string]*RoleRow{}
	for id, l := range c.Lines {
		roles[id] = &RoleRow{ID: id, Label: fmt.Sprintf("%s L%d", l.Role, l.Level)}
	}
	taken := map[string]bool{}
	r.Checks = map[string]int{}
	changed := map[string]bool{}
	cleared := 0
	for _, l := range logs {
		r.Violations += len(l.Violations)
		r.ManaDiceUsed += l.MsgCounts["ManaDieUsed"]
		r.BurstCasts += l.MsgCounts["SpellCast"]
		for _, v := range l.Violations {
			if len(r.FirstViolations) < 10 {
				r.FirstViolations = append(r.FirstViolations, v)
			}
		}
		cheatedEnd := len(l.Fights) > 0 && l.Fights[len(l.Fights)-1].Cheated
		if l.Final.Phase == model.PhaseCampaignWon && !cheatedEnd { // -fight past the route: not a win
			r.CampaignWins++
			n := l.Final.Campaign.Expeditions
			r.WinExpeditions += n
			if r.CampaignWins == 1 || n < r.MinWinExpeditions {
				r.MinWinExpeditions = n
			}
			r.MaxWinExpeditions = max(r.MaxWinExpeditions, n)
		}
		if l.Stalled {
			r.Stalled++
		}
		for _, ok := range l.Final.Campaign.Cleared {
			if ok {
				cleared++
			}
		}
		for _, s := range l.Steps {
			taken[s.Type] = true
		}
		for key, n := range l.Checked {
			r.Checks[strings.SplitN(key, "@", 2)[0]] += n
		}
		for f := range l.Changed {
			changed[f] = true
		}
		for _, f := range l.Fights {
			if f.Cheated || !f.Won && !f.Lost {
				continue // won by -fight, abandoned, or cut off: not a played fight
			}
			k := fightKey{f.Zone, f.Fight}
			row := fights[k]
			if row == nil {
				row = &FightRow{Zone: f.Zone, Fight: f.Fight}
				fights[k] = row
			}
			row.Entered++
			if f.Won {
				row.Won++
			} else {
				row.DiedAt++
			}
			if e := encs[f.Encounter]; e != nil {
				e.Seen++
				if f.Won {
					e.Won++
				}
			}
			for _, id := range uniq(f.Items) {
				if it := items[id]; it != nil {
					it.HeldFights++
					if f.Won {
						it.HeldWins++
					}
				}
			}
			for _, id := range uniq(f.Roster) {
				if ro := roles[id]; ro != nil {
					ro.Fights++
					if f.Won {
						ro.Wins++
					}
				}
			}
		}
		for _, rw := range l.Rewards {
			for _, id := range rw.Options {
				if it := items[id]; it != nil {
					it.Offered++
				}
			}
			if rw.Picked >= 0 && rw.Picked < len(rw.Options) {
				if it := items[rw.Options[rw.Picked]]; it != nil {
					it.Picked++
				}
			}
		}
	}
	if len(logs) > 0 {
		r.MeanCleared = float64(cleared) / float64(len(logs))
	}
	r.Fights = fightRows(fights, c.Route)
	r.Zones = zoneRows(logs, c.Route)
	for _, k := range sortedKeys(encs) {
		r.Encounters = append(r.Encounters, *encs[k])
		if encs[k].Seen == 0 {
			r.NeverSeen.Encounters = append(r.NeverSeen.Encounters, k)
		}
	}
	for _, k := range sortedKeys(items) {
		r.Items = append(r.Items, *items[k])
		if it := items[k]; it.Offered == 0 && it.HeldFights == 0 {
			r.NeverSeen.Items = append(r.NeverSeen.Items, k)
		}
	}
	for _, k := range sortedKeys(roles) {
		r.Roles = append(r.Roles, *roles[k])
		if roles[k].Fights == 0 {
			r.NeverSeen.Roles = append(r.NeverSeen.Roles, k)
		}
	}
	kinds, err := MsgKinds(ModelDir)
	if err != nil {
		r.Errors = append(r.Errors, "never-taken: "+err.Error())
	}
	for _, name := range sortedKeys(kinds) {
		if kinds[name] == model.KindInput && !taken[name] {
			r.NeverTaken = append(r.NeverTaken, name)
		}
	}
	for _, f := range sortedKeys(changed) {
		if !scoreReads(f) {
			r.ScoreWarning = append(r.ScoreWarning, f)
		}
	}
	return r
}

// fightRows orders the rows by the zone's place in the route (zones not in
// it last, by ID), then by fight.
func fightRows(rows map[fightKey]*FightRow, route template.Route) []FightRow {
	pos := map[string]int{}
	for i, z := range route.Zones {
		pos[z.ID] = i
	}
	place := func(zone string) int {
		if p, ok := pos[zone]; ok {
			return p
		}
		return len(route.Zones)
	}
	out := make([]FightRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, *row)
	}
	slices.SortFunc(out, func(a, b FightRow) int {
		return cmp.Or(
			cmp.Compare(place(a.Zone), place(b.Zone)),
			cmp.Compare(a.Zone, b.Zone),
			cmp.Compare(a.Fight, b.Fight),
		)
	})
	return out
}

// scoreReads reports whether Score reads the leaf path f, or leaves it out
// on purpose (ScoreIgnores).
func scoreReads(f string) bool {
	under := func(p string) bool { return f == p || strings.HasPrefix(f, p+".") }
	if slices.ContainsFunc(ScoreReads, under) {
		return true
	}
	for p := range ScoreIgnores {
		if under(p) {
			return true
		}
	}
	return false
}

func uniq(ids []string) []string {
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}

func sortedKeys[K int | string, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func pct(n, of int) float64 {
	if of == 0 {
		return 0
	}
	return 100 * float64(n) / float64(of)
}

// perRun is n per run, 0 with no runs.
func perRun(n, runs int) float64 {
	if runs == 0 {
		return 0
	}
	return float64(n) / float64(runs)
}

// delta formats cur against base's rate: " +5.0▲" past the threshold.
func delta(cur, base float64, hasBase bool, threshold float64) string {
	if !hasBase {
		return ""
	}
	d := cur - base
	mark := ""
	switch {
	case d >= threshold:
		mark = "▲"
	case d <= -threshold:
		mark = "▼"
	}
	return fmt.Sprintf(" %+.1f%s", d, mark)
}

// Text renders the report in stable order; with base, each rate gets a
// signed delta in percentage points, marked ▲/▼ at |Δ| ≥ threshold.
func (r Report) Text(base *Report, threshold float64) string {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	hb := base != nil
	if base == nil {
		base = &Report{}
	}
	p("runs %d  seeds %d..%d  violations %d\n", r.Runs, r.FirstSeed, r.LastSeed, r.Violations)
	winRate := pct(r.CampaignWins, r.Runs)
	toWin := "-"
	if r.CampaignWins > 0 {
		mean := float64(r.WinExpeditions) / float64(r.CampaignWins)
		// A baseline saved before N3 has no expedition totals: no delta.
		baseMean := perRun(base.WinExpeditions, base.CampaignWins)
		toWin = fmt.Sprintf("%.2f%s (%d..%d)", mean, delta(mean, baseMean, hb && base.WinExpeditions > 0, threshold), r.MinWinExpeditions, r.MaxWinExpeditions)
	}
	p("campaign win rate %.1f%%%s (%d/%d)  stalled %d  mean zones cleared %.2f  expeditions to a win %s\n", winRate, delta(winRate, pct(base.CampaignWins, base.Runs), hb, threshold), r.CampaignWins, r.Runs, r.Stalled, r.MeanCleared, toWin)
	mana, baseMana := perRun(r.ManaDiceUsed, r.Runs), perRun(base.ManaDiceUsed, base.Runs)
	burst, baseBurst := perRun(r.BurstCasts, r.Runs), perRun(base.BurstCasts, base.Runs)
	p("mana dice used / run %.2f%s  burst casts / run %.2f%s\n", mana, delta(mana, baseMana, hb, threshold), burst, delta(burst, baseBurst, hb, threshold))

	p("\nzone  fight  entered  win%%  died\n")
	bf := map[fightKey]FightRow{}
	for _, f := range base.Fights {
		bf[fightKey{f.Zone, f.Fight}] = f
	}
	for _, f := range r.Fights {
		w := pct(f.Won, f.Entered)
		o, ok := bf[fightKey{f.Zone, f.Fight}]
		p("%-10s %5d  %7d  %5.1f%s  %4d\n", f.Zone, f.Fight, f.Entered, w, delta(w, pct(o.Won, o.Entered), hb && ok, threshold), f.DiedAt)
	}

	writeZones(&b, r, *base, hb, threshold)

	p("\nencounter  seen  win%%\n")
	be := map[string]EncRow{}
	for _, e := range base.Encounters {
		be[e.ID] = e
	}
	for _, e := range r.Encounters {
		if e.Seen == 0 {
			continue
		}
		w := pct(e.Won, e.Seen)
		o, ok := be[e.ID]
		p("%-24s %5d  %5.1f%s\n", e.ID, e.Seen, w, delta(w, pct(o.Won, o.Seen), hb && ok && o.Seen > 0, threshold))
	}

	p("\nitem  offered  picked  pick%%  held  win%%\n")
	bi := map[string]ItemRow{}
	for _, it := range base.Items {
		bi[it.ID] = it
	}
	for _, it := range r.Items {
		if it.Offered == 0 && it.HeldFights == 0 {
			continue
		}
		o, ok := bi[it.ID]
		pr, w := pct(it.Picked, it.Offered), pct(it.HeldWins, it.HeldFights)
		p("%-24s %7d %7d  %5.1f%s  %4d  %5.1f%s\n", it.ID, it.Offered, it.Picked,
			pr, delta(pr, pct(o.Picked, o.Offered), hb && ok && o.Offered > 0, threshold),
			it.HeldFights, w, delta(w, pct(o.HeldWins, o.HeldFights), hb && ok && o.HeldFights > 0, threshold))
	}

	p("\nrole  fights  win%%\n")
	br := map[string]RoleRow{}
	for _, ro := range base.Roles {
		br[ro.ID] = ro
	}
	for _, ro := range r.Roles {
		if ro.Fights == 0 {
			continue
		}
		w := pct(ro.Wins, ro.Fights)
		o, ok := br[ro.ID]
		p("%-24s %-12s %6d  %5.1f%s\n", ro.ID, ro.Label, ro.Fights, w, delta(w, pct(o.Wins, o.Fights), hb && ok && o.Fights > 0, threshold))
	}

	list := func(name string, xs []string) {
		if len(xs) > 0 {
			p("%s: %s\n", name, strings.Join(xs, " "))
		}
	}
	b.WriteString("\n")
	list("never seen encounters", r.NeverSeen.Encounters)
	list("never seen items", r.NeverSeen.Items)
	list("never seen roles", r.NeverSeen.Roles)
	list("never taken actions", r.NeverTaken)
	var checks []string
	for _, name := range sortedKeys(r.Checks) {
		checks = append(checks, fmt.Sprintf("%s %d", name, r.Checks[name]))
	}
	list("checks", checks)
	list("score never reads (changed fields)", r.ScoreWarning)
	list("errors", r.Errors)
	return b.String()
}

// ContentSections maps each template.Content field to the report section
// that shows it in play (backstop 4: a new Content field needs a home).
var ContentSections = map[string]string{
	"Units":      "encounters", // enemy units enter play through encounters
	"Items":      "items",
	"Encounters": "encounters",
	"Lines":      "roles",
	"Route":      "fights",     // the route's zones key the fight rows
	"Keywords":   "encounters", // UI text only; keywords reach play on unit faces
}

// SectionSeen reports whether section has a row the runs observed.
func (r Report) SectionSeen(section string) bool {
	switch section {
	case "fights":
		for _, f := range r.Fights {
			if f.Entered > 0 {
				return true
			}
		}
	case "encounters":
		for _, e := range r.Encounters {
			if e.Seen > 0 {
				return true
			}
		}
	case "items":
		for _, it := range r.Items {
			if it.Offered > 0 || it.HeldFights > 0 {
				return true
			}
		}
	case "roles":
		for _, ro := range r.Roles {
			if ro.Fights > 0 {
				return true
			}
		}
	}
	return false
}
