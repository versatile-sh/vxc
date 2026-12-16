//go:build unix

package relink

import (
	"cmp"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime/debug"
	"slices"
	"sort"
	"strings"
	"sync"
)

const (
	funcAlign = 32
	maxAlign  = 32
	minFunc   = 16
)

func rnd(v, a uint64) uint64 { return (v + a - 1) &^ (a - 1) }

func (r *relinker) symalign(s *symRec) uint64 {
	if s.align != 0 {
		return 1 << (s.align - 1)
	}
	a := uint64(maxAlign)
	for a > uint64(s.size) && a > 1 {
		a >>= 1
	}
	return a
}

func (r *relinker) text() {
	var add []uint32
	for g, k := range r.tkey {
		if r.mark[g]&mReach != 0 {
			add = append(add, g)
		}
		_ = k
	}
	for g := range r.fr {
		if _, ok := r.tkey[g]; !ok && r.mark[g]&mReach != 0 && r.isText(r.sy(g).kind) {
			s := r.sy(g)
			tk := r.textKey(g, placeOf{s.home(), s.li})
			for _, p := range r.copies(g) {
				tk = min(tk, r.textKey(g, p))
			}
			r.tkey[g] = tk
			r.mark[g] |= mRekey
			add = append(add, g)
		}
	}
	sort.Slice(add, func(i, j int) bool { return r.tkey[add[i]] < r.tkey[add[j]] })
	out := make([]uint32, 0, len(r.state.textp)+len(add))
	j := 0
	for i, g := range r.state.textp {
		if m := r.mark[g]; m&(mReach|mRekey) != mReach {
			continue
		}
		for j < len(add) && r.tkey[add[j]] < r.tkeys[i] {
			out = append(out, add[j])
			j++
		}
		out = append(out, g)
	}
	r.textp = append(out, add[j:]...)
}

func (r *relinker) group(f *fresh, s *symRec) uint32 {
	k := uint32(s.kind)
	if k == r.SNOPTRBSS && strings.HasPrefix(f.name, "type:.gcmask.") {
		return r.SGCMASK
	}
	if k != r.SRODATA && k != r.SGOFUNC {
		return k
	}
	switch {
	case strings.HasPrefix(f.name, "go:string."):
		return r.SGOSTRING
	case strings.HasPrefix(f.name, "runtime.gcbits."):
		return r.SGCBITS
	case strings.HasSuffix(f.name, "·f"):
		return r.SGOFUNC
	case strings.HasPrefix(f.name, "type:"):
		return r.STYPE
	case s.flag2&f2Itab != 0:
		return r.STYPE
	}
	return k
}

func (r *relinker) base1(k uint32) []uint32 {
	a, n := r.listat[2*k], r.listat[2*k+1]
	return r.lists[a : a+n]
}

func (r *relinker) data() {
	nk := len(r.listat) / 2
	r.list = make([][]uint32, nk)
	add := make([][]uint32, nk)
	special := map[uint32]bool{}
	for g := range r.fr {
		if r.mark[g]&mReach == 0 {
			continue
		}
		special[g] = false
	}
	for g, f := range r.fr {
		if fr := f.fr; fr != nil && r.mark[g]&mReach != 0 && fr[3]>>16 != 0 {
			for _, p := range fr[13+fr[5] : 13+fr[5]+fr[6]] {
				if r.mark[p]&mFresh != 0 {
					special[p] = true
				}
			}
		}
	}
	for g := range special {
		s := r.sy(g)
		f := r.fr[g]
		if special[g] || f.old.attr&aSpecial != 0 && r.known(g) {
			s.attr |= aSpecial
			continue
		}
		if r.isText(s.kind) {
			continue
		}
		k := r.group(f, s)
		if k >= r.SFirstUnallocated {
			continue
		}
		if f.name == "" && k != r.SGOFUNC {
			continue
		}
		switch k {
		case r.SGOSTRING, r.SGCBITS, r.SRODATA, r.STYPE, r.SGOFUNC, r.SNOPTRDATA, r.SDATA, r.SBSS, r.SNOPTRBSS, r.SGCMASK:
		default:
			fail("%s is of kind %d, which is not covered", f.name, k)
		}
		add[k] = append(add[k], g)
	}
	zb := r.named["runtime.zerobase\x01"]
	gcd, gcb := r.named["runtime.gcdata"], r.named["runtime.gcbss"]
	sz := func(g uint32) uint64 {
		switch g {
		case zb:
			return 1
		case gcd, gcb:
			return 0
		}
		return uint64(r.sy(g).size) << 1
	}
	less := func(a, b uint32) bool {
		if x, y := sz(a), sz(b); x != y {
			return x < y
		}
		return r.key(a) < r.key(b)
	}
	for k := range r.list {
		b := r.base1(uint32(k))
		drop := false
		for _, g := range b {
			if r.mark[g]&(mReach|mFresh) != mReach {
				drop = true
				break
			}
		}
		if !drop && len(add[k]) == 0 {
			r.list[k] = b
			continue
		}
		if uint32(k) == r.STYPE {
			r.list[k] = r.types(b, add[k])
			continue
		}
		if uint32(k) == r.SELFGOT || uint32(k) == r.SPCLNTAB || uint32(k) == r.SELFROSECT {
			fail("symbols of kind %d changed", k)
		}
		a := add[k]
		sort.Slice(a, func(i, j int) bool { return less(a[i], a[j]) })
		out := make([]uint32, 0, len(b)+len(a))
		j := 0
		for _, g := range b {
			if r.mark[g]&(mReach|mFresh) != mReach {
				continue
			}
			for j < len(a) && less(a[j], g) {
				out = append(out, a[j])
				j++
			}
			out = append(out, g)
		}
		r.list[k] = append(out, a[j:]...)
	}
}

type tkey struct {
	g    uint32
	cls  uint8
	str  string
	size uint64
	key  uint64
}

func (r *relinker) types(b, add []uint32) []uint32 {
	star := r.named["type:*"]
	key := func(g uint32, str string) tkey {
		s := r.sy(g)
		t := tkey{g: g, size: uint64(s.size), key: r.key(g)}
		switch {
		case g == star:
			t.cls = 0
		case s.flag2&f2Itab != 0 && !s.linkers():
			t.cls = 3
		case s.flag&fTypelink != 0 && !s.linkers():
			t.cls, t.str = 1, str
		default:
			t.cls = 2
		}
		return t
	}
	old, fresh := make([]tkey, 0, len(b)), make([]tkey, 0, len(add))
	for i, g := range b {
		if r.mark[g]&(mReach|mFresh) == mReach {
			old = append(old, key(g, r.str(r.typestr[i])))
		}
	}
	for _, g := range add {
		str := ""
		if s := r.sy(g); s.flag&fTypelink != 0 && s.flag2&f2Itab == 0 {
			if str = r.typeName(g, 40); r.dataOf(g)[20]&2 != 0 {
				str = str[1:]
			}
		}
		fresh = append(fresh, key(g, str))
	}
	return orderTypes(old, fresh)
}

func (a *tkey) before(c *tkey) bool {
	switch {
	case a.cls != c.cls:
		return a.cls < c.cls
	case a.cls == 1:
		return a.str < c.str
	case a.size != c.size:
		return a.size < c.size
	}
	return a.key < c.key
}

func orderTypes(old, fresh []tkey) []uint32 {
	sort.Slice(fresh, func(i, j int) bool { return fresh[i].before(&fresh[j]) })
	l := make([]tkey, 0, len(old)+len(fresh))
	j := 0
	for i := range old {
		for j < len(fresh) && fresh[j].before(&old[i]) {
			l = append(l, fresh[j])
			j++
		}
		l = append(l, old[i])
	}
	l = append(l, fresh[j:]...)
	type ranked struct {
		key  uint64
		rank uint32
		g    uint32
	}
	byKey := make([]ranked, len(l))
	rank, equal := uint32(0), false
	for i := range l {
		if i > 0 {
			switch {
			case l[i-1].before(&l[i]):
				rank++
			case l[i].before(&l[i-1]):
				fail("the types of the last full link are in another order")
			default:
				equal = true
			}
		}
		byKey[i] = ranked{l[i].key, rank, l[i].g}
	}
	out := make([]uint32, len(l))
	if !equal {
		for i := range l {
			out[i] = l[i].g
		}
		return out
	}
	slices.SortFunc(byKey, func(a, b ranked) int { return cmp.Compare(a.key, b.key) })
	at := make([]uint64, len(l))
	for i, t := range byKey {
		at[i] = uint64(t.rank)<<32 | uint64(t.g)
	}
	sort.Slice(at, func(i, j int) bool { return at[i]>>32 < at[j]>>32 })
	for i, t := range at {
		out[i] = uint32(t)
	}
	return out
}

func (r *relinker) place() {
	r.val = make([]uint64, len(r.mark))
	r.sec = make([]section, len(r.sects))
	for i := range r.sects {
		r.sec[i] = section{sectRec: r.sects[i], nm: r.str(r.sects[i].name)}
	}
	start := rnd(r.info[2], funcAlign)
	va := start
	al := uint64(funcAlign)
	for _, g := range r.textp {
		s := r.sy(g)
		if s.attr&aSub != 0 {
			continue
		}
		a := uint64(funcAlign)
		if s.align != 0 && 1<<(s.align-1) > a {
			a = 1 << (s.align - 1)
		}
		al = max(al, a)
		va = rnd(va, a)
		r.val[g] = va
		va += max(uint64(s.size), minFunc)
	}
	etext := va
	r.sec[0].nvaddr, r.sec[0].nlen, r.sec[0].nalign = start, va-start+1, al
	va = start + r.sec[0].nlen
	n := 1
	next := func(name string, seg uint64) *section {
		if n >= len(r.sec) || r.sec[n].seg != seg || name != "" && r.sec[n].nm != name {
			fail("sections changed near %s", name)
		}
		n++
		return &r.sec[n-1]
	}
	off := func(o uint64, k uint32) uint64 {
		for _, g := range r.list[k] {
			s := r.sy(g)
			o = rnd(o, r.symalign(s))
			r.val[g] = o
			o += uint64(s.size)
		}
		return o
	}
	maxal := func(ks ...uint32) uint64 {
		m := uint64(1)
		for _, k := range ks {
			for _, g := range r.list[k] {
				m = max(m, r.symalign(r.sy(g)))
			}
		}
		return m
	}
	shift := func(base uint64, ks ...uint32) {
		for _, k := range ks {
			for _, g := range r.list[k] {
				r.val[g] += base
			}
		}
	}
	single := func(k uint32, seg uint64) {
		for _, g := range r.list[k] {
			s := r.sy(g)
			x := next("", seg)
			x.nalign = r.symalign(s)
			va = rnd(va, x.nalign)
			x.nvaddr, x.nlen = va, uint64(s.size)
			r.val[g] = va
			va += x.nlen
		}
	}
	named := func(name string, seg uint64, first uint64, alk []uint32, ks ...uint32) *section {
		x := next(name, seg)
		x.nalign = maxal(alk...)
		va = rnd(va, x.nalign)
		x.nvaddr = va
		o := first
		for _, k := range ks {
			o = off(o, k)
		}
		shift(va, ks...)
		x.nlen = o
		va += o
		return x
	}
	ro := []uint32{r.SSTRING, r.SGOSTRING, r.SGCBITS, r.SRODATA, r.SRODATAFIPSSTART, r.SRODATAFIPSSTART + 1, r.SRODATAFIPSSTART + 2, r.SRODATAEND}
	single(r.SELFRXSECT, 0)
	page := r.info[3]
	va = rnd(va, page)
	roStart := va
	rodata := named(".rodata", 1, 0, ro, ro...)
	pcl := named(".gopclntab", 1, 0, []uint32{r.SPCLNTAB}, r.SPCLNTAB)
	single(r.SELFROSECT, 1)
	if len(r.list[r.SRODATARELRO]) > 0 {
		fail("relocated read-only section")
	}
	types := named(".go.type", 1, 8, []uint32{r.STYPE}, r.STYPE)
	named(".go.func", 1, 0, []uint32{r.SGOFUNC}, r.SGOFUNC)
	single(r.SELFRELROSECT, 1)
	roLen := va - roStart
	va = rnd(va, page)
	dStart := va
	single(r.SBUILDINFO, 3)
	single(r.SFIPSINFO, 3)
	single(r.SELFSECT, 3)
	if len(r.list[r.SMODULEDATA]) != 1 {
		fail("module data")
	}
	named(".go.module", 3, 0, []uint32{r.SMODULEDATA}, r.SMODULEDATA)
	if len(r.list[r.SELFGOT]) > 0 {
		named(".got", 3, 0, []uint32{r.SELFGOT}, r.SELFGOT)
	}
	noptr := named(".noptrdata", 3, 0, []uint32{r.SNOPTRDATA}, r.SNOPTRDATA, r.SNOPTRDATAFIPSSTART, r.SNOPTRDATAFIPS, r.SNOPTRDATAFIPSEND, r.SNOPTRDATAEND)
	data := named(".data", 3, 0, []uint32{r.SDATA}, r.SDATA, r.SDATAFIPSSTART, r.SDATAFIPS, r.SDATAFIPSEND, r.SDATAEND, r.SXCOFFTOC)
	bss := named(".bss", 3, 0, []uint32{r.SBSS}, r.SBSS)
	nb := next(".noptrbss", 3)
	nb.nalign = maxal(r.SNOPTRBSS)
	va = rnd(va, nb.nalign)
	nb.nvaddr = va
	o := off(0, r.SNOPTRBSS)
	gcmask := va + o
	o = off(o, r.SGCMASK)
	cov := va + o
	o = off(o, r.SCOVERAGE_COUNTER)
	covLen := va + o - cov
	cov += covLen % 4
	covLen -= covLen % 4
	shift(va, r.SNOPTRBSS, r.SGCMASK, r.SCOVERAGE_COUNTER)
	nb.nlen = o
	va += o
	if len(r.list[r.SLIBFUZZER_8BIT_COUNTER]) > 0 {
		fail("fuzzer counters")
	}
	end := va
	if n < len(r.sec) && r.sec[n].nm == ".tbss" {
		x := next(".tbss", 3)
		x.nalign, x.nvaddr, x.nlen = x.align, x.vaddr, x.length
		for _, g := range r.list[r.STLSBSS] {
			r.val[g] = uint64(r.sy(g).val)
		}
	}
	if n != len(r.sec) {
		fail("sections left over")
	}
	hdr := r.info[4]
	textLen := r.sec[0].nvaddr
	for i := range r.sec {
		if r.sec[i].seg == 0 {
			textLen = r.sec[i].nvaddr + r.sec[i].nlen
		}
	}
	textLen -= r.info[2]
	roOff := rnd(hdr+textLen, page)
	dOff := rnd(roOff+roLen, page)
	for i := range r.sec {
		s := &r.sec[i]
		switch s.seg {
		case 0:
			s.fileD = int64(hdr) - int64(r.info[2])
		case 1:
			s.fileD = int64(roOff) - int64(roStart)
		case 3:
			s.fileD = int64(dOff) - int64(dStart)
		}
	}
	r.segs = [3][3]uint64{{r.info[2], hdr, textLen}, {roStart, roOff, roLen}, {dStart, dOff, bss.nvaddr - dStart}}
	r.segMem = end - dStart
	for i := 0; i < len(r.subs); i += 2 {
		s, o := r.subs[i], r.subs[i+1]
		if r.sy(s).attr&aSub == 0 {
			continue
		}
		r.val[s] = r.val[o] + uint64(r.sy(s).val) - uint64(r.sy(o).val)
	}
	set := func(n string, v uint64) {
		if g := r.named[n]; g != 0 {
			r.val[g] = v
		} else if g := r.named[n+"\x01"]; g != 0 {
			r.val[g] = v
		}
	}
	set("runtime.text", start)
	set("runtime.etext", etext)
	set("runtime.rodata", rodata.nvaddr)
	set("runtime.erodata", rodata.nvaddr+rodata.nlen)
	set("runtime.types", types.nvaddr)
	set("runtime.etypes", types.nvaddr+types.nlen)
	for _, n := range []string{"runtime.gcdata", "runtime.gcbss"} {
		g := r.named[n]
		set("runtime.e"+n[8:], r.val[g]+uint64(r.sy(g).size))
	}
	set("runtime.pclntab", pcl.nvaddr)
	set("runtime.epclntab", pcl.nvaddr+pcl.nlen)
	set("runtime.noptrdata", noptr.nvaddr)
	set("runtime.enoptrdata", noptr.nvaddr+noptr.nlen)
	set("runtime.bss", bss.nvaddr)
	set("runtime.ebss", bss.nvaddr+bss.nlen)
	set("runtime.data", data.nvaddr)
	set("runtime.edata", data.nvaddr+data.nlen)
	set("runtime.noptrbss", nb.nvaddr)
	set("runtime.enoptrbss", nb.nvaddr+nb.nlen)
	set("runtime.gcmask.*", gcmask)
	set("runtime.covctrs", cov)
	set("runtime.ecovctrs", cov+covLen)
	set("runtime.end", end)
}

func (r *relinker) secOf(va uint64) *section {
	lo, hi := 0, len(r.order)
	for lo < hi {
		m := (lo + hi) / 2
		if r.order[m].nvaddr <= va {
			lo = m + 1
		} else {
			hi = m
		}
	}
	if lo == 0 {
		return nil
	}
	return r.order[lo-1]
}

func (r *relinker) apply(g uint32, rs []relRec, at uint64, p []byte) {
	for i := range rs {
		e := &rs[i]
		if e.siz == 0 {
			continue
		}
		t := uint32(e.typ)
		tgt := e.sym
		weak := e.flag&1 != 0
		dead := tgt != 0 && r.mark[tgt]&mReach == 0
		var o int64
		switch t {
		case r.R_ADDR:
			if weak && dead {
				tgt = r.unreach
			}
			o = int64(r.val[tgt]) + int64(e.add)
		case r.R_CALL, r.R_PCREL, r.R_GOTPCREL:
			o = int64(r.val[tgt]) + int64(e.add) - int64(at+uint64(e.off)+uint64(e.siz))
		case r.R_METHODOFF, r.R_ADDROFF:
			if t == r.R_METHODOFF && dead {
				o = -1
				break
			}
			if weak && dead {
				continue
			}
			v := r.val[tgt]
			s := r.secOf(v)
			if s == nil {
				r.bad(g, e)
				continue
			}
			o = int64(v) - int64(s.nvaddr) + int64(e.add)
		case r.R_TLS_LE:
			o = int64(r.info[5]) + int64(e.add)
		case r.R_CONST:
			o = int64(e.add)
		case r.R_SIZE:
			if tgt > r.K && !r.extra(tgt).done {
				r.bad(g, e)
				continue
			}
			o = int64(r.sy(tgt).size) + int64(e.add)
		default:
			if t >= r.ElfRelocOffset {
				continue
			}
			r.bad(g, e)
			continue
		}
		switch e.siz {
		case 4:
			if int(e.off)+4 > len(p) {
				r.bad(g, e)
				continue
			}
			binary.LittleEndian.PutUint32(p[e.off:], uint32(o))
		case 8:
			if int(e.off)+8 > len(p) {
				r.bad(g, e)
				continue
			}
			binary.LittleEndian.PutUint64(p[e.off:], uint64(o))
		default:
			r.bad(g, e)
		}
	}
}

func (r *relinker) bad(g uint32, e *relRec) {
	r.mu.Lock()
	if r.badRel == "" {
		r.badRel = fmt.Sprintf("relocation of type %d in %s", e.typ, r.nameOf(g))
	}
	r.mu.Unlock()
}

func (r *relinker) write(out []byte) {
	type job struct {
		syms []uint32
		sec  *section
		end  uint64
		pad  byte
	}
	var jobs []job
	split := func(l []uint32, s *section, pad byte) {
		const n = 4096
		for len(l) > 0 {
			k := min(n, len(l))
			for k < len(l) && r.sy(l[k]).attr&aSub != 0 {
				k++
			}
			e := s.nvaddr + s.nlen
			if k < len(l) {
				e = r.val[l[k]]
			}
			jobs = append(jobs, job{l[:k], s, e, pad})
			l = l[k:]
		}
	}
	split(r.textp, &r.sec[0], 0xcc)
	for k, l := range r.list {
		if uint32(k) == r.SPCLNTAB || uint32(k) >= r.SBSS && uint32(k) <= r.STLSBSS {
			continue
		}
		for len(l) > 0 {
			s := r.secOf(r.val[l[0]])
			n := len(l)
			if r.val[l[n-1]] >= s.nvaddr+s.nlen {
				n = 1
			}
			split(l[:n], s, 0)
			l = l[n:]
		}
	}
	run := func(j job) {
		var buf []relRec
		for i, g := range j.syms {
			s := r.sy(g)
			if s.attr&aSub != 0 {
				continue
			}
			at := r.val[g]
			p := uint64(int64(at) + j.sec.fileD)
			d := out[p : p+uint64(s.size) : p+uint64(s.size)]
			var n int
			if o, ok := r.over[g]; ok {
				n = copy(d, o)
			} else if r.mark[g]&mFresh != 0 {
				n = copy(d, r.fr[g].data)
			} else if s.size > 0 {
				b := uint64(s.val) + r.delta(uint64(s.val))
				n = copy(d, r.base[b:b+uint64(s.size)])
			}
			_ = n
			if j.pad != 0 {
				e := j.end
				for q := i + 1; q < len(j.syms); q++ {
					if r.sy(j.syms[q]).attr&aSub == 0 {
						e = r.val[j.syms[q]]
						break
					}
				}
				for q := p + uint64(s.size); q < e+uint64(j.sec.fileD); q++ {
					out[q] = j.pad
				}
			}
		}
		for _, g := range j.syms {
			s := r.sy(g)
			var rs []relRec
			if r.mark[g]&mFresh != 0 {
				rs = r.fr[g].rel
			} else {
				buf = r.baseRels(g, buf)
				rs = buf
			}
			if len(rs) == 0 {
				continue
			}
			p := uint64(int64(r.val[g]) + j.sec.fileD)
			r.apply(g, rs, r.val[g], out[p:p+uint64(s.size)])
		}
	}
	var wg sync.WaitGroup
	var bad failures
	ch := make(chan job, len(jobs))
	for _, j := range jobs {
		ch <- j
	}
	close(ch)
	for range r.workers {
		wg.Go(func() {
			defer bad.Catch()
			debug.SetPanicOnFault(true)
			for j := range ch {
				run(j)
			}
		})
	}
	wg.Wait()
	bad.Rethrow()
}

func (r *relinker) delta(va uint64) uint64 {
	for i := range r.sects {
		s := &r.sects[i]
		if va >= s.vaddr && va <= s.vaddr+s.length && s.vaddr != 0 {
			return s.segOff - s.segVaddr
		}
	}
	fail("address %#x is not in the previous binary", va)
	return 0
}

func (r *relinker) off(g uint32) uint64 { return r.fileOff(r.val[g]) }

func (r *relinker) fileOff(va uint64) uint64 { return uint64(int64(va) + r.secOf(va).fileD) }

func (r *relinker) fips(out []byte) {
	info := r.named["go:fipsinfo"]
	if info == 0 {
		return
	}
	h := hmac.New(sha256.New, make([]byte, 32))
	h.Write([]byte("go fips object v1\n"))
	for _, n := range []string{"text", "rodata", "noptrdata", "data"} {
		a, b := r.named["go:"+n+"fipsstart"], r.named["go:"+n+"fipsend"]
		x := r.off(a)
		y := x + r.val[b] - r.val[a]
		var t [8]byte
		binary.BigEndian.PutUint64(t[:], y-x)
		h.Write(t[:])
		h.Write(out[x:y])
	}
	h.Sum(out[r.off(info)+16:][:0])
}

func (r *relinker) header(out []byte) {
	n := r.info[4]
	copy(out[:n], r.base[:n])
	le := binary.LittleEndian
	le.PutUint64(out[24:], r.val[r.named[r.str(r.state.named[len(r.state.named)-1])+"\x01"]])
	phoff, shoff := le.Uint64(out[32:]), le.Uint64(out[40:])
	phn, shn := int(le.Uint16(out[56:])), int(le.Uint16(out[60:]))
	load := 0
	sec := map[uint64]*section{}
	for i := range r.sec {
		sec[r.sec[i].vaddr] = &r.sec[i]
	}
	for i := 0; i < phn; i++ {
		p := out[phoff+uint64(i)*56:]
		switch le.Uint32(p) {
		case 1:
			s := r.segs[load]
			mem := s[2]
			if load == 0 {
				d := s[1]
				s[0], s[1], s[2] = s[0]-d, 0, s[2]+d
				mem = s[2]
			}
			if load == 2 {
				mem = r.segMem
			}
			le.PutUint64(p[8:], s[1])
			le.PutUint64(p[16:], s[0])
			le.PutUint64(p[24:], s[0])
			le.PutUint64(p[32:], s[2])
			le.PutUint64(p[40:], mem)
			load++
		case 2:
			s := sec[le.Uint64(p[16:])]
			le.PutUint64(p[8:], uint64(int64(s.nvaddr)+s.fileD))
			le.PutUint64(p[16:], s.nvaddr)
			le.PutUint64(p[24:], s.nvaddr)
			le.PutUint64(p[32:], s.nlen)
			le.PutUint64(p[40:], s.nlen)
		}
	}
	for i := 1; i < shn; i++ {
		p := out[shoff+uint64(i)*64:]
		va := le.Uint64(p[16:])
		if va == 0 {
			if le.Uint32(p[4:]) == 3 {
				a, l := le.Uint64(p[24:]), le.Uint64(p[32:])
				le.PutUint64(p[24:], r.tail)
				copy(out[r.tail:], r.base[a:a+l])
			}
			continue
		}
		s := sec[va]
		if s == nil || s.seg == 0 && va < r.info[2] {
			continue
		}
		le.PutUint64(p[16:], s.nvaddr)
		le.PutUint64(p[24:], uint64(int64(s.nvaddr)+s.fileD))
		le.PutUint64(p[32:], s.nlen)
		if le.Uint64(p[48:]) == s.align {
			le.PutUint64(p[48:], s.nalign)
		}
	}
}
