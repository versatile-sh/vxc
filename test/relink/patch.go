//go:build unix

// Package relink makes the binary that a full link of changed packages would make, from the previous binary and the state
// that the full link saved. It writes the same bytes as the linker or says why a full link is needed.
package relink

import (
	"encoding/binary"
	"fmt"
	stdmaps "maps"
	"math"
	"os"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"syscall"

	"github.com/versatile-sh/vxc/kit/safe"
)

// NeedFullError is the reason why a change cannot be patched and the package needs a full link.
type NeedFullError string

// Error returns the reason.
func (e NeedFullError) Error() string { return "full link needed: " + string(e) }

// Request names the state and the binary of the last full link, the archives that changed since, by import path, and
// the binary to write. Workers bounds the goroutines that write it.
type Request struct {
	State, Base, Output string
	Changed             map[string]string
	Workers             int
	// Step, when set, is told the name of every step that ended.
	Step func(name string)
}

type failures struct{ safe.Guard }

func (f *failures) failed() (failed bool) {
	defer func() { failed = recover() != nil }()
	f.Rethrow()
	return false
}

func par(fs ...func()) {
	var wg sync.WaitGroup
	var bad failures
	for _, f := range fs {
		wg.Go(func() {
			defer bad.Catch()
			debug.SetPanicOnFault(true)
			f()
		})
	}
	wg.Wait()
	bad.Rethrow()
}

// Patch writes the binary of q and names the kinds of change it handled, in order. A NeedFullError error says why it could not, and
// then no output is left behind.
func Patch(q Request) (kinds []string, err error) {
	m := &maps{}
	defer m.close()
	defer debug.SetPanicOnFault(debug.SetPanicOnFault(true))
	defer func() {
		if e := recover(); e != nil {
			if pe, ok := e.(safe.PanicError); ok {
				e = pe.Value
			}
			reason, ok := e.(NeedFullError)
			if !ok {
				reason = NeedFullError(strings.Clone(fmt.Sprintf("internal error: %v", e)))
			}
			err = reason
		}
		if err != nil {
			kinds = nil
			_ = os.Remove(q.Output)
		}
	}()
	if q.Step == nil {
		q.Step = func(string) {}
	}
	return relink(m, q), nil
}

type maps struct{ all [][]byte }

func (m *maps) close() {
	for _, b := range m.all {
		_ = syscall.Munmap(b)
	}
	m.all = nil
}

func (m *maps) file(name string, prot int) ([]byte, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if fi.Size() == 0 || fi.Size() > math.MaxInt32*64 {
		return nil, fmt.Errorf("%s: %d bytes", name, fi.Size())
	}
	b, err := syscall.Mmap(int(f.Fd()), 0, int(fi.Size()), prot, syscall.MAP_PRIVATE)
	if err == nil {
		m.all = append(m.all, b)
	}
	return b, err
}

func relink(m *maps, q Request) []string {
	step, outFile := q.Step, q.Output
	st, err := loadState(m, q.State)
	if err != nil {
		fail("state: %v", err)
	}
	base, err := m.file(q.Base, syscall.PROT_READ)
	if err != nil {
		fail("previous binary: %v", err)
	}
	sound := checkSums(m, q.State, base, st)
	defer sound()
	r := &relinker{state: st, maps: m, base: base, fr: map[uint32]*fresh{}, ch: map[int]*changed{}, open: map[string][]*obj{}, names: map[string]uint32{},
		pkgs: map[string]int{}, newh64: map[uint64]uint32{}, newh: map[uint64]uint32{}, tkey: map[uint32]uint64{}, over: map[uint32][]byte{}, named: map[string]uint32{}, gc: map[uint32][]uint32{},
		orel: map[uint32]int{}, has: map[uint32]int{}, hard: map[uint32]bool{}, bases: make([]*obj, len(st.objs)), workers: max(1, q.Workers)}
	r.startIDs()
	for i := 0; i < len(st.named); i += 2 {
		n := st.str(st.named[i+1])
		if v := st.named[i] >> 32; v != 0 {
			n += string(rune(v))
		}
		r.named[n] = uint32(st.named[i])
	}
	for i := 0; i < len(st.orelat); i += 3 {
		r.orel[st.orelat[i]] = i
	}
	for i := len(r.objs) - 1; i >= 0; i-- {
		r.pkgs[r.str(r.libs[r.objs[i].lib].pkg)] = i
	}
	r.unreach = r.named["runtime.unreachableMethod\x02"]
	step("map")
	for _, n := range slices.Sorted(stdmaps.Keys(q.Changed)) {
		r.change(prefix(n), q.Changed[n])
	}
	r.fingerprints()
	r.number()
	for _, f := range r.freshList() {
		r.fill(f)
	}
	r.ifaceMarks()
	step("number")
	r.reach()
	r.settle()
	step("reach")
	r.inittasks()
	r.text()
	r.nosplit()
	r.data()
	kinds := r.kinds()
	step("order")
	p := r.pclnSize()
	step("pclnsize")
	r.textLo, r.textHi = r.textEnd()
	n := r.textHi - r.textLo
	r.sy(p.find).size = uint32(4*((n+4095)/4096) + (n+255)/256)
	nd := int(r.listat[2*r.SDATA+1])
	r.gcmask("runtime.gcdata", r.SDATA, 0, r.SDATAFIPSSTART, r.SDATAFIPS, r.SDATAFIPSEND, r.SDATAEND)
	r.gcmask("runtime.gcbss", r.SBSS, nd)
	r.place()
	for i := range r.sec {
		if r.sec[i].nm != ".tbss" {
			r.order = append(r.order, &r.sec[i])
		}
	}
	slices.SortStableFunc(r.order, func(a, b *section) int {
		if a.nvaddr < b.nvaddr {
			return -1
		}
		if a.nvaddr > b.nvaddr {
			return 1
		}
		return 0
	})
	step("place")
	d := r.segs[2]
	r.tail = rnd(d[1]+d[2], r.info[3])
	size := r.tail + r.tailLen()
	out, err := syscall.Mmap(-1, 0, int(size), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		fail("memory: %v", err)
	}
	m.all = append(m.all, out)
	r.textmap()
	par(func() { r.write(out) }, func() { r.pclnWrite(out, p) })
	r.moduledata(out, p)
	r.header(out)
	step("write")
	r.fips(out)
	step("fips")
	if r.badRel != "" {
		fail("%s", r.badRel)
	}
	if why := sound(); why != "" {
		fail("%s", why)
	}
	os.Remove(outFile)
	f, err := os.OpenFile(outFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o777)
	if err != nil {
		fail("output: %v", err)
	}
	if _, err := f.Write(out); err != nil {
		fail("output: %v", err)
	}
	if err := f.Close(); err != nil {
		fail("output: %v", err)
	}
	step("file")
	return kinds
}

func (r *relinker) tailLen() uint64 {
	le := binary.LittleEndian
	shoff, shn := le.Uint64(r.base[40:]), int(le.Uint16(r.base[60:]))
	for i := 1; i < shn; i++ {
		p := r.base[shoff+uint64(i)*64:]
		if le.Uint64(p[16:]) == 0 && le.Uint32(p[4:]) == 3 {
			return le.Uint64(p[32:])
		}
	}
	fail("previous binary has no section names")
	return 0
}

func (r *relinker) freshList() []*fresh {
	out := make([]*fresh, 0, len(r.fr))
	for _, f := range r.fr {
		out = append(out, f)
	}
	return out
}

func (r *relinker) ifaceMarks() {
	n := map[uint32]int{}
	for _, s := range r.iface {
		n[r.id(s)]++
	}
	count := func(o *obj, syms []uint32, res func(symRef) uint32, by int) {
		for li := range syms {
			if o.sym(uint32(li)).flag2()&f2UsedInIface != 0 {
				n[syms[li]] += by
			}
		}
		o.refFlags(func(s symRef, _, f2 uint8) {
			if f2&f2UsedInIface != 0 {
				n[res(s)] += by
			}
		})
	}
	for k, c := range r.ch {
		count(c.old, c.was, r.oldResolver(k, c), -1)
		count(c.o, c.syms, func(s symRef) uint32 { return r.resolve(k, c.o, s) }, 1)
	}
	for g, c := range n {
		if c > 0 {
			r.mark[g] |= mIface
		} else if c < 0 {
			fail("interface marks do not add up")
		}
	}
}

func (r *relinker) nosplit() {
	const limit, call, cycle = 800 - 8, 8, 1<<15 - 1
	any := false
	for g := range r.fr {
		if s := r.sy(g); r.mark[g]&mReach != 0 && r.isText(s.kind) && s.flag&fNoSplit != 0 {
			any = true
		}
	}
	if !any {
		return
	}
	morestack := r.named["runtime.morestack\x01"]
	height := make([]int16, len(r.mark))
	seen := make([]bool, len(r.mark))
	var check func(g uint32) int
	compute := func(g uint32) int {
		if g == morestack {
			return 0
		}
		s := r.sy(g)
		fr := r.frec2(g)
		if s.home() < 0 || fr == nil || fr[3]>>16 == 0 {
			return 0
		}
		if s.flag&fNoSplit == 0 {
			return call
		}
		pcsp := r.pcBytes(fr[9])
		most, local := 0, 0
		rs, _ := r.edges(g)
		ri := 0
		val, pc := int64(-1), uint64(0)
		for first := true; len(pcsp) > 0; first = false {
			d, n := binary.Varint(pcsp)
			if n <= 0 || d == 0 && !first {
				break
			}
			val += d
			pcsp = pcsp[n:]
			u, n := binary.Uvarint(pcsp)
			if n <= 0 {
				fail("stack table of %s", r.nameOf(g))
			}
			pcsp = pcsp[n:]
			pc += u
			local = max(local, int(val))
			for ; ri < len(rs) && uint64(rs[ri].off) < pc; ri++ {
				switch uint32(rs[ri].typ) {
				case r.R_CALL:
					most = max(most, int(val)+call+check(rs[ri].sym))
				case r.R_CALLIND:
					most = max(most, int(val)+call+call)
				}
			}
		}
		return max(most, local)
	}
	check = func(g uint32) int {
		if seen[g] {
			return int(height[g])
		}
		seen[g] = true
		height[g] = cycle
		h := min(compute(g), cycle)
		height[g] = int16(h)
		return h
	}
	for _, g := range r.textp {
		if r.sy(g).flag&fNoSplit != 0 && check(g) > limit {
			fail("a chain of functions without stack check gets too deep at %s", r.nameOf(g))
		}
	}
}

func (r *relinker) pcBytes(g uint32) []byte {
	if g == 0 {
		return nil
	}
	if r.mark[g]&mFresh != 0 {
		return r.fr[g].data
	}
	s := r.sy(g)
	if s.attr&aReach == 0 {
		return r.dataOf(g)
	}
	o := r.baseOff(uint64(r.sy(r.named["runtime.pctab"]).val)) + uint64(s.val)
	return r.base[o : o+uint64(s.size)]
}

func (r *relinker) inittasks() {
	for g, f := range r.fr {
		if !strings.HasSuffix(f.name, "..inittask") {
			continue
		}
		if !r.known(g) {
			fail("new initialisation task %s", f.name)
		}
	}
	for k, c := range r.ch {
		find := func(o *obj) (uint32, bool) {
			for i := 0; i < o.nalldef(); i++ {
				if strings.HasSuffix(o.name(uint32(i)), "..inittask") {
					return uint32(i), true
				}
			}
			return 0, false
		}
		a, x := find(c.old)
		b, y := find(c.o)
		if x != y {
			fail("initialisation task appeared or vanished")
		}
		if !x {
			continue
		}
		if c.old.sym(a).size() != c.o.sym(b).size() {
			fail("init functions of %s added or removed", r.str(r.libs[r.objs[k].lib].pkg))
		}
		deps := func(o *obj, li uint32, res func(symRef) uint32) []uint32 {
			var out []uint32
			for _, q := range o.relocs(li) {
				if uint32(q.typ) == r.R_INITORDER {
					out = append(out, res(q.sref))
				}
			}
			slices.Sort(out)
			return out
		}
		if !slices.Equal(deps(c.old, a, r.oldResolver(k, c)), deps(c.o, b, func(s symRef) uint32 { return r.resolve(k, c.o, s) })) {
			fail("initialisation order of %s changed", r.str(r.libs[r.objs[k].lib].pkg))
		}
	}
	g := uint32(r.info[12])
	if g == 0 {
		return
	}
	var l []uint32
	same := true
	for _, t := range r.mainTasks {
		s := r.sy(t)
		was := s.size > 8
		if f := r.fr[t]; f != nil {
			was = f.old.size > 8
		}
		if was != (s.size > 8) {
			same = false
		}
		if s.size > 8 {
			l = append(l, t)
		}
	}
	if same {
		return
	}
	s := r.sy(g)
	f := &fresh{g: g, name: "go:main.inittasks", data: make([]byte, 8*len(l)), key: r.defKey(g), old: *s}
	for i, t := range l {
		f.rel = append(f.rel, relRec{off: int32(8 * i), sym: t, typ: uint16(r.R_ADDR), siz: 8})
		if r.mark[t]&mReach == 0 {
			fail("initialisation task came into use")
		}
	}
	f.sig = make([]uint32, len(f.rel))
	s.size = uint32(8 * len(l))
	r.fr[g] = f
	r.mark[g] |= mFresh
}

func (r *relinker) textmap() {
	g := r.named["runtime.textsectionmap"]
	if g == 0 || r.sy(g).size != 24 {
		fail("table of text sections")
	}
	b := make([]byte, 24)
	binary.LittleEndian.PutUint64(b[8:], r.sec[0].nlen)
	r.over[g] = b
}

func (r *relinker) moduledata(out []byte, p *pcln) {
	md := uint32(r.info[7])
	d := out[r.off(md):]
	le := binary.LittleEndian
	put := func(o int, v uint64) { le.PutUint64(d[o:], v) }
	sl := func(o int, n uint64) { put(o+8, n); put(o+16, n) }
	sz := func(g uint32) uint64 { return uint64(r.sy(g).size) }
	if r.info[13] != 304 || r.info[14] != 320 || r.info[15] != 328 {
		fail("module data has another layout")
	}
	sl(8, sz(p.name))
	sl(32, sz(p.cu)/4)
	sl(56, sz(p.file))
	sl(80, sz(p.pc))
	sl(104, sz(p.tab))
	sl(128, uint64(len(p.funcs)+1))
	last := p.funcs[len(p.funcs)-1]
	put(160, r.val[p.funcs[0]])
	put(168, r.val[last]+sz(last))
	star := r.named["type:*"]
	n := uint64(8)
	l := r.list[r.STYPE]
	i := 0
	for ; i < len(l); i++ {
		s := r.sy(l[i])
		if l[i] == star {
			continue
		}
		if s.linkers() || s.flag2&f2Itab != 0 || s.flag&fTypelink == 0 {
			break
		}
		n = rnd(n, r.symalign(s)) + uint64(s.size)
	}
	put(304, n)
	for ; i < len(l); i++ {
		s := r.sy(l[i])
		if !s.linkers() && s.flag2&f2Itab != 0 {
			n = rnd(n, r.symalign(s))
			break
		}
		n = rnd(n, r.symalign(s)) + uint64(s.size)
	}
	put(320, n)
	n = 0
	for ; i < len(l); i++ {
		s := r.sy(l[i])
		n = rnd(n, r.symalign(s)) + uint64(s.size)
	}
	put(328, n)
	if g := uint32(r.info[12]); g != 0 {
		sl(448, sz(g)/8)
	}
}

func (r *relinker) oldResolver(k int, c *changed) func(symRef) uint32 {
	b := &r.objs[k]
	old := c.was
	return func(s symRef) uint32 {
		switch s.pkg {
		case pkgHashed64:
			return old[int(s.idx)+c.old.ndef]
		case pkgHashed:
			return old[int(s.idx)+c.old.ndef+c.old.nh64]
		case pkgNone:
			return old[int(s.idx)+c.old.ndef+c.old.nh64+c.old.nh]
		case pkgBuiltin:
			return r.builtin[s.idx]
		case pkgSelf:
			return old[s.idx]
		}
		q := &r.objs[r.pkgtab[b.pkgs+uint64(s.pkg)]]
		return r.id(uint32(q.pkgStart) + s.idx)
	}
}
