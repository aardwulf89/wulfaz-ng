package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"wulfaz/internal/sim"
)

func init() { sim.ModelDir = "../../internal/model" }

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(append([]string{"-data", "../../data/templates"}, args...), &out, &errb)
	return code, out.String(), errb.String()
}

func TestCLI_ReplayDumpUntil(t *testing.T) {
	code, out, errs := runCLI(t, "-replay", "1", "-until", "5", "-dump")
	if code != 0 {
		t.Fatalf("exit %d, stderr %s", code, errs)
	}
	if !strings.Contains(out, `"FightNumber"`) {
		t.Errorf("no model dump in stdout:\n%.500s", out)
	}
}

func TestCLI_BaselineRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "base.json")
	if code, _, errs := runCLI(t, "-runs", "5", "-save-baseline", path); code != 0 {
		t.Fatalf("save exit %d: %s", code, errs)
	}
	code, out, errs := runCLI(t, "-runs", "5", "-baseline", path)
	if code != 0 {
		t.Fatalf("compare exit %d: %s", code, errs)
	}
	if !strings.Contains(out, "+0.0") {
		t.Errorf("no +0.0 deltas:\n%s", out)
	}
}

func TestCLI_BadFlag(t *testing.T) {
	if code, _, _ := runCLI(t, "-runs", "x"); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
}

func TestCLI_Twice(t *testing.T) {
	if code, out, errs := runCLI(t, "-runs", "3", "-twice"); code != 0 {
		t.Errorf("exit %d\n%s\n%s", code, out, errs)
	}
}

func TestCLI_CheatUnknownExits2(t *testing.T) {
	code, _, errs := runCLI(t, "-runs", "1", "-cheat", "nope")
	if code != 2 || !strings.Contains(errs, "nope") {
		t.Errorf("exit %d, stderr %q; want 2 naming the cheat", code, errs)
	}
}

// A rejected cheat is reported on stderr, exits 2, and its replay line
// carries the flags that shaped the run, so the replay is the same run.
func TestCLI_CheatRejectedExits2(t *testing.T) {
	code, _, errs := runCLI(t, "-runs", "1", "-chaos", "-cheat", "item=nope")
	if code != 2 || !strings.Contains(errs, "rejected") {
		t.Fatalf("exit %d, stderr %q; want 2 and the rejection", code, errs)
	}
	if !strings.Contains(errs, "-chaos") || !strings.Contains(errs, "-cheat item=nope") {
		t.Errorf("replay line drops the run's flags:\n%s", errs)
	}
}

func TestCLI_Fight(t *testing.T) {
	if code, out, errs := runCLI(t, "-runs", "2", "-fight", "3", "-cheat", "hp=player_1:1"); code != 0 {
		t.Errorf("exit %d\n%s\n%s", code, out, errs)
	}
}

func TestCLI_ReplaySeedZero(t *testing.T) {
	code, out, errs := runCLI(t, "-replay", "0", "-until", "3", "-dump")
	if code != 0 || !strings.Contains(out, `"FightNumber"`) {
		t.Errorf("exit %d, no dump of seed 0\n%.300s\n%s", code, out, errs)
	}
}

func TestCLI_UntilAndDumpNeedReplay(t *testing.T) {
	for _, args := range [][]string{{"-runs", "1", "-until", "3"}, {"-runs", "1", "-dump"}} {
		if code, _, _ := runCLI(t, args...); code != 2 {
			t.Errorf("%v: exit %d, want 2 (needs -replay)", args, code)
		}
	}
}
