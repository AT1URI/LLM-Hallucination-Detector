package engine

import "sync"

// VerifierCircuitBreaker trips after consecutive claim verifier failures.
type VerifierCircuitBreaker struct {
	mu        sync.Mutex
	failures  int
	threshold int
	open      bool
}

func NewVerifierCircuitBreaker(threshold int) *VerifierCircuitBreaker {
	if threshold <= 0 {
		threshold = 3
	}
	return &VerifierCircuitBreaker{threshold: threshold}
}

func (b *VerifierCircuitBreaker) RecordFailure() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures++
	if b.failures >= b.threshold {
		b.open = true
	}
}

// RecordSuccess resets consecutive failure count when the breaker is closed.
func (b *VerifierCircuitBreaker) RecordSuccess() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.open {
		b.failures = 0
	}
}

// Reset closes the circuit breaker and clears failure counters.
func (b *VerifierCircuitBreaker) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures = 0
	b.open = false
}

func (b *VerifierCircuitBreaker) IsOpen() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.open
}
