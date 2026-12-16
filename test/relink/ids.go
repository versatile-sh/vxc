//go:build unix

package relink

import (
	"bytes"
	"encoding/binary"
	"math/bits"
	"slices"
	"sort"
)

type extra struct {
	symRec
	num  uint32
	done bool
}

func (r *relinker) known(g uint32) bool { return g <= r.K || r.extra(g).num != 0 }

func (r *relinker) extra(g uint32) *extra { return r.x[g-r.K-1] }

func (r *relinker) sy(g uint32) *symRec {
	if g <= r.K {
		return &r.syms[g]
	}
	x := r.extra(g)
	if !x.done {
		r.read(x)
	}
	return &x.symRec
}

func (r *relinker) read(x *extra) {
	x.done = true
	k, li, decl, ok := 0, uint32(0), uint8(0), false
	if i, found := slices.BinarySearchFunc(r.homeList(), uint64(x.num), func(h [2]uint64, n uint64) int { return int(h[0]) - int(n) }); found {
		h := r.homeList()[i][1]
		k, li, decl, ok = int(h>>32&0xffff), uint32(h), uint8(h>>56), true
	} else {
		k, li = r.firstDef(x.num)
	}
	o := r.baseObj(k)
	s := o.sym(li)
	if !ok {
		decl = alignCode(s)
	}
	x.symRec = symRec{size: s.size(), li: li, obj: uint16(k), align: decl & 127, decl: decl, kind: uint8(r.kindmap[s.typ()]), flag: s.flag(), flag2: s.flag2()}
	if o.flg&2 != 0 || o.flg&4 != 0 {
		x.attr |= aAsm
	}
}

func (r *relinker) homeList() [][2]uint64 { return view[[2]uint64](r.toc["homes"]) }

func (r *relinker) firstDef(n uint32) (k int, li uint32) {
	switch {
	case n == 0 || n >= r.defEnd:
		fail("symbol number %d has no definition", n)
	case n < r.pkgEnd:
		k = sort.Search(len(r.objs), func(i int) bool { return r.objs[i].pkgStart > uint64(n) }) - 1
		return k, n - uint32(r.objs[k].pkgStart)
	}
	return r.entryAt(r.first.at(n - r.pkgEnd))
}

func (r *relinker) entryAt(e uint32) (k int, li uint32) {
	k = sort.Search(len(r.objs), func(i int) bool { return r.objs[i].entry > uint64(e) }) - 1
	return k, e - uint32(r.objs[k].entry) + uint32(r.objs[k].ndef)
}

func (r *relinker) id(n uint32) uint32 {
	switch {
	case n == 0:
		return 0
	case r.kept.has(n):
		return 1 + r.kept.rank(n)
	case r.cold.has(n):
		return 1 + r.K + r.cold.rank(n)
	}
	if g := r.late[n]; g != 0 {
		return g
	}
	g := r.add(extra{num: n})
	r.late[n] = g
	return g
}

func (r *relinker) num(g uint32) uint32 {
	if g <= r.K {
		return r.kept.at(g - 1)
	}
	return r.extra(g).num
}

func (r *relinker) add(x extra) uint32 {
	r.x = append(r.x, &x)
	r.mark = append(r.mark, 0)
	return r.K + uint32(len(r.x))
}

func (r *relinker) newSym() uint32 {
	return r.add(extra{symRec: symRec{li: own, obj: noObj, decl: 255}, done: true})
}

func (r *relinker) startIDs() {
	r.late = map[uint32]uint32{}
	r.mark = make([]uint8, r.K+1, r.K+r.C+1<<14)
	r.x = make([]*extra, 0, r.C+1<<12)
	xs := make([]extra, r.C)
	i := 0
	for w, b := range r.cold.w {
		for ; b != 0; b &= b - 1 {
			xs[i].num = uint32(w)*64 + uint32(bits.TrailingZeros64(b))
			r.x = append(r.x, &xs[i])
			i++
		}
	}
	r.mark = append(r.mark, make([]uint8, r.C)...)
}

func defKeyOf(num uint32) uint64 { return uint64(num)<<32 | 128<<24 }

func (r *relinker) defKey(g uint32) uint64 {
	n := r.num(g)
	if n == 0 {
		fail("a new symbol has no place in the old order")
	}
	return defKeyOf(n)
}

func (r *relinker) baseSyms(k int, o *obj) []uint32 {
	b := &r.objs[k]
	out := make([]uint32, o.nalldef()+o.nnr)
	for li := range o.ndef {
		out[li] = r.id(uint32(b.pkgStart) + uint32(li))
	}
	for li := o.ndef; li < len(out); li++ {
		out[li] = r.id(r.baseNum(k, o, li))
	}
	return out
}

func (r *relinker) baseNum(k int, o *obj, li int) uint32 {
	if li < o.nalldef() {
		if e := uint32(r.objs[k].entry) + uint32(li-o.ndef); r.first.has(e) {
			return r.pkgEnd + r.first.rank(e)
		}
	}
	n := uint32(0)
	switch {
	case li < o.ndef+o.nh64:
		n = r.h64.get(mix(o.hash64(li - o.ndef)))
	case li < o.ndef+o.nh64+o.nh:
		n = r.hash.get(binary.LittleEndian.Uint64(o.hash(li - o.ndef - o.nh64)))
	default:
		if o.name(uint32(li)) == "" && li >= o.nalldef() {
			return 0
		}
		if v := ver(o.sym(uint32(li)).abi()); v >= 0 {
			n = r.byname.get(nameHash(o.name(uint32(li)), v))
		}
	}
	if n == 0 {
		fail("symbol %d of object %d, %q, is not in the state", li, k, o.name(uint32(li)))
	}
	return n
}

type placeOf struct {
	k  int
	li uint32
}

func (r *relinker) copies(g uint32) []placeOf {
	n := r.num(g)
	if n == 0 || n >= r.defEnd {
		return nil
	}
	var out []placeOf
	first := placeOf{k: -1}
	if n >= r.pkgEnd {
		first.k, first.li = r.firstDef(n)
		out = append(out, first)
	}
	i, listed := slices.BinarySearch(r.dupsym, n)
	if listed {
		for _, e := range r.dups[r.dupat[i]:r.dupat[i+1]] {
			k, li := r.entryAt(e)
			out = append(out, placeOf{k, li})
		}
	}
	if listed || first.k < 0 || r.objs[first.k].flags&flagStd == 0 {
		return out
	}
	o := r.baseObj(first.k)
	h := int(first.li) - o.ndef - o.nh64
	if h >= o.nh {
		return out
	}
	for k := first.k; k < len(r.objs); k++ {
		q := r.baseObj(k)
		if h < 0 {
			want := o.hash64(int(first.li) - o.ndef)
			for i := range q.nh64 {
				if p := (placeOf{k, uint32(q.ndef + i)}); q.hash64(i) == want && p != first {
					out = append(out, p)
				}
			}
			continue
		}
		want := o.hash(h)
		for i := range q.nh {
			if p := (placeOf{k, uint32(q.ndef + q.nh64 + i)}); bytes.Equal(q.hash(i), want) && p != first {
				out = append(out, p)
			}
		}
	}
	return out
}

func (r *relinker) rel(x uint64) (relRec, uint32) {
	k := x >> 22 & 63
	if k == 63 {
		w := &r.relx[x>>28]
		return w.relRec, w.sig
	}
	kind := r.relkind[k]
	e := relRec{sym: uint32(x & (1<<22 - 1)), off: int32(x >> 28 & (1<<20 - 1)), add: int32(int16(x >> 48)), typ: uint16(kind >> 16), siz: uint8(kind >> 8), flag: uint8(kind)}
	switch uint32(e.typ) {
	case r.R_METHODOFF, r.R_USEIFACEMETHOD, r.R_USENAMEDMETHOD:
		sig := uint32(e.add)
		e.add = 0
		return e, sig
	}
	return e, 0
}

func (r *relinker) baseRels(g uint32, buf []relRec) []relRec {
	buf = buf[:0]
	if g > r.K {
		return buf
	}
	for _, x := range r.rels[r.syms[g].rel:r.syms[g+1].rel] {
		e, _ := r.rel(x)
		buf = append(buf, e)
	}
	return buf
}
