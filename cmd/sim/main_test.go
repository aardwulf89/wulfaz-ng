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
