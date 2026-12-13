// Package area converts between 평 (pyeong) and square meters.
package area

// SqmPerPyeong is the m² in one 평: 400/121 ≈ 3.305785 m²
// (1평 = 6자 × 6자, 1자 = 10/33 m).
const SqmPerPyeong = 400.0 / 121.0

// ToSqm converts 평 to m².
func ToSqm(pyeong float64) float64 { return pyeong * SqmPerPyeong }

// ToPyeong converts m² to 평.
func ToPyeong(sqm float64) float64 { return sqm / SqmPerPyeong }
