package app

import "testing"

// The inter-combat key hint lists only the number keys a screen can use: a
// level-up screen may hold 1 or 2 options (spec E Q8).
func TestInterCombatKeysText(t *testing.T) {
	for n, want := range map[int]string{
		0: "ESC=Abandon",
		1: "1=Select  ESC=Abandon",
		2: "1/2=Select  ESC=Abandon",
		3: "1/2/3=Select  ESC=Abandon",
	} {
		if got := interCombatKeysText(n); got != want {
			t.Errorf("interCombatKeysText(%d) = %q, want %q", n, got, want)
		}
	}
}
