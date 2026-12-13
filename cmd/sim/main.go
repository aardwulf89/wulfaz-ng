// Command sim plays seeded Wulfaz campaigns headless with a simple bot and
// a fixed hub policy, checks invariants (data rules every step, code rules
// per Msg type), and prints a balance report (specs J, N). Run it from the
// repo root:
//
//	go run ./cmd/sim -runs 200
//	go run ./cmd/sim -save-baseline /tmp/base.json   # before a change
//	go run ./cmd/sim -baseline /tmp/base.json        # after: deltas ▲/▼
//	go run ./cmd/sim -replay 42 -until 17 -dump      # one run, model at a step
//	go run ./cmd/sim -fight 2 -cheat item=<id>       # start play at expedition 3
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"wulfaz/internal/model"
	"wulfaz/internal/sim"
	"wulfaz/internal/tea"
	"wulfaz/internal/template"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is the CLI: exit 1 on any violation, 2 on a usage or load error.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sim", flag.ContinueOnError)
	fs.SetOutput(stderr)
	runs := fs.Int("runs", 200, "number of seeded runs")
	seed := fs.Int64("seed", 1, "first seed")
	workers := fs.Int("workers", runtime.NumCPU(), "parallel runs")
	random := fs.Float64("random", 0.1, "bot: chance of a random action")
	chaos := fs.Bool("chaos", false, "bot: also take meta actions (pause, settings, abandon) and tour action types")
	fight := fs.Int("fight", 0, "win every fight of the first N expeditions by cheat; the bot picks their rewards")
	maxExpeditions := fs.Int("max-expeditions", 30, "expeditions before a campaign counts as stalled")
	var cheatArgs cheatList
	fs.Var(&cheatArgs, "cheat", "apply in order, each at the first state that takes it (repeatable): "+cheatUsages())
	stepCap := fs.Int("stepcap", 0, "steps per run before a step-cap violation (0 = 5000 per expedition)")
	trace := fs.Bool("trace", false, "print each step as: seed step label")
	replay := fs.Int64("replay", 0, "play this one seed (with -until, -dump, -trace)")
	until := fs.Int("until", 0, "stop the run after this step")
	dump := fs.Bool("dump", false, "print the model (JSON) where the run stopped")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	baseline := fs.String("baseline", "", "compare against this saved report")
	saveBaseline := fs.String("save-baseline", "", "save the report (JSON) here")
	threshold := fs.Float64("threshold", 2.0, "mark deltas of at least this many points")
	twice := fs.Bool("twice", false, "run each seed twice; differing actions are a determinism violation")
	data := fs.String("data", "data/templates", "content directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 || *runs < 1 {
		fmt.Fprintf(stderr, "sim: bad arguments %v\n", fs.Args())
		return 2
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	replaying := set["replay"] // -replay 0 replays seed 0
	if !replaying && (set["until"] || set["dump"]) {
		fmt.Fprintln(stderr, "sim: -until and -dump need -replay <seed>")
		return 2
	}
	reg, err := template.LoadContentDir(*data)
	if err != nil {
		fmt.Fprintf(stderr, "sim: load %s: %v\n", *data, err)
		return 2
	}
	c := reg.Snapshot()
	var cheats []model.Msg
	for _, a := range cheatArgs {
		msg, err := tea.ParseCheat(a)
		if err != nil {
			fmt.Fprintf(stderr, "sim: -cheat %s: %v\n", a, err)
			return 2
		}
		cheats = append(cheats, msg)
	}
	cfg := sim.Config{Seed: *seed, RandomRate: *random, Chaos: *chaos, StepCap: *stepCap, Until: *until, JumpTo: *fight, MaxExpeditions: *maxExpeditions, Cheats: cheats}
	newPolicy := func() sim.Policy { return sim.NewGreedy(*random) }
	if *chaos {
		newPolicy = func() sim.Policy { return sim.NewExplorer(*random, sim.NewGreedy(*random)) }
	}
	runFlags := shapingFlags(fs, cheatArgs)
	n := *runs
	if replaying {
		cfg.Seed, n = *replay, 1
	}
	start := time.Now()
	logs := sim.RunMany(c, cfg, n, *workers, newPolicy)
	if *twice {
		again := sim.RunMany(c, cfg, n, *workers, newPolicy)
		for i := range logs {
			if !slices.Equal(labels(logs[i]), labels(again[i])) {
				logs[i].Violations = append(logs[i].Violations, sim.Violation{
					Seed: logs[i].Seed, Step: firstDiff(labels(logs[i]), labels(again[i])),
					Rule: "determinism", Detail: "the same seed took different actions on a second run",
				})
			}
		}
	}
	wall := time.Since(start)

	if *trace {
		for _, l := range logs {
			for _, s := range l.Steps {
				fmt.Fprintf(stdout, "%d %d %s\n", l.Seed, s.N, s.Label)
			}
		}
	}
	if replaying {
		if *dump {
			b, err := json.MarshalIndent(logs[0].Final, "", "  ")
			if err != nil {
				fmt.Fprintf(stderr, "sim: dump: %v\n", err)
				return 2
			}
			fmt.Fprintln(stdout, string(b))
		}
	}
	report := sim.Aggregate(logs, c)
	var base *sim.Report
	if *baseline != "" {
		b, err := os.ReadFile(*baseline)
		if err == nil {
			base = &sim.Report{}
			err = json.Unmarshal(b, base)
		}
		if err != nil {
			fmt.Fprintf(stderr, "sim: baseline %s: %v\n", *baseline, err)
			return 2
		}
	}
	if *saveBaseline != "" {
		b, err := json.MarshalIndent(report, "", "  ")
		if err == nil {
			err = os.WriteFile(*saveBaseline, b, 0o644)
		}
		if err != nil {
			fmt.Fprintf(stderr, "sim: save baseline: %v\n", err)
			return 2
		}
	}
	if *asJSON {
		b, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "sim: json: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
	} else if !replaying || !*dump {
		fmt.Fprint(stdout, report.Text(base, *threshold))
	}
	fmt.Fprintf(stderr, "wall %s\n", wall.Round(time.Millisecond))

	violations, rejected := 0, false
	for _, l := range logs {
		for _, v := range l.Violations {
			if violations < 10 {
				fmt.Fprintf(stderr, "violation seed %d step %d [%s] %s: %s\n  replay: %s%s\n", v.Seed, v.Step, v.Rule, v.Action, v.Detail, v.Replay(), runFlags)
			}
			violations++
			rejected = rejected || v.Rule == "cheat"
		}
	}
	switch {
	case rejected:
		return 2 // a cheat the state refused: a usage error, not a game bug
	case violations > 0:
		return 1
	}
	return 0
}

// cheatList collects repeated -cheat flags.
type cheatList []string

func (c *cheatList) String() string     { return strings.Join(*c, " ") }
func (c *cheatList) Set(s string) error { *c = append(*c, s); return nil }

func cheatUsages() string {
	var us []string
	for _, s := range tea.Cheats() {
		us = append(us, s.Usage)
	}
	return strings.Join(us, "; ")
}

// shapingFlags are the set flags that change what a run plays, as a suffix
// for a violation's replay command: without them the replay is another run.
func shapingFlags(fs *flag.FlagSet, cheats cheatList) string {
	var b strings.Builder
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "random", "stepcap", "fight", "max-expeditions", "data":
			fmt.Fprintf(&b, " -%s %s", f.Name, f.Value)
		case "chaos":
			b.WriteString(" -chaos")
		}
	})
	for _, c := range cheats {
		fmt.Fprintf(&b, " -cheat %s", c)
	}
	return b.String()
}

func labels(l sim.RunLog) []string {
	out := make([]string, len(l.Steps))
	for i, s := range l.Steps {
		out[i] = s.Label
	}
	return out
}

// firstDiff returns the step number (1-based) where a and b first differ.
func firstDiff(a, b []string) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return i + 1
		}
	}
	return min(len(a), len(b)) + 1
}
