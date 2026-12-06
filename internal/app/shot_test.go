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

// stepN calls s.step n times and fails on any lock or quit.
func stepN(t *testing.T, s *shooter, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if lock, quit := s.step(); lock || quit {
			t.Fatalf("step %d: lock=%v quit=%v, want neither", i, lock, quit)
		}
	}
}

func TestShooterSequence(t *testing.T) {
	s := newShooter("/tmp/x")
	stepN(t, s, 59)
	if s.pending != "" {
		t.Fatalf("pending %q before tick 60", s.pending)
	}
	stepN(t, s, 1)
	if s.pending != "/tmp/x-rolling.png" {
		t.Fatalf("pending %q at tick 60, want the rolling shot", s.pending)
	}
	stepN(t, s, 3) // waits for Draw to save it
	s.saved()

	if lock, quit := s.step(); !lock || quit {
		t.Fatalf("after the first shot: lock=%v quit=%v, want lock only", lock, quit)
	}
	stepN(t, s, 59)
	if s.pending != "" {
		t.Fatalf("pending %q before 60 ticks after the lock", s.pending)
	}
	stepN(t, s, 1)
	if s.pending != "/tmp/x-locked.png" {
		t.Fatalf("pending %q 60 ticks after the lock, want the locked shot", s.pending)
	}
	s.saved()
	if _, quit := s.step(); !quit {
		t.Fatal("no quit after the second shot")
	}
}
