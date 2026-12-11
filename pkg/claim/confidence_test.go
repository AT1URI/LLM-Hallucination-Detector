package claim

import (
	"math"
	"testing"
)

func TestClassifyConfidence(t *testing.T) {
	if ClassifyConfidence(0.95) != TierHigh {
		t.Fatal("expected 0.95 to be TierHigh")
	}
	if ClassifyConfidence(0.85) != TierHigh {
		t.Fatal("expected 0.85 boundary to be TierHigh")
	}
	if ClassifyConfidence(0.60) != TierMedium {
		t.Fatal("expected 0.60 to be TierMedium")
	}
	if ClassifyConfidence(0.50) != TierMedium {
		t.Fatal("expected 0.50 boundary to be TierMedium")
	}
	if ClassifyConfidence(0.30) != TierLow {
		t.Fatal("expected 0.30 to be TierLow")
	}
	if ClassifyConfidence(0.0) != TierLow {
		t.Fatal("expected 0.0 boundary to be TierLow")
	}
	if ClassifyConfidence(1.0) != TierHigh {
		t.Fatal("expected 1.0 boundary to be TierHigh")
	}
	if ClassifyConfidence(-0.1) != TierInvalid {
		t.Fatal("expected negative score to be TierInvalid")
	}
	if ClassifyConfidence(1.2) != TierInvalid {
		t.Fatal("expected score > 1.0 to be TierInvalid")
	}
	if ClassifyConfidence(math.NaN()) != TierInvalid {
		t.Fatal("expected NaN score to be TierInvalid")
	}
	if ClassifyConfidence(math.Inf(1)) != TierInvalid || ClassifyConfidence(math.Inf(-1)) != TierInvalid {
		t.Fatal("expected infinite scores to be TierInvalid")
	}
}

func TestIsTrustworthy(t *testing.T) {
	if !IsTrustworthy(0.90) {
		t.Fatal("expected 0.90 to be trustworthy")
	}
	if IsTrustworthy(0.80) {
		t.Fatal("expected 0.80 not to be trustworthy")
	}
	if IsTrustworthy(math.NaN()) {
		t.Fatal("expected NaN not to be trustworthy")
	}
}
