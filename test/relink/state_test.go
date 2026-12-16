//go:build unix

package relink

import (
	"math/bits"
	"math/rand/v2"
	"testing"
)

func makeSet(members []uint32, n uint32) set {
	s := set{w: make([]uint64, n/64+1)}
	for _, m := range members {
		s.w[m/64] |= 1 << (m % 64)
	}
	s.r = make([]uint32, len(s.w))
	c := uint32(0)
	for i, w := range s.w {
		s.r[i] = c
		c += uint32(bits.OnesCount64(w))
	}
	return s
}

func TestSetFindsPositionsAndMembers(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, share := range []int{1, 3, 200} {
		var members []uint32
		const n = 5000
		in := map[uint32]bool{}
		for i := uint32(0); i < n; i++ {
			if r.IntN(share) == 0 || i == n-1 {
				members = append(members, i)
				in[i] = true
			}
		}
		s := makeSet(members, n)
		for p, m := range members {
			if s.rank(m) != uint32(p) || s.at(uint32(p)) != m {
				t.Fatalf("member %d at position %d: rank %d, at %d", m, p, s.rank(m), s.at(uint32(p)))
			}
		}
		for i := uint32(0); i < n+1000; i++ {
			if s.has(i) != in[i] {
				t.Fatalf("has(%d) = %v", i, s.has(i))
			}
		}
	}
}

func TestTableComparesTheWholeKey(t *testing.T) {
	keys := []uint64{1, 1 << 47, 1<<47 | 1, 1 << 63, 1<<63 | 1, 1<<62 | 7, 1<<62 | 7 | 1<<40, ^uint64(0)}
	tab := table{at: make([]uint32, 5)}
	for b := uint64(0); b < 4; b++ {
		for i, k := range keys {
			if k>>62 == b {
				tab.lo, tab.hi, tab.v = append(tab.lo, uint32(k)), append(tab.hi, uint16(k>>32)), append(tab.v, uint32(i+1))
			}
		}
		tab.at[b+1] = uint32(len(tab.lo))
	}
	for i, k := range keys {
		if got := tab.get(k); got != uint32(i+1) {
			t.Errorf("key %#x: got %d, want %d", k, got, i+1)
		}
		if got := tab.get(k ^ 1<<20); got != 0 {
			t.Errorf("key %#x with another bit: got %d", k, got)
		}
	}
	if got := (&table{}).get(5); got != 0 {
		t.Errorf("empty table: got %d", got)
	}
}

func TestRelocationsUnpack(t *testing.T) {
	r := &relinker{state: &state{relkind: []uint32{7<<16 | 4<<8, 26<<16 | 4<<8 | 1}, relx: []wideRel{{relRec{off: 1 << 25, sym: 9, add: -70000, typ: 7, siz: 4}, 3}}}}
	r.R_METHODOFF = 26
	minus3 := uint64(uint16(65533))
	for _, c := range []struct {
		in   uint64
		want relRec
		sig  uint32
	}{
		{5 | 0<<22 | 77<<28 | minus3<<48, relRec{off: 77, sym: 5, add: -3, typ: 7, siz: 4}, 0},
		{1<<22 - 1 | 1<<22 | (1<<20-1)<<28 | 12<<48, relRec{off: 1<<20 - 1, sym: 1<<22 - 1, typ: 26, siz: 4, flag: 1}, 12},
		{9 | 63<<22 | 0<<28, relRec{off: 1 << 25, sym: 9, add: -70000, typ: 7, siz: 4}, 3},
	} {
		if got, sig := r.rel(c.in); got != c.want || sig != c.sig {
			t.Errorf("%#x: got %+v %d, want %+v %d", c.in, got, sig, c.want, c.sig)
		}
	}
}
