//go:build unix

package relink

import (
	"bytes"
	"fmt"
	"math/bits"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

func fail(f string, a ...any) { panic(NeedFullError(fmt.Sprintf(f, a...))) }

const (
	mReach  = 1
	mIface  = 2
	mWatch  = 4
	mFresh  = 8
	mMoved  = 16
	mRekey  = 32
	mOldPkg = 64
	mHard   = 128
)

type fresh struct {
	g    uint32
	name string
	data []byte
	rel  []relRec
	sig  []uint32
	fr   []uint32
	key  uint64
	gt   uint32
	old  symRec
}

type changed struct {
	idx  int
	o    *obj
	old  *obj
	syms []uint32
	was  []uint32
}

type relinker struct {
	*state
	maps    *maps
	base    []byte
	nameTab []byte
	x       []*extra
	late    map[uint32]uint32
	watch   []uint32
	bases   []*obj
	mark    []uint8
	fr      map[uint32]*fresh
	ch      map[int]*changed
	open    map[string][]*obj
	names   map[string]uint32

	sigID   map[sigKey]uint32
	newSigs []sigKey

	pkgs map[string]int

	newh64 map[uint64]uint32
	newh   map[uint64]uint32

	fileID   map[string]uint32
	newFiles []string

	val   []uint64
	textp []uint32
	tkey  map[uint32]uint64
	list  [][]uint32
	over  map[uint32][]byte
	sec   []section
	gc    map[uint32][]uint32
	orel  map[uint32]int
	has   map[uint32]int
	hard  map[uint32]bool

	order          []*section
	segs           [3][3]uint64
	segMem, tail   uint64
	textLo, textHi uint64
	unreach        uint32
	workers        int
	mu             sync.Mutex
	badRel         string

	named map[string]uint32
}

type sigKey struct {
	name string
	typ  uint32
}

type section struct {
	sectRec
	nm     string
	nvaddr uint64
	nlen   uint64
	nalign uint64
	fileD  int64
}

func (r *relinker) key(g uint32) uint64 {
	if r.mark[g]&mFresh != 0 {
		return r.fr[g].key
	}
	return r.defKey(g)
}

func (r *relinker) objFile(k int) *obj {
	if c := r.ch[k]; c != nil {
		return c.o
	}
	return r.baseObj(k)
}

func (r *relinker) baseObj(k int) *obj {
	if r.bases[k] != nil {
		return r.bases[k]
	}
	lib := r.objs[k].lib
	file := r.str(r.libs[lib].file)
	os, ok := r.open[file]
	if !ok {
		var err error
		if os, _, err = openArchive(r.maps, file); err != nil {
			fail("open %v", err)
		}
		r.open[file] = os
	}
	n := 0
	for i := k - 1; i >= 0 && r.objs[i].lib == lib; i-- {
		n++
	}
	if n >= len(os) {
		fail("%s has lost an object", file)
	}
	o := os[n]
	if b := &r.objs[k]; uint64(o.ndef) != b.ndef || uint64(o.nh64) != b.nh64 || uint64(o.nh) != b.nh || uint64(o.nnd) != b.nnd || uint64(o.nnr) != b.nnr || o.fp != b.fp {
		fail("%s is not the archive of the last full link", file)
	}
	r.bases[k] = o
	return o
}

func (r *relinker) resolve(k int, o *obj, s symRef) uint32 {
	c := r.ch[k]
	li := 0
	switch s.pkg {
	case 0:
		return 0
	case pkgHashed64:
		li = int(s.idx) + o.ndef
	case pkgHashed:
		li = int(s.idx) + o.ndef + o.nh64
	case pkgNone:
		li = int(s.idx) + o.ndef + o.nh64 + o.nh
	case pkgBuiltin:
		if g := r.builtin[s.idx]; g != 0 {
			return g
		}
		fail("missing builtin symbol %d", s.idx)
	case pkgSelf:
		li = int(s.idx)
	default:
		p := 0
		if c == nil {
			p = int(r.pkgtab[r.objs[k].pkgs+uint64(s.pkg)])
		} else {
			var ok bool
			if p, ok = r.pkgs[o.pkg(int(s.pkg))]; !ok {
				fail("object refers to package %s, which is not linked", o.pkg(int(s.pkg)))
			}
		}
		if q := r.ch[p]; q != nil {
			return q.syms[s.idx]
		}
		if uint64(s.idx) >= r.objs[p].ndef {
			fail("reference to symbol %d of a package that has only %d", s.idx, r.objs[p].ndef)
		}
		return r.id(uint32(r.objs[p].pkgStart) + s.idx)
	}
	if c != nil {
		return c.syms[li]
	}
	if li < o.ndef {
		return r.id(uint32(r.objs[k].pkgStart) + uint32(li))
	}
	return r.id(r.baseNum(k, o, li))
}

func (r *relinker) load(g uint32, k int, li uint32, key uint64) *fresh {
	o := r.objFile(k)
	os := o.sym(li)
	f := &fresh{g: g, name: o.name(li), data: o.data(li), key: key}
	s := r.sy(g)
	f.old = *s
	n := symRec{size: os.size(), rel: s.rel, decl: s.decl, obj: uint16(k), li: li, kind: uint8(r.kindmap[os.typ()]), flag: os.flag(), flag2: os.flag2(), attr: s.attr &^ (aReach | aDcReach | aSub | aOuter | aContains)}
	if o.flg&2 != 0 || o.flg&4 != 0 {
		n.attr |= aAsm
	}
	if a := os.align(); a != 0 {
		n.align = uint8(bits.TrailingZeros32(a)) + 1
	}
	*s = n
	r.fr[g] = f
	r.mark[g] |= mFresh
	return f
}

func (r *relinker) fill(f *fresh) {
	s := r.sy(f.g)
	k := s.home()
	o := r.objFile(k)
	rs := o.relocs(s.li)
	f.rel = make([]relRec, len(rs))
	for i, q := range rs {
		x := relRec{off: q.off, sym: r.resolve(k, o, q.sref), add: int32(q.add), typ: q.typ &^ 0x8000, siz: q.siz}
		if int64(x.add) != q.add {
			fail("addend out of range in %s", f.name)
		}
		if q.typ&0x8000 != 0 {
			x.flag = 1
		}
		if x.sym != 0 && x.sym <= r.K && uint32(r.syms[x.sym].kind) == r.SDYNIMPORT {
			fail("%s uses the dynamic symbol %s", f.name, r.nameOf(x.sym))
		}
		f.rel[i] = x
	}
	o.auxs(s.li, func(t uint8, ref symRef) {
		if t == auxGotype {
			f.gt = r.resolve(k, o, ref)
		}
	})
	if r.isText(s.kind) {
		r.funcRec(f, k, o)
	}
}

func (r *relinker) isText(k uint8) bool { return uint32(k) >= r.STEXT && uint32(k) <= r.STEXTEND }

func (r *relinker) funcRec(f *fresh, k int, o *obj) {
	li := r.sy(f.g).li
	var info []byte
	var pc [4]uint32
	var pcdata, fd []uint32
	o.auxs(li, func(t uint8, ref symRef) {
		switch t {
		case auxFuncInfo:
			info = o.data(ref.idx)
		case auxPcsp:
			pc[0] = r.resolve(k, o, ref)
		case auxPcfile:
			pc[1] = r.resolve(k, o, ref)
		case auxPcline:
			pc[2] = r.resolve(k, o, ref)
		case auxPcinline:
			pc[3] = r.resolve(k, o, ref)
		case auxPcdata:
			pcdata = append(pcdata, r.resolve(k, o, ref))
		case auxFuncdata:
			fd = append(fd, r.resolve(k, o, ref))
		}
	})
	dr := uint32(0)
	want := r.named["runtime.deferreturn\x02"]
	for _, q := range f.rel {
		if uint32(q.typ) == r.R_CALL && q.sym == want {
			dr = uint32(q.off) - 1
			break
		}
	}
	if info == nil {
		f.fr = []uint32{uint32(k) + 1, 0, 0, 0, dr, 0, 0, 0, 0}
		return
	}
	nf := le32(info, 16)
	ni := le32(info, 20+4*nf)
	if ni > 0 {
		for len(fd) < funcdataInlTree+1 {
			fd = append(fd, 0)
		}
		fd[funcdataInlTree] = 0
	}
	asm := o.flg&4 != 0
	out := []uint32{uint32(k) + 1, le32(info, 0), le32(info, 12), 1<<16 | uint32(info[8]) | uint32(info[9])<<8, dr, uint32(len(pcdata)), uint32(len(fd)), nf, ni, pc[0], pc[1], pc[2], pc[3]}
	out = append(out, pcdata...)
	for j, p := range fd {
		if asm && (j == fdArgsPtr || j == fdArgInfo) && p != 0 && r.sy(p).size == 0 && r.sy(p).kind == 0 {
			p = 0
		}
		out = append(out, p)
	}
	for i := uint32(0); i < nf; i++ {
		out = append(out, le32(info, 20+4*i))
	}
	for i := uint32(0); i < ni; i++ {
		n := info[24+4*nf+24*i:]
		g := r.resolve(k, o, symRef{le32(n, 12), le32(n, 16)})
		id, start := r.inlInfo(g)
		out = append(out, g, le32(n, 4), le32(n, 20), id, start)
	}
	f.fr = out
}

func (r *relinker) inlInfo(g uint32) (uint32, uint32) {
	s := r.sy(g)
	k := s.home()
	if s.linkers() {
		fail("inlined function belongs to the linker")
	}
	o := r.objFile(k)
	var info []byte
	o.auxs(s.li, func(t uint8, ref symRef) {
		if t == auxFuncInfo {
			info = o.data(ref.idx)
		}
	})
	if info == nil {
		fail("inlined function without function info")
	}
	return uint32(info[8]), le32(info, 12)
}

func (r *relinker) change(pkg, file string) {
	lib := -1
	for i := range r.libs {
		if r.str(r.libs[i].pkg) == pkg {
			lib = i
		}
	}
	if lib < 0 {
		return
	}
	if r.libs[lib].internal != 0 {
		fail("package %s is part of the runtime", pkg)
	}
	os, foreign, err := openArchive(r.maps, file)
	if err != nil {
		fail("%v", err)
	}
	if foreign != "" {
		fail("package %s has C code or special members: %s", pkg, foreign)
	}
	var idx []int
	for i := range r.objs {
		if int(r.objs[i].lib) == lib {
			idx = append(idx, i)
		}
	}
	if len(idx) != len(os) || len(os) != int(r.libs[lib].units) {
		fail("package %s has another number of objects", pkg)
	}
	for n, i := range idx {
		o := os[n]
		if uint64(o.flg) != r.objs[i].flags {
			fail("package %s: object flags changed", pkg)
		}
		al := o.autolib()
		a, c := r.autoat[2*i], r.autoat[2*i+1]
		if len(al) != int(c) {
			fail("package %s: imports changed", pkg)
		}
		for j, im := range al {
			if l := r.autolib[int(a)+j]; l == ^uint32(0) || r.str(r.libs[l].pkg) != prefix(im.pkg) {
				fail("package %s: imports changed", pkg)
			}
		}
		ch := &changed{idx: i, o: o, old: r.baseObj(i)}
		r.setVars(pkg, ch)
		ch.was = r.baseSyms(i, ch.old)
		r.ch[i] = ch
	}
}

func (r *relinker) setVars(pkg string, c *changed) {
	for _, x := range r.xvars {
		name := r.str(x)
		if !strings.HasPrefix(name, pkg+".") {
			continue
		}
		for _, o := range []*obj{c.old, c.o} {
			for i := range o.nalldef() {
				if o.name(uint32(i)) == name {
					fail("variable %s is set with -X", name)
				}
			}
		}
	}
}

func prefix(s string) string {
	slash := strings.LastIndex(s, "/")
	var p []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= ' ' || c == '.' && i > slash || c == '%' || c == '"' || c >= 0x7f {
			p = append(p, '%', "0123456789abcdef"[c>>4], "0123456789abcdef"[c&15])
		} else {
			p = append(p, c)
		}
	}
	return string(p)
}

func ver(abi uint16) int {
	if abi == 0xffff {
		return -1
	}
	return int(abi)
}

func (r *relinker) fingerprints() {
	now := map[int]uint64{}
	for _, c := range r.ch {
		if c.o.fp != 0 {
			now[int(r.objs[c.idx].lib)] = c.o.fp
		}
	}
	for i := range r.objs {
		a, n := r.autoat[2*i], r.autoat[2*i+1]
		c := r.ch[i]
		var al []importRec
		if c != nil {
			al = c.o.autolib()
		}
		for j := uint32(0); j < n; j++ {
			l := r.autolib[a+j]
			fp, ok := now[int(l)]
			if c != nil {
				if !ok {
					fp = r.libFP(int(l))
				}
				if al[j].fp != fp {
					fail("package %s was compiled against another %s", r.str(r.libs[r.objs[i].lib].pkg), al[j].pkg)
				}
			} else if ok && fp != r.libFP(int(l)) {
				fail("%s has new export data, but its importer %s is the old one", r.str(r.libs[l].pkg), r.str(r.libs[r.objs[i].lib].pkg))
			}
		}
	}
}

func (r *relinker) libFP(l int) uint64 {
	for i := range r.objs {
		if int(r.objs[i].lib) == l && r.objs[i].fp != 0 {
			return r.objs[i].fp
		}
	}
	return 0
}

func (r *relinker) byName(n string, v int) uint32 {
	if g := r.names[string(rune(v))+n]; g != 0 {
		return g
	}
	return r.id(r.byname.get(nameHash(n, v)))
}

func (r *relinker) homeOf(g uint32) int { return r.sy(g).home() }

func (r *relinker) number() {
	var cs []*changed
	for _, c := range r.ch {
		cs = append(cs, c)
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].idx < cs[j].idx })
	for _, c := range cs {
		old := c.was[:c.old.nalldef()]
		for _, g := range old {
			r.look(g)
		}
		for _, g := range old[:c.old.ndef] {
			r.mark[g] |= mOldPkg
		}
	}
	for _, c := range cs {
		b, o := &r.objs[c.idx], c.o
		c.syms = make([]uint32, o.nalldef()+o.nnr)
		for li := 0; li < o.ndef; li++ {
			os, n := o.sym(uint32(li)), o.name(uint32(li))
			v := ver(os.abi())
			g := uint32(0)
			if n != "" && v >= 0 {
				if g = r.byName(n, v); g != 0 && (!r.known(g) || r.homeOf(g) != c.idx || r.mark[g]&mOldPkg == 0) {
					fail("%s is already defined or referred to by name elsewhere", n)
				}
			}
			if g == 0 {
				g = r.newSym()
				if n != "" && v >= 0 {
					r.names[string(rune(v))+n] = g
				}
			}
			c.syms[li] = g
			r.look(g)
			if b.ndef == 0 {
				fail("package had no symbols")
			}
			r.load(g, c.idx, uint32(li), b.pkgStart<<32|1<<24|uint64(li))
		}
		old := c.was[:c.old.ndef]
		for li, g := range old {
			if li >= o.ndef || c.syms[li] != g {
				r.mark[g] |= mMoved
			}
		}
	}
	for _, c := range cs {
		b, o := &r.objs[c.idx], c.o
		for li := o.ndef; li < o.nalldef(); li++ {
			os := o.sym(uint32(li))
			n, v := "", 0
			var g uint32
			key := b.restStart<<32 | 1<<24 | uint64(li)
			hashed := li < o.ndef+o.nh64+o.nh
			var hk uint64
			var tab map[uint64]uint32
			switch {
			case li < o.ndef+o.nh64:
				hk, tab = o.hash64(li-o.ndef), r.newh64
				g = r.id(r.h64.get(mix(hk)))
			case hashed:
				hk, tab = uint64(le32(o.hash(li-o.ndef-o.nh64), 0))|uint64(le32(o.hash(li-o.ndef-o.nh64), 4))<<32, r.newh
				g = r.id(r.hash.get(hk))
			default:
				n, v = o.name(uint32(li)), ver(os.abi())
				if n != "" && v >= 0 {
					g = r.byName(n, v)
				}
			}
			if hashed && g == 0 {
				g = tab[hk]
			}
			if g == 0 {
				g = r.newSym()
				if hashed {
					tab[hk] = g
				} else if n != "" && v >= 0 {
					r.names[string(rune(v))+n] = g
				}
				c.syms[li] = g
				r.look(g)
				r.load(g, c.idx, uint32(li), key)
				continue
			}
			c.syms[li] = g
			r.look(g)
			if !hashed && os.flag()&fDupok == 0 {
				s, home := r.sy(g), r.homeOf(g)
				if home != c.idx || !s.linkers() && r.mark[g]&mFresh != 0 {
					if home >= 0 || s.attr&aReach != 0 || s.kind != 0 {
						fail("%s is defined more than once", n)
					}
				}
				r.load(g, c.idx, uint32(li), key)
				continue
			}
			r.shared(c, g, uint32(li), os.size(), alignCode(os), key, n)
		}
		for _, g := range c.was[c.old.ndef:c.old.nalldef()] {
			if r.has[g] != c.idx+1 && r.mark[g]&mFresh == 0 {
				if r.homeOf(g) == c.idx || r.firstObj(g) == c.idx || r.sy(g).decl&128 != 0 {
					r.hard[g] = true
				}
			}
			if r.has[g] != 0 && r.has[g] != c.idx+1 {
				r.hard[g] = true
			}
		}
		oldRefs := map[string]bool{}
		for i := 0; i < c.old.nnr; i++ {
			oldRefs[c.old.name(uint32(c.old.nalldef()+i))] = true
		}
		for i := c.old.ndef + c.old.nh64 + c.old.nh; i < c.old.nalldef(); i++ {
			if c.old.sym(uint32(i)).flag2()&(f2Linkname|f2LinknameStd) != 0 && len(c.old.data(uint32(i))) == 0 {
				oldRefs["var "+c.old.name(uint32(i))] = true
			}
		}
		for i := o.ndef + o.nh64 + o.nh; i < o.nalldef(); i++ {
			if os := o.sym(uint32(i)); os.flag2()&(f2Linkname|f2LinknameStd) != 0 && len(o.data(uint32(i))) == 0 && strings.Contains(o.name(uint32(i)), ".") && !oldRefs["var "+o.name(uint32(i))] {
				fail("new linkname variable %s", o.name(uint32(i)))
			}
		}
		for i := 0; i < o.nnr; i++ {
			li := uint32(o.nalldef() + i)
			os, n := o.sym(li), o.name(li)
			v := ver(os.abi())
			if v < 0 {
				fail("reference to a static symbol %s", n)
			}
			g := r.byName(n, v)
			if g == 0 {
				g = r.newSym()
				r.names[string(rune(v))+n] = g
			}
			c.syms[li] = g
			if (os.flag2()&(f2Linkname|f2LinknameStd) != 0 || o.flg&4 != 0) && !oldRefs[n] {
				if h := r.homeOf(g); h >= 0 && r.objs[h].flags&16 != 0 {
					fail("new linkname reference %s", n)
				}
			}
		}
	}
	r.rehome(cs)
}

func alignCode(s osym) uint8 {
	if a := s.align(); a != 0 {
		return uint8(bits.TrailingZeros32(a)) + 1
	}
	return 0
}

func (r *relinker) firstObj(g uint32) int {
	if !r.known(g) {
		return 1 << 30
	}
	switch n := r.num(g); {
	case n < r.pkgEnd:
		return -1
	case n >= r.defEnd:
		return 1 << 30
	default:
		k, _ := r.entryAt(r.first.at(n - r.pkgEnd))
		return k
	}
}

func (r *relinker) shared(c *changed, g, li, size uint32, al uint8, key uint64, n string) {
	if r.has[g] != 0 && r.has[g] != c.idx+1 || r.mark[g]&mFresh != 0 {
		r.hard[g] = true
		return
	}
	r.has[g] = c.idx + 1
	if !r.known(g) {
		r.load(g, c.idx, li, key)
		return
	}
	s := r.sy(g)
	home := r.homeOf(g)
	if home < 0 {
		if s.kind != 0 || s.attr&aReach != 0 {
			fail("%q belongs to the linker", n)
		}
		r.load(g, c.idx, li, key)
		return
	}
	first := r.firstObj(g)
	if home == c.idx && size < s.size || s.decl != 255 && s.decl != al {
		r.hard[g] = true
		return
	}
	mine := home == c.idx || size > s.size || size == s.size && c.idx < home
	if first >= c.idx {
		if mine {
			r.load(g, c.idx, li, key)
		} else {
			r.load(g, home, s.li, key)
		}
	} else if mine {
		r.load(g, c.idx, li, r.defKey(g))
	}
}

func (r *relinker) rehome(cs []*changed) {
	type best struct {
		k    int
		li   uint32
		size uint32
		al   uint8
		key  uint64
	}
	hard := map[uint32]*best{}
	for g := range r.hard {
		hard[g] = nil
		r.mark[g] |= mHard
	}
	now := map[uint32][]placeOf{}
	wanted := func(g uint32) bool { return r.mark[g]&mHard != 0 || r.isText(r.sy(g).kind) }
	for _, c := range cs {
		for li, g := range c.syms[:c.o.nalldef()] {
			if wanted(g) {
				now[g] = append(now[g], placeOf{c.idx, uint32(li)})
			}
		}
	}
	defs := map[uint32][]placeOf{}
	places := func(g uint32) []placeOf {
		if l, ok := defs[g]; ok {
			return l
		}
		l := now[g]
		for _, p := range r.copies(g) {
			if r.ch[p.k] == nil {
				l = append(l, p)
			}
		}
		slices.SortFunc(l, func(a, b placeOf) int {
			if a.k != b.k {
				return a.k - b.k
			}
			return int(a.li) - int(b.li)
		})
		defs[g] = l
		return l
	}
	for _, g := range r.watch {
		if !wanted(g) {
			continue
		}
		for _, p := range places(g) {
			of := r.objFile(p.k)
			os := of.sym(p.li)
			if r.mark[g]&mHard != 0 {
				if b := hard[g]; b == nil {
					hard[g] = &best{p.k, p.li, os.size(), alignCode(os), r.lateKey(p.k, int(p.li))}
				} else {
					b.al = max(b.al, alignCode(os))
					if os.size() > b.size {
						b.k, b.li, b.size = p.k, p.li, os.size()
					}
				}
			}
			if r.ch[p.k] == nil && os.flag()&fDupok == 0 && int(p.li) >= of.ndef+of.nh64+of.nh && r.homeOf(g) != p.k {
				fail("%s has several definitions", of.name(p.li))
			}
		}
	}
	for g, b := range hard {
		if b != nil {
			r.load(g, b.k, b.li, b.key)
			r.sy(g).align = b.al
		}
	}
	for _, c := range cs {
		for _, g := range c.was[:c.old.nalldef()] {
			if r.mark[g]&mFresh == 0 && (r.homeOf(g) == c.idx) {
				s := r.sy(g)
				s.obj, s.li, s.kind, s.attr = noObj, own, 0, aContains
				r.mark[g] |= mMoved
			}
		}
	}
	for _, g := range r.watch {
		s := r.sy(g)
		if !r.isText(s.kind) {
			continue
		}
		for _, p := range places(g) {
			tk := r.textKey(g, p)
			if old, ok := r.tkey[g]; !ok || tk < old {
				r.tkey[g] = tk
			}
			r.mark[g] |= mRekey
		}
	}
}

func (r *relinker) textKey(g uint32, p placeOf) uint64 {
	s := r.sy(g)
	k := uint64(s.kind)<<58 | r.rank[r.objs[p.k].lib]<<41 | uint64(p.k)<<24 | uint64(p.li)
	if r.objFile(p.k).sym(p.li).flag()&fDupok != 0 || s.home() != p.k || s.local() != p.li {
		k |= 1 << 40
	}
	return k
}

func (r *relinker) look(g uint32) {
	if r.mark[g]&mWatch == 0 {
		r.mark[g] |= mWatch
		r.watch = append(r.watch, g)
	}
}

func (r *relinker) lateKey(k, li int) uint64 {
	o := &r.objs[k]
	if r.ch[k] != nil {
		return o.restStart<<32 | 1<<24 | uint64(li)
	}
	if n := uint64(r.pkgEnd) + uint64(r.first.rank(uint32(o.entry)+uint32(li)-uint32(o.ndef))); n > o.restStart {
		return (n-1)<<32 | 129<<24 | uint64(li)
	}
	return o.restStart<<32 | 2<<24 | uint64(li)
}

func (r *relinker) edges(g uint32) ([]relRec, []uint32) { return r.edgesIn(g, nil, nil) }

func (r *relinker) edgesIn(g uint32, buf []relRec, sig []uint32) ([]relRec, []uint32) {
	if r.mark[g]&mFresh != 0 {
		f := r.fr[g]
		return f.rel, f.sig
	}
	if g > r.K {
		return nil, nil
	}
	a, b := r.syms[g].rel, r.syms[g+1].rel
	if i, ok := r.orel[g]; ok {
		a, b = r.orelat[i+1], r.orelat[i+1]+r.orelat[i+2]
	}
	buf, sig = buf[:0], sig[:0]
	for _, x := range r.rels[a:b] {
		e, s := r.rel(x)
		buf, sig = append(buf, e), append(sig, s)
	}
	return buf, sig
}

func (r *relinker) dataOf(g uint32) []byte {
	if r.mark[g]&mFresh != 0 {
		return r.fr[g].data
	}
	s := r.sy(g)
	if s.attr&aReach == 0 {
		return r.objFile(s.home()).data(s.li)
	}
	p := r.baseOff(uint64(s.val))
	return r.base[p : p+uint64(s.size)]
}

func (r *relinker) baseOff(va uint64) uint64 {
	for i := range r.sects {
		s := &r.sects[i]
		if va >= s.vaddr && va < s.vaddr+s.length {
			return va - s.segVaddr + s.segOff
		}
	}
	fail("address %#x is not in the previous binary", va)
	return 0
}

func (r *relinker) relAt(g uint32, off int32) uint32 {
	rs, _ := r.edgesAny(g)
	for _, q := range rs {
		if q.off == off && q.siz != 0 {
			return q.sym
		}
	}
	return 0
}

func (r *relinker) edgesAny(g uint32) ([]relRec, []uint32) {
	s := r.sy(g)
	if r.mark[g]&mFresh == 0 && s.attr&aReach == 0 {
		if s.linkers() {
			return nil, nil
		}
		o := r.objFile(s.home())
		var out []relRec
		for _, q := range o.relocs(s.li) {
			out = append(out, relRec{off: q.off, sym: r.resolve(s.home(), o, q.sref), add: int32(q.add), typ: q.typ &^ 0x8000, siz: q.siz})
		}
		return out, nil
	}
	return r.edges(g)
}

func (r *relinker) typeName(g uint32, off int32) string {
	t := r.relAt(g, off)
	if t == 0 {
		return ""
	}
	d := r.dataOf(t)
	n, k := 0, 1
	for sh := 0; ; sh += 7 {
		n |= int(d[k]&0x7f) << sh
		k++
		if d[k-1]&0x80 == 0 {
			break
		}
	}
	return string(d[k : k+n])
}

func (r *relinker) sigOf(name string, typ uint32) uint32 {
	if r.sigID == nil {
		r.sigID = make(map[sigKey]uint32, len(r.sigs))
		for i, s := range r.sigs[1:] {
			r.sigID[sigKey{r.str(s.name), uint32(s.typ)}] = uint32(i + 1)
		}
	}
	k := sigKey{name, typ}
	id, ok := r.sigID[k]
	if !ok {
		id = uint32(len(r.sigs) + len(r.newSigs))
		r.newSigs = append(r.newSigs, k)
		r.sigID[k] = id
	}
	return id
}

func (r *relinker) sigName(id uint32) string {
	if int(id) < len(r.sigs) {
		return r.str(r.sigs[id].name)
	}
	return r.newSigs[int(id)-len(r.sigs)].name
}

func (r *relinker) signatures(f *fresh) {
	f.sig = make([]uint32, len(f.rel))
	mi := 0
	for i := range f.rel {
		q := &f.rel[i]
		switch uint32(q.typ) {
		case r.R_USEIFACE:
			if r.sy(q.sym).flag2&f2Itab != 0 {
				q.sym = r.relAt(q.sym, 8)
			}
		case r.R_USEIFACEMETHOD:
			f.sig[i] = r.sigOf(r.typeName(q.sym, q.add), r.relAt(q.sym, q.add+4))
		case r.R_USENAMEDMETHOD:
			f.sig[i] = r.sigOf(string(r.dataOf(q.sym)), 0)
		case r.R_METHODOFF:
			if mi%3 == 0 {
				off := methodsOff(f.data) + int32(16*(mi/3))
				f.sig[i] = r.sigOf(r.typeName(f.g, off), r.relAt(f.g, off+4))
			}
			mi++
		}
	}
}

func methodsOff(p []byte) int32 {
	off := uint32(48)
	switch p[23] & 31 {
	case 25:
		off += 32
	case 22, 19, 23:
		off += 8
	case 17:
		off += 24
	case 18:
		off += 16
	case 21:
		off += 88
	case 20:
		off += 32
	}
	return int32(off + le32(p, off+8))
}

func (r *relinker) admit(g uint32) (*symRec, uint8) {
	s := r.sy(g)
	m := r.mark[g]
	if m&mFresh == 0 {
		if m&mMoved != 0 {
			fail("%s moved or vanished from its package but is still used", r.nameOf(g))
		}
		if s.attr&aDcReach == 0 {
			if s.linkers() {
				fail("new use of linker symbol %s", r.nameOf(g))
			}
			f := r.load(g, s.home(), s.li, r.defKey(g))
			r.fill(f)
			m = r.mark[g]
			s = r.sy(g)
		}
	}
	if m&mFresh != 0 && r.fr[g].sig == nil {
		if s.kind == 0 {
			fail("undefined symbol %s", r.nameOf(g))
		}
		r.signatures(r.fr[g])
	}
	return s, m
}

func (r *relinker) reach() {
	var q []uint32
	push := func(g uint32) {
		if g != 0 && r.mark[g]&mReach == 0 {
			r.mark[g] |= mReach
			q = append(q, g)
		}
	}
	iface := func(g uint32) {
		if r.mark[g]&mIface == 0 {
			r.mark[g] |= mIface
			if r.mark[g]&mReach != 0 {
				r.mark[g] &^= mReach
				push(g)
			}
		}
	}
	for _, n := range []string{r.str(r.state.named[len(r.state.named)-1]), "runtime.unreachableMethod"} {
		push(r.named[n+"\x01"])
		push(r.named[n+"\x02"])
	}
	for _, g := range r.dynexp {
		push(g)
	}
	push(uint32(r.info[12]))
	inner := map[uint32][]uint32{}
	for i := 0; i < len(r.subs); i += 2 {
		s, o := r.subs[i], r.subs[i+1]
		if r.sy(s).attr&aSub == 0 {
			continue
		}
		inner[o] = append(inner[o], s)
		inner[s] = append(inner[s], o)
	}
	type mref struct {
		sig  uint32
		syms [3]uint32
	}
	var marks []mref
	var weakCalls []uint32
	used := make([]bool, len(r.sigs)+4096)
	gen := map[string]bool{}
	reflectSeen := false
	var ebuf []relRec
	var sbuf []uint32
	for {
		for len(q) > 0 {
			g := q[len(q)-1]
			q = q[:len(q)-1]
			s, m := r.admit(g)
			if s.flag&fReflectMethod != 0 {
				reflectSeen = true
			}
			isType := s.flag&fGoType != 0
			inIface := isType && m&mIface != 0
			rs, sig := r.edgesIn(g, ebuf, sbuf)
			if m&mFresh == 0 {
				ebuf, sbuf = rs, sig
			}
			fresh := m&mFresh != 0
			for i := 0; i < len(rs); i++ {
				e := &rs[i]
				if !fresh && s.home() >= 0 && e.sym != 0 && r.mark[e.sym]&(mMoved|mFresh) == mMoved|mFresh && r.mark[e.sym]&mOldPkg != 0 {
					fail("%s has another number in its package, used by %s", r.nameOf(e.sym), r.nameOf(g))
				}
				if e.flag&1 != 0 {
					if uint32(e.typ) == r.R_CALL && !fresh {
						weakCalls = append(weakCalls, e.sym)
					}
					continue
				}
				switch t := uint32(e.typ); t {
				case r.R_METHODOFF:
					if inIface {
						marks = append(marks, mref{sig[i], [3]uint32{e.sym, rs[i+1].sym, rs[i+2].sym}})
						iface(e.sym)
					}
					i += 2
					continue
				case r.R_USETYPE, r.R_INITORDER:
					continue
				case r.R_USEIFACE:
					iface(e.sym)
					continue
				case r.R_USEIFACEMETHOD:
					for int(sig[i]) >= len(used) {
						used = append(used, false)
					}
					used[sig[i]] = true
					continue
				case r.R_USENAMEDMETHOD:
					gen[r.sigName(sig[i])] = true
					continue
				}
				if inIface && e.sym != 0 && r.sy(e.sym).flag&fGoType != 0 && r.mark[e.sym]&mIface == 0 {
					r.mark[e.sym] |= mIface
					r.mark[e.sym] &^= mReach
				}
				push(e.sym)
			}
			if s.linkers() {
				for _, p := range inner[g] {
					push(p)
				}
			}
			if r.isText(s.kind) {
				if fr := r.frec2(g); fr != nil && fr[3]>>16 != 0 {
					for _, p := range fr[13+fr[5] : 13+fr[5]+fr[6]] {
						push(p)
					}
					if fresh {
						for _, p := range fr[9 : 13+fr[5]] {
							push(p)
						}
					}
				}
			}
		}
		rem := marks[:0]
		for _, m := range marks {
			if reflectSeen && exported(r.sigName(m.sig)) || int(m.sig) < len(used) && used[m.sig] || len(gen) > 0 && gen[r.sigName(m.sig)] {
				for _, g := range m.syms {
					push(g)
				}
			} else {
				rem = append(rem, m)
			}
		}
		marks = rem
		if len(q) == 0 {
			break
		}
	}
	r.checkMapInit(weakCalls)
}

func (r *relinker) checkMapInit(weakCalls []uint32) {
	for i := 0; i < len(r.mapinit); i += 3 {
		if r.mark[r.mapinit[i]]&(mFresh|mReach) == mReach && r.mark[r.mapinit[i+2]]&mReach != 0 {
			fail("map initialiser of an unchanged package came into use")
		}
	}
	for _, g := range weakCalls {
		if r.mark[g]&mReach == 0 && r.mark[g]&mFresh == 0 && r.sy(g).attr&aDcReach != 0 {
			fail("map initialiser of an unchanged package fell out of use")
		}
	}
	noop := r.named["runtime.mapinitnoop\x02"]
	for _, f := range r.freshList() {
		if r.mark[f.g]&mReach == 0 || r.sy(f.g).flag2&f2PkgInit == 0 {
			continue
		}
		for i := range f.rel {
			if e := &f.rel[i]; e.flag&1 != 0 && uint32(e.typ) == r.R_CALL && r.mark[e.sym]&mReach == 0 {
				e.sym = noop
				if _, ok := r.tkey[f.g]; ok {
					r.tkey[f.g] |= 1 << 40
				}
				if r.mark[noop]&mReach == 0 {
					r.mark[noop] |= mReach
					if r.sy(noop).attr&aReach == 0 {
						r.fill(r.load(noop, r.sy(noop).home(), r.sy(noop).li, r.defKey(noop)))
						r.signatures(r.fr[noop])
					}
				}
			}
		}
	}
	if g := r.named["runtime.memProfileInternal\x02"]; g != 0 && (r.mark[g]&mReach != 0) != (r.sy(g).attr&aDcReach != 0) {
		fail("use of memory profiling changed")
	}
	if r.sy(noop).attr&aDcReach == 0 && r.sy(noop).attr&aReach != 0 && len(r.mapinit) > 0 {
		for i := 0; i < len(r.mapinit); i += 3 {
			if r.mark[r.mapinit[i]]&(mFresh|mReach) == mReach {
				r.mark[noop] |= mReach
			}
		}
	}
}

func (r *relinker) settle() {
	noop := r.named["runtime.mapinitnoop\x02"]
	for g := uint32(1); g <= r.K; g++ {
		s := &r.syms[g]
		m := r.mark[g]
		if s.attr&aReach != 0 && s.attr&aDcReach == 0 && m&mFresh == 0 && g != noop {
			r.mark[g] |= mReach
			continue
		}
		if m&mFresh == 0 && (s.attr&aDcReach != 0) != (m&mReach != 0) && s.linkers() && s.kind != 0 {
			fail("linker symbol %s: use changed", r.nameOf(g))
		}
	}
}

func exported(n string) bool {
	c, _ := utf8.DecodeRuneInString(n)
	return unicode.IsUpper(c)
}

func (r *relinker) frec2(g uint32) []uint32 {
	if r.mark[g]&mFresh != 0 {
		return r.fr[g].fr
	}
	if int(g) >= len(r.funcs) || r.funcs[g] == 0 {
		return nil
	}
	return r.fpool[r.funcs[g]:]
}

func (r *relinker) funcName(g uint32) (string, bool) {
	if int(g) >= len(r.nameOff) || r.nameOff[g] == 0 {
		return "", false
	}
	if r.nameTab == nil {
		s := r.sy(r.named["runtime.funcnametab"])
		r.nameTab = r.base[r.baseOff(uint64(s.val)):][:s.size]
	}
	b := r.nameTab[r.nameOff[g]-1:]
	n := bytes.IndexByte(b, 0)
	if n <= 0 {
		return "", n == 0
	}
	return unsafe.String(&b[0], n), true
}

func (r *relinker) nameOf(g uint32) string {
	if f := r.fr[g]; f != nil {
		return f.name
	}
	s := r.sy(g)
	if n, ok := r.funcName(g); ok {
		return n
	}
	if !s.linkers() {
		if c := r.ch[s.home()]; c != nil {
			return c.old.name(s.li)
		}
		return r.objFile(s.home()).name(s.li)
	}
	for n, x := range r.named {
		if x == g {
			return strings.TrimRight(n, "\x01\x02")
		}
	}
	for n, x := range r.names {
		if x == g {
			return n
		}
	}
	return fmt.Sprintf("symbol %d", g)
}
