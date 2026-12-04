package nan

import "math"

func cmp(x float64) []bool {
	n := math.NaN()
	return []bool{x == math.NaN(), math.NaN() != x, x < math.NaN(), x == n, math.NaN() == math.NaN()}
}

func phi(x float64, c bool) bool {
	n := math.NaN()
	if c {
		n = math.NaN()
	}
	return x == n
}

func gen[F ~float64](x F) bool { return float64(x) == math.NaN() }

func closure() func(float64) bool {
	return func(x float64) bool { return x >= math.NaN() }
}

func fine(x float64) bool { return math.IsNaN(x) }
