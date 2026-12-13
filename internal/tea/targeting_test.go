package tea

import (
	"testing"

	"wulfaz/internal/core"
	"wulfaz/internal/entity"
)

// ===== AnyAliveUnits Tests =====

func TestAnyAliveUnits_AllDead(t *testing.T) {
	units := []entity.Unit{
		{
			ID: "dead1",
			Attributes: map[string]core.Attribute{
				"health": {Base: 0},
			},
		},
		{
			ID: "dead2",
			Attributes: map[string]core.Attribute{
				"health": {Base: 0},
			},
		},
	}

	result := AnyAliveUnits(units)

	if result {
		t.Error("AnyAliveUnits() = true, want false (all dead)")
	}
}

func TestAnyAliveUnits_SomeAlive(t *testing.T) {
	units := []entity.Unit{
		{
			ID: "dead",
			Attributes: map[string]core.Attribute{
				"health": {Base: 0},
			},
		},
		{
			ID: "alive",
			Attributes: map[string]core.Attribute{
				"health": {Base: 50},
			},
		},
	}

	result := AnyAliveUnits(units)

	if !result {
		t.Error("AnyAliveUnits() = false, want true (some alive)")
	}
}

func TestAnyAliveUnits_Empty(t *testing.T) {
	var units []entity.Unit
	result := AnyAliveUnits(units)

	if result {
		t.Error("AnyAliveUnits(empty) = true, want false")
	}
}

// ===== CanTargetUnit Tests (F-167) =====

func TestCanTargetUnit_DeadUnit(t *testing.T) {
	target := entity.Unit{
		ID: "dead",
		Attributes: map[string]core.Attribute{
			"health": {Base: 0},
		},
	}

	result := CanTargetUnit(target)

	if result {
		t.Error("CanTargetUnit(dead) = true, want false")
	}
}

func TestCanTargetUnit_AliveUnit(t *testing.T) {
	target := entity.Unit{
		ID: "alive",
		Attributes: map[string]core.Attribute{
			"health": {Base: 50},
		},
	}

	result := CanTargetUnit(target)

	if !result {
		t.Error("CanTargetUnit(alive unit) = false, want true")
	}
}

// ===== GetValidAlliedTargets Tests =====

func TestGetValidAlliedTargets_Basic(t *testing.T) {
	allies := []entity.Unit{
		{ID: "alive1", Attributes: map[string]core.Attribute{"health": {Base: 50}}},
		{ID: "dead", Attributes: map[string]core.Attribute{"health": {Base: 0}}},
		{ID: "alive2", Attributes: map[string]core.Attribute{"health": {Base: 30}}},
	}

	result := GetValidAlliedTargets(allies)

	if len(result) != 2 {
		t.Fatalf("expected 2 valid allies, got %d", len(result))
	}
}

// ===== SelectLowestHP Tests =====

func TestSelectLowestHP_Basic(t *testing.T) {
	units := []entity.Unit{
		{ID: "high", Attributes: map[string]core.Attribute{"health": {Base: 100}}},
		{ID: "low", Attributes: map[string]core.Attribute{"health": {Base: 20}}},
		{ID: "mid", Attributes: map[string]core.Attribute{"health": {Base: 50}}},
	}

	result := SelectLowestHP(units)

	if result != "low" {
		t.Errorf("SelectLowestHP() = %s, want low", result)
	}
}

func TestSelectLowestHP_TieUsesFirst(t *testing.T) {
	units := []entity.Unit{
		{ID: "first", Attributes: map[string]core.Attribute{"health": {Base: 30}}},
		{ID: "second", Attributes: map[string]core.Attribute{"health": {Base: 30}}},
	}

	result := SelectLowestHP(units)

	if result != "first" {
		t.Errorf("SelectLowestHP() = %s, want first (tie)", result)
	}
}

func TestSelectLowestHP_Empty(t *testing.T) {
	var units []entity.Unit
	result := SelectLowestHP(units)

	if result != "" {
		t.Errorf("SelectLowestHP(empty) = %s, want empty", result)
	}
}
