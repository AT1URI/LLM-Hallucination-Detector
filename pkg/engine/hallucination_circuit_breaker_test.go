package engine

import (
	"math"
	"testing"
)

func TestHallucinationCircuitBreaker(t *testing.T) {
	cb := NewHallucinationCircuitBreaker(2)
	_ = cb.Check(0.9, 0.5)
	_ = cb.Check(0.9, 0.5)
	if err := cb.Check(0.1, 0.5); err != ErrHallucinationCircuitOpen {
		t.Fatalf("expected circuit open, got %v", err)
	}
}

func TestHallucinationCircuitBreaker_DefaultsNaNAndReset(t *testing.T) {
	cb := NewHallucinationCircuitBreaker(0)
	if cb.maxFail != 3 {
		t.Fatalf("expected default maxFail 3, got %d", cb.maxFail)
	}

	if err := cb.Check(math.NaN(), 0.5); err != ErrInvalidCircuitScore {
		t.Fatalf("expected ErrInvalidCircuitScore for NaN score, got %v", err)
	}
	if err := cb.Check(0.2, math.Inf(1)); err != ErrInvalidCircuitScore {
		t.Fatalf("expected ErrInvalidCircuitScore for +Inf threshold, got %v", err)
	}

	for i := 0; i < 3; i++ {
		_ = cb.Check(0.9, 0.5)
	}
	if !cb.IsOpen() {
		t.Fatalf("expected circuit to be open after 3 failures")
	}

	cb.Reset()
	if cb.IsOpen() {
		t.Fatalf("expected circuit to be closed after Reset")
	}
	if err := cb.Check(0.1, 0.5); err != nil {
		t.Fatalf("expected nil error after Reset, got %v", err)
	}
}
