package model

import "testing"

func TestKindOf(t *testing.T) {
	cases := []struct {
		msg  Msg
		want Kind
	}{
		{DieSelected{}, KindInput},
		{CampaignStarted{}, KindSetup},
		{ZoneSelected{}, KindInput},
		{ResultsClosed{}, KindInput},
		{CampaignLeft{}, KindInput},
		{RerollRequested{}, KindResult},
		{BatchedMsgs{}, KindResult},
	}
	for _, c := range cases {
		if got := KindOf(c.msg); got != c.want {
			t.Errorf("KindOf(%T) = %v, want %v", c.msg, got, c.want)
		}
	}
	if KindInput.String() != "input" {
		t.Errorf("KindInput.String() = %q, want input", KindInput.String())
	}
}
