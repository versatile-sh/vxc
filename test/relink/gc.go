//go:build unix

package relink

import "encoding/binary"

type gcw struct {
	out []byte
	idx int64
	b   [127]byte
	nb  int
}

func (w *gcw) flush() {
	if w.nb == 0 {
		return
	}
	w.out = append(w.out, byte(w.nb))
	var x uint8
	for i := 0; i < w.nb; i++ {
		x |= w.b[i] << uint(i%8)
		if (i+1)%8 == 0 {
			w.out = append(w.out, x)
			x = 0
		}
	}
	if w.nb%8 != 0 {
		w.out = append(w.out, x)
	}
	w.nb = 0
}

func (w *gcw) lit(x byte) {
	if w.nb == len(w.b) {
		w.flush()
	}
	w.b[w.nb] = x
	w.nb++
	w.idx++
}

func (w *gcw) zero(to int64) {
	n := to - w.idx
	if n < 0 {
		fail("pointer program goes backwards")
	}
	if n < 32 {
		for range n {
			w.lit(0)
		}
		return
	}
	w.lit(0)
	w.flush()
	w.repeat(1, n-1)
}

func (w *gcw) repeat(n, c int64) {
	if n == 0 || c == 0 {
		return
	}
	w.flush()
	if n < 128 {
		w.out = append(w.out, 0x80|byte(n))
	} else {
		w.out = append(w.out, 0x80)
		w.out = binary.AppendUvarint(w.out, uint64(n))
	}
	w.out = binary.AppendUvarint(w.out, uint64(c))
	w.idx += n * c
}

func (r *relinker) gcOps(t uint32) []uint32 {
	if ops, ok := r.gc[t]; ok {
		return ops
	}
	var out []uint32
	r.gcType(t, 0, &out)
	r.gc[t] = out
	return out
}

func (r *relinker) gcType(t uint32, off int64, out *[]uint32) {
	d := r.dataOf(t)
	pd := int64(binary.LittleEndian.Uint64(d[8:]))
	if pd == 0 {
		fail("variable without pointers among those with pointers")
	}
	word := func(o uint32) int64 { return int64(binary.LittleEndian.Uint64(d[o:])) }
	switch d[23] & 31 {
	default:
		if d[20]&16 != 0 {
			fail("pointer mask of %s is made at run time", r.nameOf(t))
		}
		m := r.dataOf(r.relAt(t, 32))
		for i := int64(0); i < pd/8; i++ {
			if m[i/8]>>uint(i%8)&1 != 0 {
				*out = append(*out, 1, uint32(off/8+i))
			}
		}
	case 17:
		e := r.relAt(t, 48)
		n := word(64)
		r.gcType(e, off, out)
		if n > 1 {
			es := int64(binary.LittleEndian.Uint64(r.dataOf(e)))
			*out = append(*out, 2, uint32((off+es)/8), 3, uint32(es/8), uint32(n-1))
		}
	case 25:
		n := word(64)
		p := int32(48 + 32)
		if d[20]&1 != 0 {
			p += 16
		}
		for i := int32(0); i < int32(n); i++ {
			f := r.relAt(t, p+24*i+8)
			if binary.LittleEndian.Uint64(r.dataOf(f)[8:]) == 0 {
				continue
			}
			r.gcType(f, off+word(uint32(p+24*i+16)), out)
		}
	}
}

func (r *relinker) gcmask(name string, k uint32, at int, ends ...uint32) {
	old, now := r.base1(k), r.list[k]
	gt := r.gotypes[at : at+len(old)]
	typ := func(g uint32, i int) uint32 {
		if r.mark[g]&mFresh != 0 {
			return r.fr[g].gt
		}
		return 0
	}
	same := len(old) == len(now)
	for i := 0; same && i < len(old); i++ {
		g := now[i]
		if old[i] != g && r.mark[g]&mFresh == 0 {
			same = false
		}
		if r.mark[g]&mFresh != 0 {
			f := r.fr[g]
			same = r.known(old[i]) && r.oldSize(old[i]) == r.sy(g).size && gt[i] == typ(g, i) && r.mark[gt[i]]&mFresh == 0 && r.alignOf(f.old) == r.symalign(r.sy(g))
		}
	}
	if same {
		return
	}
	byG := make(map[uint32]uint32, len(old))
	for i, g := range old {
		byG[g] = gt[i]
	}
	var w gcw
	o := uint64(0)
	for _, g := range now {
		s := r.sy(g)
		o = rnd(o, r.symalign(s))
		t := byG[g]
		if r.mark[g]&mFresh != 0 {
			t = r.fr[g].gt
		}
		if t == 0 {
			fail("variable %s has no type", r.nameOf(g))
		}
		b := int64(o / 8)
		ops := r.gcOps(t)
		for i := 0; i < len(ops); {
			switch ops[i] {
			case 1:
				w.zero(b + int64(ops[i+1]))
				w.lit(1)
				i += 2
			case 2:
				w.zero(b + int64(ops[i+1]))
				i += 2
			case 3:
				w.repeat(int64(ops[i+1]), int64(ops[i+2]))
				i += 3
			}
		}
		o += uint64(s.size)
	}
	for _, k := range ends {
		for _, g := range r.list[k] {
			s := r.sy(g)
			o = rnd(o, r.symalign(s))
			o += uint64(s.size)
		}
	}
	w.zero(int64(o / 8))
	w.flush()
	w.out = append(w.out, 0)
	g := r.named[name]
	r.over[g] = w.out
	r.sy(g).size = uint32(len(w.out))
}

func (r *relinker) oldSize(g uint32) uint32 {
	if f := r.fr[g]; f != nil && f.old.size != 0 {
		return f.old.size
	}
	return r.sy(g).size
}

func (r *relinker) alignOf(s symRec) uint64 { return r.symalign(&s) }
