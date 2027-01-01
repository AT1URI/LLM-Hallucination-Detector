package engine

import "sync"

// GroundingLatencyRotary stores a bounded ring of grounding latency samples in ms.
type GroundingLatencyRotary struct {
	mu      sync.Mutex
	samples []int
	cap     int
}

// NewGroundingLatencyRotary creates a rotary buffer with positive capacity.
func NewGroundingLatencyRotary(capacity int) *GroundingLatencyRotary {
	if capacity <= 0 {
		capacity = 1
	}
	return &GroundingLatencyRotary{
		cap:     capacity,
		samples: make([]int, 0, capacity),
	}
}

// Record appends a sample, clamping negatives to 0 and shifting in-place when full.
func (r *GroundingLatencyRotary) Record(ms int) {
	if ms < 0 {
		ms = 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.samples) >= r.cap {
		copy(r.samples, r.samples[1:])
		r.samples[len(r.samples)-1] = ms
		return
	}
	r.samples = append(r.samples, ms)
}

// Len returns the current number of buffered samples.
func (r *GroundingLatencyRotary) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.samples)
}

// AverageMs returns the arithmetic mean of buffered samples in milliseconds.
func (r *GroundingLatencyRotary) AverageMs() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.samples) == 0 {
		return 0.0
	}
	sum := 0
	for _, s := range r.samples {
		sum += s
	}
	return float64(sum) / float64(len(r.samples))
}

// Clear drops all buffered samples.
func (r *GroundingLatencyRotary) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.samples = r.samples[:0]
}
