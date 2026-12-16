//go:build unix

package relink

import (
	"math/rand/v2"
	"slices"
	"sort"
	"strconv"
	"testing"
)

func linkerOrder(l []tkey) []uint32 {
	l = slices.Clone(l)
	sort.Slice(l, func(i, j int) bool { return l[i].key < l[j].key })
	sort.Slice(l, func(i, j int) bool {
		a, c := &l[i], &l[j]
		if a.cls == 0 {
			return true
		}
		if c.cls == 0 {
			return false
		}
		if a.cls != c.cls {
			return a.cls < c.cls
		}
		if a.cls == 1 {
			return a.str < c.str
		}
		if a.size != c.size {
			return a.size < c.size
		}
		return a.key < c.key
	})
	out := make([]uint32, len(l))
	for i := range l {
		out[i] = l[i].g
	}
	return out
}

func TestTypesAreOrderedAsTheLinkerSortsThem(t *testing.T) {
	rnd := rand.New(rand.NewPCG(3, 4))
	differs, ties := 0, 0
	for round := range 400 {
		names := 1 + rnd.IntN(3000)
		if round%4 == 0 {
			names = 1 << 30
		}
		n := 2 + rnd.IntN(2500)
		keys := rnd.Perm(4 * n)
		all := make([]tkey, n)
		for i := range all {
			all[i] = tkey{g: uint32(i + 1), cls: uint8(1 + rnd.IntN(3)), size: uint64(8 * rnd.IntN(40)), key: uint64(keys[i]) << 32}
			if all[i].cls == 1 {
				all[i].str = "*p.T" + strconv.Itoa(rnd.IntN(names))
			}
		}
		all[0].cls, all[0].str = 0, ""
		before := all[:1+rnd.IntN(n-1)]
		gone := rnd.IntN(4)
		var old []tkey
		for _, g := range linkerOrder(before) {
			if x := before[g-1]; x.cls == 0 || rnd.IntN(20) >= gone {
				old = append(old, x)
			}
		}
		fresh := slices.Clone(all[len(before):])
		rnd.Shuffle(len(fresh), func(i, j int) { fresh[i], fresh[j] = fresh[j], fresh[i] })
		want := linkerOrder(slices.Concat(old, fresh))
		if got := orderTypes(slices.Clone(old), fresh); !slices.Equal(got, want) {
			t.Fatalf("round %d: %d old and %d new types come out in another order", round, len(old), len(fresh))
		}
		seen := map[string]bool{}
		for _, x := range slices.Concat(old, fresh) {
			if x.cls == 1 && seen[x.str] {
				ties++
				break
			}
			seen[x.str] = true
		}
		stable := slices.Concat(old, fresh)
		slices.SortStableFunc(stable, func(a, b tkey) int { return int(int64(a.key>>32) - int64(b.key>>32)) })
		slices.SortStableFunc(stable, func(a, b tkey) int {
			if a.before(&b) {
				return -1
			}
			if b.before(&a) {
				return 1
			}
			return 0
		})
		for i, x := range stable {
			if x.g != want[i] {
				differs++
				break
			}
		}
	}
	if ties < 100 || differs < 20 {
		t.Fatalf("%d rounds with equal strings, %d in which a stable sort would be wrong: this shows nothing", ties, differs)
	}
}
