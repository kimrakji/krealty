// Package yield computes rental yield for Korean real estate (매매가, 보증금, 월세).
package yield

import "errors"

var (
	// ErrDepositTooLarge is returned when the deposit is at least the price.
	ErrDepositTooLarge = errors.New("yield: deposit must be less than price")
	// ErrNegative is returned for a negative input.
	ErrNegative = errors.New("yield: amounts must not be negative")
	// ErrTarget is returned for a target yield of zero or less.
	ErrTarget = errors.New("yield: target yield must be greater than 0")
)

// Yield returns the annual yield in percent:
// monthlyRent*12 / (price - deposit) * 100.
func Yield(price, deposit, monthlyRent int64) (float64, error) {
	if price < 0 || deposit < 0 || monthlyRent < 0 {
		return 0, ErrNegative
	}
	if deposit >= price {
		return 0, ErrDepositTooLarge
	}
	return float64(monthlyRent) * 12 / float64(price-deposit) * 100, nil
}

// PriceFor is the reverse: the price that gives targetPercent for the
// given deposit and monthly rent. price = rent*12 / (target/100) + deposit.
func PriceFor(targetPercent float64, deposit, monthlyRent int64) (int64, error) {
	if deposit < 0 || monthlyRent < 0 {
		return 0, ErrNegative
	}
	if targetPercent <= 0 {
		return 0, ErrTarget
	}
	return int64(float64(monthlyRent)*12/(targetPercent/100)) + deposit, nil
}
