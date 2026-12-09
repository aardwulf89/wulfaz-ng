package app

import "testing"

func TestNextSeed(t *testing.T) {
	t.Setenv("WULFAZ_SEED", "42")
	if got := nextSeed(); got != 42 {
		t.Errorf("WULFAZ_SEED=42: nextSeed() = %d, want 42", got)
	}
	t.Setenv("WULFAZ_SEED", "x")
	if got := nextSeed(); got == 0 {
		t.Error("WULFAZ_SEED=x: nextSeed() = 0, want the clock fallback")
	}
	t.Setenv("WULFAZ_SEED", "")
	if got := nextSeed(); got == 0 {
		t.Error("WULFAZ_SEED unset: nextSeed() = 0, want the clock fallback")
	}
}
