package yield

import (
	"math"
	"testing"
)

func TestYield(t *testing.T) {
	got, err := Yield(500_000_000, 50_000_000, 2_500_000)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got-6.6667) > 0.001 {
		t.Errorf("Yield = %.4f, want 6.67", got)
	}
}

func TestYieldErrors(t *testing.T) {
	if _, err := Yield(100, 100, 1); err != ErrDepositTooLarge {
		t.Errorf("deposit == price: got %v", err)
	}
	if _, err := Yield(100, 200, 1); err != ErrDepositTooLarge {
		t.Errorf("deposit > price: got %v", err)
	}
	if _, err := Yield(-1, 0, 1); err != ErrNegative {
		t.Errorf("negative price: got %v", err)
	}
}

func TestPriceFor(t *testing.T) {
	got, err := PriceFor(6, 50_000_000, 2_500_000)
	if err != nil {
		t.Fatal(err)
	}
	if got != 550_000_000 {
		t.Errorf("PriceFor(6%%) = %d, want 550000000", got)
	}
	y, _ := Yield(got, 50_000_000, 2_500_000)
	if math.Abs(y-6) > 1e-9 {
		t.Errorf("round trip yield = %v", y)
	}
}
