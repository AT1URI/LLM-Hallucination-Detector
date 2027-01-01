package engine

import "testing"

func TestGroundingLatencyRotary(t *testing.T) {
	r := NewGroundingLatencyRotary(2)
	r.Record(12)
	r.Record(18)
	r.Record(25)
	if r.Len() != 2 {
		t.Fatalf("expected len 2, got %d", r.Len())
	}
}

func TestGroundingLatencyRotary_ClampAverageAndClear(t *testing.T) {
	r := NewGroundingLatencyRotary(2)
	r.Record(-10)
	r.Record(20)
	if r.AverageMs() != 10.0 {
		t.Fatalf("expected average 10.0 with negative clamped to 0, got %v", r.AverageMs())
	}

	r.Record(40)
	if r.AverageMs() != 30.0 {
		t.Fatalf("expected average 30.0 after wrap, got %v", r.AverageMs())
	}

	r.Clear()
	if r.Len() != 0 || r.AverageMs() != 0.0 {
		t.Fatalf("expected empty rotary after Clear, got len=%d avg=%v", r.Len(), r.AverageMs())
	}
}
