package area

import (
	"math"
	"testing"
)

func TestConvert(t *testing.T) {
	if got := ToPyeong(84); math.Abs(got-25.41) > 0.01 {
		t.Errorf("ToPyeong(84) = %.2f, want 25.41", got)
	}
	if got := ToSqm(ToPyeong(59.9)); math.Abs(got-59.9) > 1e-9 {
		t.Errorf("round trip = %v", got)
	}
}
