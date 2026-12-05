package renderer

import (
	"math"
	"testing"
	"time"

	"wulfaz/internal/entity"
	"wulfaz/internal/model"
)

const ms = int64(time.Millisecond)

func tweenCombat(round int, locked bool) model.CombatModel {
	return model.CombatModel{
		Round:       round,
		PlayerUnits: []entity.Unit{{ID: "p1"}},
		EnemyUnits:  []entity.Unit{{ID: "e1"}},
		RolledDice: map[string][]entity.RolledDie{
			"p1": {{Locked: locked}},
			"e1": {{Locked: false}},
		},
	}
}

func assertOut(t *testing.T, out map[string]float32, want float32, label string) {
	t.Helper()
	got, ok := out["p1"]
	if !ok {
		t.Fatalf("%s: p1 missing from out map", label)
	}
	if math.Abs(float64(got-want)) > 1e-3 {
		t.Errorf("%s: out[p1] = %v, want %v", label, got, want)
	}
}

func TestDiceTweenFreshUnlockedRollsOut(t *testing.T) {
	tw := NewDiceTweener()
	c := tweenCombat(1, false)
	for _, tc := range []struct {
		now  int64
		want float32
	}{{0, 0}, {75 * ms, 0.875}, {150 * ms, 1}, {1000 * ms, 1}} {
		out := tw.Frame(1, c, tc.now)
		assertOut(t, out, tc.want, "t="+time.Duration(tc.now).String())
		if _, ok := out["e1"]; ok {
			t.Errorf("enemy e1 present in out map")
		}
	}
}

func TestDiceTweenFreshLockedStaysIn(t *testing.T) {
	tw := NewDiceTweener()
	assertOut(t, tw.Frame(1, tweenCombat(1, true), 0), 0, "t=0")
	assertOut(t, tw.Frame(1, tweenCombat(1, true), 500*ms), 0, "t=500ms")
}

func TestDiceTweenLockSlidesIn(t *testing.T) {
	tw := NewDiceTweener()
	tw.Frame(1, tweenCombat(1, false), 0)
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 200*ms), 1, "settled")
	assertOut(t, tw.Frame(1, tweenCombat(1, true), 1000*ms), 1, "lock start")
	assertOut(t, tw.Frame(1, tweenCombat(1, true), 1040*ms), 0.125, "lock mid")
	assertOut(t, tw.Frame(1, tweenCombat(1, true), 1080*ms), 0, "lock end")
}

func TestDiceTweenUnlockSlidesOut(t *testing.T) {
	tw := NewDiceTweener()
	tw.Frame(1, tweenCombat(1, true), 0)
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 1000*ms), 0, "unlock start")
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 1040*ms), 0.875, "unlock mid")
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 1080*ms), 1, "unlock end")
}

func TestDiceTweenReversalMidTween(t *testing.T) {
	tw := NewDiceTweener()
	tw.Frame(1, tweenCombat(1, false), 0)
	tw.Frame(1, tweenCombat(1, false), 200*ms)
	tw.Frame(1, tweenCombat(1, true), 1000*ms)
	assertOut(t, tw.Frame(1, tweenCombat(1, true), 1040*ms), 0.125, "lock mid")
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 1040*ms), 0.125, "reverse no snap")
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 1080*ms), 0.890625, "reverse mid")
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 1120*ms), 1, "reverse end")
}

func TestDiceTweenNewRoundRollsOutAgain(t *testing.T) {
	tw := NewDiceTweener()
	tw.Frame(1, tweenCombat(1, false), 0)
	tw.Frame(1, tweenCombat(1, false), 200*ms)
	tw.Frame(1, tweenCombat(1, true), 1000*ms)
	assertOut(t, tw.Frame(1, tweenCombat(1, true), 1200*ms), 0, "locked settled")
	assertOut(t, tw.Frame(1, tweenCombat(2, false), 2000*ms), 0, "round 2 start")
	assertOut(t, tw.Frame(1, tweenCombat(2, false), 2080*ms), 0.8984, "round 2 at 80ms")
	assertOut(t, tw.Frame(1, tweenCombat(2, false), 2150*ms), 1, "round 2 end")
}

// All-blank rounds skip locking, so dice can still be out when the round changes.
func TestDiceTweenNewRoundFromOutDoesNotSnapIn(t *testing.T) {
	tw := NewDiceTweener()
	tw.Frame(1, tweenCombat(1, false), 0)
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 200*ms), 1, "round 1 settled out")
	assertOut(t, tw.Frame(1, tweenCombat(2, false), 1000*ms), 1, "round 2 start")
}

func TestDiceTweenNewFightResets(t *testing.T) {
	tw := NewDiceTweener()
	tw.Frame(1, tweenCombat(1, false), 0)
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 200*ms), 1, "fight 1 settled")
	assertOut(t, tw.Frame(2, tweenCombat(1, false), 1000*ms), 0, "fight 2 start")
}

func TestDiceTweenSettledSurvivesClockStepBack(t *testing.T) {
	tw := NewDiceTweener()
	tw.Frame(1, tweenCombat(1, false), 10_000*ms)
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 10_200*ms), 1, "settled out")
	assertOut(t, tw.Frame(1, tweenCombat(1, false), 8_000*ms), 1, "clock stepped back")
}

func TestDieRestY(t *testing.T) {
	for _, tc := range []struct{ out, want float32 }{{0, 144}, {1, 88}, {0.5, 116}} {
		if got := dieRestY(100, 112, tc.out); got != tc.want {
			t.Errorf("dieRestY(100, 112, %v) = %v, want %v", tc.out, got, tc.want)
		}
	}
}

func TestDiceTweenDropsUnitsWithoutDice(t *testing.T) {
	tw := NewDiceTweener()
	tw.Frame(1, tweenCombat(1, false), 0)
	tw.Frame(1, tweenCombat(1, false), 200*ms)
	c := tweenCombat(1, false)
	c.RolledDice = map[string][]entity.RolledDie{}
	if _, ok := tw.Frame(1, c, 300*ms)["p1"]; ok {
		t.Errorf("p1 present after its dice were removed")
	}
}
