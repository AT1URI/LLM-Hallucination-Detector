package engine

import "testing"

func TestVerifierCircuitBreaker(t *testing.T) {
	b := NewVerifierCircuitBreaker(2)
	b.RecordFailure()
	b.RecordFailure()
	if !b.IsOpen() {
		t.Fatal("expected circuit breaker to open")
	}
}

func TestVerifierCircuitBreaker_DefaultSuccessAndReset(t *testing.T) {
	b := NewVerifierCircuitBreaker(0)
	if b.threshold != 3 {
		t.Fatalf("expected default threshold 3, got %d", b.threshold)
	}

	b.RecordFailure()
	b.RecordFailure()
	b.RecordSuccess()
	b.RecordFailure()
	if b.IsOpen() {
		t.Fatal("expected RecordSuccess to clear consecutive failures")
	}

	b.RecordFailure()
	b.RecordFailure()
	if !b.IsOpen() {
		t.Fatal("expected circuit breaker to open after 3 consecutive failures")
	}

	b.Reset()
	if b.IsOpen() {
		t.Fatal("expected circuit breaker closed after Reset")
	}
}
