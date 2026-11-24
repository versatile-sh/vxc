// Package grow reallocates a slice to an exact capacity, so a buffer that fills can grow by half instead of append's 1.25x.
package grow

// To returns s with capacity for at least n elements, copying them when it has to reallocate.
func To[T any](s []T, n int) []T {
	if cap(s) >= n {
		return s
	}
	t := make([]T, len(s), n)
	copy(t, s)
	return t
}

// Next returns the capacity a full buffer of capacity c moves to: one and a half times c, and at least 64.
func Next(c int) int { return max(c+c/2, 64) }

// Projected returns the capacity a full buffer of capacity c moves to when done of total units of input filled it: the
// whole input at the density seen so far plus an eighth, capped at limit, and at least Next(c).
func Projected(c, done, total, limit int) int {
	n := Next(c)
	if done > 0 && done < total {
		p := c * total / done
		n = max(n, min(p+p/8, limit))
	}
	return n
}

// Extra returns s with room for at least extra more elements, growing its capacity by half when it has to reallocate.
func Extra[T any](s []T, extra int) []T {
	if len(s)+extra <= cap(s) {
		return s
	}
	return To(s, max(len(s)+extra, Next(cap(s))))
}
