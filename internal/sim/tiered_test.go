package sim

import (
	"reflect"
	"strings"
	"sync"
	"testing"

	"wulfaz/internal/tea"
)

// The Model's types are checked once for what JSON can't carry (J1.13f).
func TestUnserializable_FlagsForbiddenKinds(t *testing.T) {
	if got := unserializable(reflect.TypeFor[tea.Model]()); len(got) != 0 {
		t.Errorf("tea.Model: %v", got)
	}
	type bad struct {
		OK   []map[string]int
		Fn   func()
		Ch   chan int
		Ptr  *int
		Any  map[string]any
		Mu   sync.Mutex
		Deep struct{ Inner []func() }
	}
	got := unserializable(reflect.TypeFor[bad]())
	want := []string{"Fn", "Ch", "Ptr", "Mu", "Deep.Inner"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unserializable = %v, want %v", got, want)
	}
}

// Determinism and mutation checks run on the first CheckEach Msgs of each
// (Msg type, phase) in a run, and the run log counts them.
func TestRun_ChecksEachKindUpToCap(t *testing.T) {
	log := Run(repoContent(t), Config{Seed: 1, CheckEach: 2}, NewGreedy(0.1))
	if len(log.Violations) != 0 {
		t.Fatalf("violations: %+v", log.Violations[0])
	}
	total, msgs := 0, 0
	for key, n := range log.Checked {
		if n < 1 || n > 2 {
			t.Errorf("%s checked %d times, want 1..2", key, n)
		}
		total += n
	}
	for _, n := range log.MsgCounts {
		msgs += n
	}
	if !hasPrefix(log.Checked, "DiceActivated@") || !hasPrefix(log.Checked, "UnitDiceEffectsApplied@") {
		t.Errorf("Checked misses common Msgs: %v", log.Checked)
	}
	if total*4 > msgs {
		t.Errorf("%d checks for %d Msgs: not tiered", total, msgs)
	}
}

func TestReport_ListsCheckCoverage(t *testing.T) {
	c := repoContent(t)
	r := Aggregate([]RunLog{Run(c, Config{Seed: 1, CheckEach: 1}, NewGreedy(0.1))}, c)
	if r.Checks["DiceActivated"] < 1 {
		t.Errorf("Checks = %v, want DiceActivated counted", r.Checks)
	}
	if text := r.Text(nil, 0); !strings.Contains(text, "checks:") {
		t.Errorf("report text has no checks line:\n%s", text)
	}
}

func hasPrefix(m map[string]int, p string) bool {
	for k := range m {
		if strings.HasPrefix(k, p) {
			return true
		}
	}
	return false
}
