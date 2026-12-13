package model

import "testing"

func TestEventKind_Presented(t *testing.T) {
	for k := EventInvalid; k <= EventUpkeepTicked; k++ {
		if got, want := k.Presented(), k != EventDieUsed && k != EventUpkeepTicked; got != want {
			t.Errorf("%s.Presented() = %v, want %v", k, got, want)
		}
	}
}
