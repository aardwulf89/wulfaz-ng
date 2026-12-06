package app

import "testing"

func TestParseShotSize(t *testing.T) {
	w, h, err := ParseShotSize("1120x630")
	if err != nil || w != 1120 || h != 630 {
		t.Errorf(`ParseShotSize("1120x630") = %d, %d, %v; want 1120, 630, nil`, w, h, err)
	}
	for _, bad := range []string{"1120", "0x630", "axb", "1120x", "-5x630"} {
		if _, _, err := ParseShotSize(bad); err == nil {
			t.Errorf("ParseShotSize(%q) accepted", bad)
		}
	}
}

// stepN calls s.step n times and fails on any action.
func stepN(t *testing.T, s *shooter, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if act := s.step(); act != shotNone {
			t.Fatalf("step %d: action %v, want none", i, act)
		}
	}
}

// stage checks one stage: its action on the first step, no shot for 59
// more ticks, then the shot named want; then Draw saves it.
func stage(t *testing.T, s *shooter, act shotAction, want string) {
	t.Helper()
	if got := s.step(); got != act {
		t.Fatalf("stage %s: first step action %v, want %v", want, got, act)
	}
	stepN(t, s, shotDelay-1)
	if s.pending != "" {
		t.Fatalf("pending %q before %d ticks into stage %s", s.pending, shotDelay, want)
	}
	stepN(t, s, 1)
	if s.pending != want {
		t.Fatalf("pending %q, want %q", s.pending, want)
	}
	stepN(t, s, 3) // waits for Draw to save it
	s.saved()
}

func TestShooterSequence(t *testing.T) {
	s := newShooter("/tmp/x")
	stage(t, s, shotNone, "/tmp/x-rolling.png")
	stage(t, s, shotLock, "/tmp/x-locked.png")
	if act := s.step(); act != shotQuit {
		t.Fatalf("after the second shot: %v, want quit", act)
	}
}

func TestShooterPartySequence(t *testing.T) {
	s := newShooter("/tmp/x")
	s.party = true
	stage(t, s, shotNone, "/tmp/x-rolling.png")
	stage(t, s, shotLock, "/tmp/x-locked.png")
	stage(t, s, shotWin, "/tmp/x-reward.png")
	stage(t, s, shotItems, "/tmp/x-items.png")
	stage(t, s, shotDrag, "/tmp/x-drag.png")
	stage(t, s, shotDrop, "/tmp/x-equipped.png")
	if act := s.step(); act != shotQuit {
		t.Fatalf("after the party shots: %v, want quit", act)
	}
}
