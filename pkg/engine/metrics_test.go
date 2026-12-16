package engine

import (
	"math"
	"testing"
	"time"
)

func TestVerificationMetrics(t *testing.T) {
	m := VerificationMetrics{
		TotalClaims:    10,
		VerifiedClaims: 8,
		Hallucinations: 2,
		ExecutionTime:  150 * time.Millisecond,
	}

	if math.Abs(m.HallucinationRate()-0.2) > 1e-6 {
		t.Fatalf("expected hallucination rate 0.2, got %f", m.HallucinationRate())
	}

	if math.Abs(m.VerificationSuccessRate()-0.8) > 1e-6 {
		t.Fatalf("expected verification success rate 0.8, got %f", m.VerificationSuccessRate())
	}

	// Zero claims edge case
	zeroM := VerificationMetrics{}
	if zeroM.HallucinationRate() != 0.0 {
		t.Fatal("expected 0.0 for zero claims hallucination rate")
	}
	if zeroM.VerificationSuccessRate() != 0.0 {
		t.Fatal("expected 0.0 for zero claims success rate")
	}
}

func TestVerificationMetrics_BoundsAndAvgLatency(t *testing.T) {
	// Negative totals/counts and overflowed counts clamp safely to [0.0, 1.0]
	skewed := VerificationMetrics{
		TotalClaims:    -5,
		VerifiedClaims: 3,
		Hallucinations: -2,
		ExecutionTime:  100 * time.Millisecond,
	}
	if skewed.HallucinationRate() != 0.0 || skewed.VerificationSuccessRate() != 0.0 {
		t.Fatalf("expected 0.0 rates for negative TotalClaims, got %f / %f",
			skewed.HallucinationRate(), skewed.VerificationSuccessRate())
	}
	if skewed.AvgLatencyPerClaim() != 0 {
		t.Fatalf("expected 0 AvgLatencyPerClaim for negative TotalClaims, got %v", skewed.AvgLatencyPerClaim())
	}

	overflow := VerificationMetrics{
		TotalClaims:    4,
		VerifiedClaims: 10,
		Hallucinations: -1,
		ExecutionTime:  100 * time.Millisecond,
	}
	if overflow.VerificationSuccessRate() != 1.0 {
		t.Fatalf("expected clamped 1.0 success rate, got %f", overflow.VerificationSuccessRate())
	}
	if overflow.HallucinationRate() != 0.0 {
		t.Fatalf("expected clamped 0.0 hallucination rate, got %f", overflow.HallucinationRate())
	}
	if got := overflow.AvgLatencyPerClaim(); got != 25*time.Millisecond {
		t.Fatalf("expected 25ms AvgLatencyPerClaim, got %v", got)
	}
}
