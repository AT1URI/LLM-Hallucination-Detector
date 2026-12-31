package engine

import (
	"errors"
	"testing"
	"time"
)

func TestVerifierPoolCircuitBreaker(t *testing.T) {
	cb := NewVerifierPoolCircuitBreaker(2, 5*time.Second)
	fail := func() error { return errors.New("pool timeout") }
	_ = cb.Call(fail)
	_ = cb.Call(fail)
	if err := cb.Call(func() error { return nil }); err != ErrVerifierCircuitOpen {
		t.Fatalf("expected ErrVerifierCircuitOpen, got %v", err)
	}
}

func TestVerifierPoolCircuitBreaker_DefaultsNilFnAndReset(t *testing.T) {
	cb := NewVerifierPoolCircuitBreaker(0, 0)
	if cb.threshold != 3 || cb.cooldown != 5*time.Second {
		t.Fatalf("expected defaults (3, 5s), got (%d, %v)", cb.threshold, cb.cooldown)
	}

	if err := cb.Call(nil); !errors.Is(err, ErrNilVerifierCall) {
		t.Fatalf("expected ErrNilVerifierCall, got %v", err)
	}
	_ = cb.Call(nil)
	_ = cb.Call(nil)
	if err := cb.Call(func() error { return nil }); !errors.Is(err, ErrVerifierCircuitOpen) {
		t.Fatalf("expected ErrVerifierCircuitOpen after 3 nil calls, got %v", err)
	}

	cb.Reset()
	if err := cb.Call(func() error { return nil }); err != nil {
		t.Fatalf("expected nil error after Reset, got %v", err)
	}
}
