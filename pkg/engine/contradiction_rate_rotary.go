package engine

import (
	"math"
	"sync"
)

// ContradictionRateRotary tracks bounded contradiction rate samples.
type ContradictionRateRotary struct {
	mu      sync.Mutex
	samples []float64
	cap     int
}

func NewContradictionRateRotary(capacity int) *ContradictionRateRotary {
	if capacity <= 0 {
		capacity = 1
	}
	return &ContradictionRateRotary{
		cap:     capacity,
		samples: make([]float64, 0, capacity),
	}
}

func (r *ContradictionRateRotary) Record(rate float64) {
	if math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 {
		rate = 0
	} else if rate > 1 {
		rate = 1
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.samples) >= r.cap {
		copy(r.samples, r.samples[1:])
		r.samples[len(r.samples)-1] = rate
		return
	}
	r.samples = append(r.samples, rate)
}

func (r *ContradictionRateRotary) Avg() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.samples) == 0 {
		return 0
	}
	var sum float64
	for _, s := range r.samples {
		sum += s
	}
	return sum / float64(len(r.samples))
}

func (r *ContradictionRateRotary) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.samples = r.samples[:0]
}
