package engine

import (
	"math"
	"testing"
)

func TestContradictionRateRotary(t *testing.T) {
	r := NewContradictionRateRotary(2)
	r.Record(0.1)
	r.Record(0.2)
	r.Record(0.4)
	if got := r.Avg(); got != 0.30000000000000004 {
		t.Fatalf("expected 0.3, got %v", got)
	}
}

func TestContradictionRateRotary_DefaultClampAndClear(t *testing.T) {
	r := NewContradictionRateRotary(0)
	if r.cap != 1 {
		t.Fatalf("expected default capacity 1, got %d", r.cap)
	}

	r.Record(math.NaN())
	if r.Avg() != 0 {
		t.Fatalf("expected NaN clamped to 0, got %v", r.Avg())
	}
	r.Record(2.5)
	if r.Avg() != 1.0 {
		t.Fatalf("expected >1 rate clamped to 1.0, got %v", r.Avg())
	}
	r.Clear()
	if r.Avg() != 0 {
		t.Fatalf("expected 0 after Clear, got %v", r.Avg())
	}
}
