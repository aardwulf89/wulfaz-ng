// Command sim plays seeded Wulfaz runs headless with a simple bot, checks
// invariants every step, and prints a balance report (spec J). Run it from
// the repo root:
//
//	go run ./cmd/sim -runs 200
//	go run ./cmd/sim -save-baseline /tmp/base.json   # before a change
//	go run ./cmd/sim -baseline /tmp/base.json        # after: deltas ▲/▼
//	go run ./cmd/sim -replay 42 -until 17 -dump      # one run, model at a step
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"time"

	"wulfaz/internal/sim"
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
	random := fs.Float64("random", 0.1, "bot: chance of a random action (and of acting before a deadline)")
	chaos := fs.Bool("chaos", false, "bot: also take meta actions (pause, settings, abandon)")
	stepCap := fs.Int("stepcap", 20000, "steps per run before a step-cap violation")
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
	reg, err := template.LoadContentDir(*data)
	if err != nil {
		fmt.Fprintf(stderr, "sim: load %s: %v\n", *data, err)
		return 2
	}
	c := reg.Snapshot()
	cfg := sim.Config{Seed: *seed, RandomRate: *random, Chaos: *chaos, StepCap: *stepCap, Until: *until}
	newPolicy := func() sim.Policy { return sim.NewGreedy(*random) }
	n := *runs
	if *replay != 0 {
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
	if *replay != 0 {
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
	} else if *replay == 0 || !*dump {
		fmt.Fprint(stdout, report.Text(base, *threshold))
	}
	fmt.Fprintf(stderr, "wall %s\n", wall.Round(time.Millisecond))

	violations := 0
	for _, l := range logs {
		for _, v := range l.Violations {
			if violations < 10 {
				fmt.Fprintf(stderr, "violation seed %d step %d [%s] %s: %s\n  replay: %s\n", v.Seed, v.Step, v.Rule, v.Action, v.Detail, v.Replay())
			}
			violations++
		}
	}
	if violations > 0 {
		return 1
	}
	return 0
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
