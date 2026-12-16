//go:build unix

package relink

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math/bits"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

type symRec struct {
	val, size, rel uint32
	li             uint32
	obj            uint16
	align          uint8
	decl           uint8
	kind           uint8
	flag, flag2    uint8
	attr           uint8
}

const (
	own   = 1 << 31
	noObj = 1<<16 - 1
)

func (s *symRec) linkers() bool { return s.li&own != 0 }

func (s *symRec) home() int {
	if s.obj == noObj {
		return -1
	}
	return int(s.obj)
}

func (s *symRec) local() uint32 { return s.li &^ own }

const (
	aReach    = 1
	aSpecial  = 2
	aSub      = 4
	aAsm      = 8
	aSect     = 16
	aOuter    = 32
	aContains = 64
	aDcReach  = 128
)

type relRec struct {
	off  int32
	sym  uint32
	add  int32
	typ  uint16
	siz  uint8
	flag uint8
}

type sigRec struct{ name, typ uint64 }

type wideRel struct {
	relRec
	sig uint32
}

type objRec struct {
	lib, ndef, nh64, nh, nnd, nnr, entry, pkgStart, restStart, flags, files, nfile, pkgs, _, fp, _ uint64
}

type libRec struct{ pkg, file, internal, units uint64 }

type sectRec struct{ seg, name, vaddr, length, align, segVaddr, segOff, _ uint64 }

type state struct {
	consts
	toc  map[string][]byte
	syms []symRec
	objs []objRec
	libs []libRec

	pkgtab, fileidx, textp, textrec, fpool, funcnames, lists, listat, gotypes, orelat, subs, autolib, autoat, dynexp, mainTasks, rtTasks, mapinit, builtin, kindmap, relkind, iface, dupsym, dupat, dups []uint32
	typestr, named, files, info, rank, tkeys, rels, homes, xvars                                                                                                                                         []uint64
	relx                                                                                                                                                                                                 []wideRel
	sigs                                                                                                                                                                                                 []sigRec
	sects                                                                                                                                                                                                []sectRec
	strs                                                                                                                                                                                                 []byte
	kept, cold, first                                                                                                                                                                                    set
	h64, hash, byname                                                                                                                                                                                    table
	K, C, N, pkgEnd, defEnd                                                                                                                                                                              uint32
	nameOff                                                                                                                                                                                              []uint32
	funcs                                                                                                                                                                                                []uint32
}

type set struct {
	w []uint64
	r []uint32
}

func (s *set) has(i uint32) bool { return int(i/64) < len(s.w) && s.w[i/64]>>(i%64)&1 != 0 }
func (s *set) rank(i uint32) uint32 {
	return s.r[i/64] + uint32(bits.OnesCount64(s.w[i/64]&(1<<(i%64)-1)))
}

func (s *set) at(n uint32) uint32 {
	i := sort.Search(len(s.r), func(i int) bool { return s.r[i] > n }) - 1
	w := s.w[i]
	for range n - s.r[i] {
		w &= w - 1
	}
	return uint32(i)*64 + uint32(bits.TrailingZeros64(w))
}

type table struct {
	at, lo, v []uint32
	hi        []uint16
}

func (t *table) get(k uint64) uint32 {
	if len(t.lo) == 0 {
		return 0
	}
	b := k >> (64 - uint(bits.Len(uint(len(t.at)))-1))
	for i := t.at[b]; i < t.at[b+1]; i++ {
		if t.lo[i] == uint32(k) && t.hi[i] == uint16(k>>32) {
			return t.v[i]
		}
	}
	return 0
}

func view[T any](b []byte) []T {
	var z T
	n := len(b) / int(unsafe.Sizeof(z))
	if n == 0 {
		return nil
	}
	return unsafe.Slice((*T)(unsafe.Pointer(&b[0])), n)
}

const (
	stateMagic = "vxstate2"
	stateHead  = 4096
)

func loadState(m *maps, name string) (*state, error) {
	b, err := m.file(name, syscall.PROT_READ|syscall.PROT_WRITE)
	if err != nil {
		return nil, err
	}
	le := binary.LittleEndian
	if len(b) < stateHead || string(b[:8]) != stateMagic || le.Uint64(b[16:]) != uint64(len(b)) || crc32.Checksum(b[32:stateHead], castagnoli()) != le.Uint32(b[28:]) {
		return nil, fmt.Errorf("not a state file")
	}
	s := &state{toc: map[string][]byte{}}
	for i := range le.Uint64(b[8:]) {
		e := b[40+32*i:]
		off, l := le.Uint64(e[16:]), le.Uint64(e[24:])
		s.toc[strings.TrimRight(string(e[:16]), "\x00")] = b[off : off+l : off+l]
	}
	u32 := func(n string) []uint32 { return view[uint32](s.toc[n]) }
	u64 := func(n string) []uint64 { return view[uint64](s.toc[n]) }
	numbers := func(n string) set { return set{u64(n + ".w"), u32(n + ".r")} }
	lookup := func(n string) table {
		return table{u32(n + ".at"), u32(n + ".lo"), u32(n + ".v"), view[uint16](s.toc[n+".hi"])}
	}
	s.syms, s.objs, s.libs = view[symRec](s.toc["syms"]), view[objRec](s.toc["objs"]), view[libRec](s.toc["libs"])
	s.pkgtab, s.fileidx, s.textp, s.textrec, s.fpool, s.funcnames = u32("pkgtab"), u32("fileidx"), u32("textp"), u32("frec"), u32("fpool"), u32("fname")
	s.lists, s.listat, s.gotypes, s.orelat, s.subs, s.iface = u32("lists"), u32("listat"), u32("gotypes"), u32("orelat"), u32("subs"), u32("iface")
	s.autolib, s.autoat, s.dynexp, s.mapinit = u32("autolib"), u32("autoat"), u32("dynexp"), u32("mapinit")
	s.mainTasks, s.rtTasks, s.builtin, s.kindmap, s.relkind = u32("main.inittasks"), u32("runtime.inittas"), u32("builtin"), u32("kindmap"), u32("relkind")
	s.typestr, s.named, s.homes, s.xvars = u64("typestr"), u64("named"), u64("homes"), u64("xvars")
	s.dupsym, s.dupat, s.dups = u32("dupsym"), u32("dupat"), u32("dups")
	s.files, s.info, s.rank, s.tkeys, s.rels = u64("files"), u64("info"), u64("rank"), u64("tkeys"), u64("rels")
	s.relx, s.sigs, s.sects, s.strs = view[wideRel](s.toc["relx"]), view[sigRec](s.toc["sigs"]), view[sectRec](s.toc["sects"]), s.toc["strs"]
	s.kept, s.cold, s.first = numbers("kept"), numbers("cold"), numbers("new")
	s.h64, s.hash, s.byname = lookup("h64"), lookup("hash"), lookup("byname")
	if !s.set(u32("consts")) || len(s.info) != 25 {
		return nil, fmt.Errorf("state of another linker")
	}
	s.N, s.K, s.C, s.pkgEnd, s.defEnd = uint32(s.info[0]), uint32(s.info[18]), uint32(s.info[19]), uint32(s.info[20]), uint32(s.info[21])
	s.funcs, s.nameOff = make([]uint32, s.K+s.C+1), make([]uint32, s.K+s.C+1)
	for i, g := range s.textp {
		s.funcs[g] = s.textrec[i]
	}
	for i := 0; i < len(s.funcnames); i += 2 {
		s.nameOff[s.funcnames[i]] = s.funcnames[i+1] + 1
	}
	return s, nil
}

var (
	castagnoliOnce  sync.Once
	castagnoliTable *crc32.Table
)

func castagnoli() *crc32.Table {
	castagnoliOnce.Do(func() { castagnoliTable = crc32.MakeTable(crc32.Castagnoli) })
	return castagnoliTable
}

func checkSums(m *maps, name string, base []byte, s *state) func() string {
	why := ""
	raw, err := m.file(name, syscall.PROT_READ)
	if err != nil {
		why = err.Error()
		return func() string { return why }
	}
	var bad failures
	done := make(chan struct{})
	go func() {
		defer bad.Done(func() { close(done) })
		debug.SetPanicOnFault(true)
		switch {
		case crc32.Checksum(raw[stateHead:], castagnoli()) != binary.LittleEndian.Uint32(raw[24:]):
			why = "the state is damaged"
		case uint64(len(base)) != s.info[23] || uint64(crc32.Checksum(base, castagnoli())) != s.info[24]:
			why = "the state belongs to another binary"
		}
	}()
	return func() string {
		<-done
		if bad.failed() {
			return "the state or the previous binary cannot be read"
		}
		return why
	}
}

func (s *state) str(r uint64) string {
	n, o := r&0xffffff, r>>24
	if n == 0 {
		return ""
	}
	return unsafe.String(&s.strs[o], int(n))
}

func nameHash(s string, v int) uint64 {
	h := uint64(14695981039346656037) ^ uint64(v)*0x9e3779b97f4a7c15
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * 1099511628211
	}
	return mix(h)
}

func mix(h uint64) uint64 {
	h ^= h >> 29
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 32
	return h
}
