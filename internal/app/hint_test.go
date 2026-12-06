package app

import "testing"

// The inter-combat key hint lists only the number keys a screen can use: a
// level-up screen may hold 1 or 2 options (spec E Q8).
func TestInterCombatKeysText(t *testing.T) {
	for n, want := range map[int]string{
		0: "ESC=Quit",
		1: "1=Select  ESC=Quit",
		2: "1/2=Select  ESC=Quit",
		3: "1/2/3=Select  ESC=Quit",
	} {
		if got := interCombatKeysText(n); got != want {
			t.Errorf("interCombatKeysText(%d) = %q, want %q", n, got, want)
		}
	}
}
