package engine

import "time"

// VerificationMetrics captures latency and outcome statistics for verification runs.
type VerificationMetrics struct {
	TotalClaims      int           `json:"total_claims"`
	VerifiedClaims   int           `json:"verified_claims"`
	Hallucinations   int           `json:"hallucinations"`
	ExecutionTime    time.Duration `json:"execution_time"`
}

// safeRatio computes numerator/denominator clamped to [0.0, 1.0].
func safeRatio(numerator, denominator int) float64 {
	if denominator <= 0 || numerator <= 0 {
		return 0.0
	}
	if numerator >= denominator {
		return 1.0
	}
	return float64(numerator) / float64(denominator)
}

// HallucinationRate computes the ratio of unsupported claims to total evaluated claims.
func (m VerificationMetrics) HallucinationRate() float64 {
	return safeRatio(m.Hallucinations, m.TotalClaims)
}

// VerificationSuccessRate computes the ratio of verified true claims.
func (m VerificationMetrics) VerificationSuccessRate() float64 {
	return safeRatio(m.VerifiedClaims, m.TotalClaims)
}

// AvgLatencyPerClaim returns the mean verification duration per claim, or 0 for invalid inputs.
func (m VerificationMetrics) AvgLatencyPerClaim() time.Duration {
	if m.TotalClaims <= 0 || m.ExecutionTime <= 0 {
		return 0
	}
	return m.ExecutionTime / time.Duration(m.TotalClaims)
}
