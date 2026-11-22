//go:build !purego

package scan

import (
	"math/rand/v2"
	"testing"
)

func TestEqMasksSSE2(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	for range 200 {
		src := randomSource(r, 64*r.IntN(5))
		c := []byte("a\n\x00\xff")[r.IntN(4)]
		got := make([]uint64, len(src)/64)
		eqMasksSSE2(src, c, got)
		for b, m := range got {
			var want uint64
			for i, x := range src[b*64 : b*64+64] {
				if x == c {
					want |= 1 << i
				}
			}
			if m != want {
				t.Fatalf("block %d of %q, %q: %x, want %x", b, src, c, m, want)
			}
		}
	}
}
