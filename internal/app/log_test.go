package app

import (
	"slices"
	"testing"

	"wulfaz/internal/model"
)

func TestVisibleLogLines(t *testing.T) {
	log := []model.LogLine{{Text: "a"}, {Text: "b", ShowAt: 500}, {Text: "c"}}
	if got := visibleLogLines(log, 100); !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("now 100: got %v", got)
	}
	if got := visibleLogLines(log, 500); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("now 500: got %v", got)
	}
}
