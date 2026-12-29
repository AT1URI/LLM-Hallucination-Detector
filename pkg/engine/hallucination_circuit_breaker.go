package engine

import (
	"errors"
	"math"
	"sync"
)

// HallucinationCircuitBreaker trips when consecutive hallucination scores exceed threshold.
type HallucinationCircuitBreaker struct {
	mu      sync.Mutex
	maxFail int
	fails   int
	open    bool
}

var (
	ErrHallucinationCircuitOpen = errors.New("hallucination circuit open")
	ErrInvalidCircuitScore      = errors.New("score and threshold must be finite numbers")
)

func NewHallucinationCircuitBreaker(maxFail int) *HallucinationCircuitBreaker {
	if maxFail <= 0 {
		maxFail = 3
	}
	return &HallucinationCircuitBreaker{maxFail: maxFail}
}

func (h *HallucinationCircuitBreaker) Check(score float64, threshold float64) error {
	if math.IsNaN(score) || math.IsInf(score, 0) || math.IsNaN(threshold) || math.IsInf(threshold, 0) {
		return ErrInvalidCircuitScore
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.open {
		return ErrHallucinationCircuitOpen
	}
	if score > threshold {
		h.fails++
		if h.fails >= h.maxFail {
			h.open = true
		}
		return errors.New("score above threshold")
	}
	h.fails = 0
	return nil
}

// IsOpen reports whether the circuit breaker is currently open.
func (h *HallucinationCircuitBreaker) IsOpen() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.open
}

// Reset closes the circuit breaker and clears consecutive failure counts.
func (h *HallucinationCircuitBreaker) Reset() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.fails = 0
	h.open = false
}
