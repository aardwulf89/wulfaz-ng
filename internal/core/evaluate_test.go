package core

import "testing"

func TestHasTag(t *testing.T) {
	tags := []Tag{"mech", "heavy", "assault"}

	if !HasTag(tags, Tag("mech")) {
		t.Error("expected to find 'mech' tag")
	}
	if !HasTag(tags, Tag("heavy")) {
		t.Error("expected to find 'heavy' tag")
	}
	if HasTag(tags, Tag("light")) {
		t.Error("expected to not find 'light' tag")
	}
	if HasTag(nil, Tag("mech")) {
		t.Error("expected nil tags to return false")
	}
}
