// Package stats holds the small-sample statistics gvbench reports: medians, a bootstrap interval for a ratio of medians,
// the Mann-Whitney U test, the Wilson interval and McNemar's test. It is pure: standard library only, no I/O.
package stats

import (
	"math"
	"math/rand/v2"
	"slices"
)

// Z95 is the two-sided 95% standard normal quantile.
const Z95 = 1.959963984540054

// Median returns the median of xs without reordering it; NaN for no values.
func Median(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	s := slices.Sorted(slices.Values(xs))
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// Min returns the smallest of xs; NaN for no values.
func Min(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	return slices.Min(xs)
}

// BootstrapRatioCI returns the percentile interval at the given level (0.95) for median(b)/median(a): both samples are
// resampled with replacement resamples times from a PCG seeded with seed, so the same input and seed give the same interval.
func BootstrapRatioCI(a, b []float64, resamples int, seed uint64, level float64) (lo, hi float64) {
	if len(a) == 0 || len(b) == 0 || resamples < 1 {
		return math.NaN(), math.NaN()
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	ra, rb := make([]float64, len(a)), make([]float64, len(b))
	ratios := make([]float64, 0, resamples)
	for range resamples {
		for i := range ra {
			ra[i] = a[rng.IntN(len(a))]
		}
		for i := range rb {
			rb[i] = b[rng.IntN(len(b))]
		}
		if r := Median(rb) / Median(ra); !math.IsNaN(r) {
			ratios = append(ratios, r)
		}
	}
	if len(ratios) == 0 {
		return math.NaN(), math.NaN()
	}
	slices.Sort(ratios)
	alpha := 1 - level
	n := float64(len(ratios))
	loIdx := int(math.Floor(alpha / 2 * n))
	hiIdx := min(len(ratios)-1, int(math.Ceil((1-alpha/2)*n))-1)
	return ratios[loIdx], ratios[hiIdx]
}

const exactMax = 25

// MannWhitneyP returns the two-sided p-value of the Mann-Whitney U test of a against b. It is exact when there are no
// ties and both samples have at most 25 values; otherwise it is the normal approximation with tie and continuity correction.
func MannWhitneyP(a, b []float64) float64 {
	m, n := len(a), len(b)
	if m == 0 || n == 0 {
		return math.NaN()
	}
	type obs struct {
		v     float64
		first bool
	}
	all := make([]obs, 0, m+n)
	for _, v := range a {
		all = append(all, obs{v, true})
	}
	for _, v := range b {
		all = append(all, obs{v, false})
	}
	slices.SortFunc(all, func(x, y obs) int {
		switch {
		case x.v < y.v:
			return -1
		case x.v > y.v:
			return 1
		}
		return 0
	})
	total := m + n
	var rankSum, tieTerm float64
	for i := 0; i < total; {
		j := i
		for j < total && all[j].v == all[i].v {
			j++
		}
		mid := float64(i+1+j) / 2
		for k := i; k < j; k++ {
			if all[k].first {
				rankSum += mid
			}
		}
		t := float64(j - i)
		tieTerm += t*t*t - t
		i = j
	}
	u := rankSum - float64(m*(m+1))/2
	if tieTerm == 0 && m <= exactMax && n <= exactMax {
		return exactP(int(math.Round(u)), m, n)
	}
	return normalP(u, m, n, tieTerm)
}

func normalP(u float64, m, n int, tieTerm float64) float64 {
	fm, fn, fN := float64(m), float64(n), float64(m+n)
	variance := fm * fn / 12 * ((fN + 1) - tieTerm/(fN*(fN-1)))
	if variance <= 0 {
		return 1
	}
	z := math.Max(math.Abs(u-fm*fn/2)-0.5, 0) / math.Sqrt(variance)
	return math.Min(1, math.Erfc(z/math.Sqrt2))
}

func exactP(u, m, n int) float64 {
	counts := uCounts(m, n)
	var total, lower, upper float64
	for k, c := range counts {
		total += c
		if k <= u {
			lower += c
		}
		if k >= u {
			upper += c
		}
	}
	return math.Min(1, 2*math.Min(lower, upper)/total)
}

func uCounts(m, n int) []float64 {
	size := m*n + 1
	poly := make([]float64, size)
	poly[0] = 1
	for i := 1; i <= m; i++ {
		for k := size - 1; k >= n+i; k-- {
			poly[k] -= poly[k-(n+i)]
		}
		for k := i; k < size; k++ {
			poly[k] += poly[k-i]
		}
	}
	return poly
}

// Wilson returns the Wilson score interval for k successes in n trials at the normal quantile z (Z95 for 95%).
func Wilson(k, n int, z float64) (lo, hi float64) {
	if n <= 0 {
		return 0, 1
	}
	fn := float64(n)
	p := float64(k) / fn
	den := 1 + z*z/fn
	center := (p + z*z/(2*fn)) / den
	half := z * math.Sqrt(p*(1-p)/fn+z*z/(4*fn*fn)) / den
	return math.Max(0, center-half), math.Min(1, center+half)
}

// McNemarResult is the outcome of McNemar's test on the discordant counts B and C.
type McNemarResult struct {
	B, C      int
	P         float64
	Exact     bool
	ChiSquare float64
}

// McNemar tests paired binary outcomes from their discordant counts: b pairs where only the first tool succeeded,
// c pairs where only the second did. It uses the exact binomial test when b+c < 25 and the continuity-corrected chi-square otherwise.
func McNemar(b, c int) McNemarResult {
	n := b + c
	res := McNemarResult{B: b, C: c, P: 1}
	if n == 0 {
		return res
	}
	if n < 25 {
		res.Exact = true
		coef, sum := 1.0, 0.0
		for k := 0; k <= min(b, c); k++ {
			sum += coef
			coef = coef * float64(n-k) / float64(k+1)
		}
		res.P = math.Min(1, 2*math.Ldexp(sum, -n))
		return res
	}
	d := math.Max(math.Abs(float64(b-c))-1, 0)
	res.ChiSquare = d * d / float64(n)
	res.P = math.Erfc(math.Sqrt(res.ChiSquare / 2))
	return res
}
