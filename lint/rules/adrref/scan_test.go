package adrref

import (
	"math/rand/v2"
	"testing"
)

func TestHasADRMatchesTheByteLoopWhereAnIdCanFollow(t *testing.T) {
	naive := func(s []byte) bool {
		for i := 0; i+2 < len(s); i++ {
			if s[i]|0x20 == 'a' && s[i+1]|0x20 == 'd' && s[i+2]|0x20 == 'r' && pattern().Match(s[i:]) {
				return true
			}
		}
		return false
	}
	alphabet := []byte("aAdDrR x_\n")
	r := rand.New(rand.NewPCG(1, 2))
	for range 100000 {
		s := make([]byte, r.IntN(9))
		for i := range s {
			s[i] = alphabet[r.IntN(len(alphabet))]
		}
		if got, want := hasADR(s), naive(s); got != want || hasADR(string(s)) != want {
			t.Fatalf("hasADR(%q) = %v, want %v", s, got, want)
		}
	}
}
