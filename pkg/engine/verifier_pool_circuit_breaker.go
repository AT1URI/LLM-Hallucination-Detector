package engine

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrVerifierCircuitOpen = errors.New("verifier pool circuit breaker open")
	ErrNilVerifierCall     = errors.New("verifier pool call function cannot be nil")
)

// VerifierPoolCircuitBreaker protects verification worker pool calls.
type VerifierPoolCircuitBreaker struct {
	mu        sync.Mutex
	threshold int
	cooldown  time.Duration
	failures  int
	openUntil time.Time
}

func NewVerifierPoolCircuitBreaker(threshold int, cooldown time.Duration) *VerifierPoolCircuitBreaker {
	if threshold <= 0 {
		threshold = 3
	}
	if cooldown <= 0 {
		cooldown = 5 * time.Second
	}
	return &VerifierPoolCircuitBreaker{threshold: threshold, cooldown: cooldown}
}

func (cb *VerifierPoolCircuitBreaker) Call(fn func() error) error {
	cb.mu.Lock()
	if time.Now().Before(cb.openUntil) {
		cb.mu.Unlock()
		return ErrVerifierCircuitOpen
	}
	cb.mu.Unlock()

	if fn == nil {
		cb.recordFailure()
		return ErrNilVerifierCall
	}

	if err := fn(); err != nil {
		cb.recordFailure()
		return err
	}

	cb.mu.Lock()
	cb.failures = 0
	cb.mu.Unlock()
	return nil
}

func (cb *VerifierPoolCircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures++
	if cb.failures >= cb.threshold {
		cb.openUntil = time.Now().Add(cb.cooldown)
		cb.failures = 0
	}
}

// Reset closes the circuit breaker and clears failure counters.
func (cb *VerifierPoolCircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failures = 0
	cb.openUntil = time.Time{}
}
