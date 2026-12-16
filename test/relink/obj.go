//go:build unix

package relink

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

type obj struct {
	b   []byte
	fp  uint64
	flg uint32
	o   [19]uint32

	ndef, nh64, nh, nnd, nnr int
}

const (
	blkAutolib = iota
	blkPkgIdx
	blkFile
	blkSymdef
	blkHashed64def
	blkHasheddef
	blkNonpkgdef
	blkNonpkgref
	blkRefFlags
	blkHash64
	blkHash
	blkRelocIdx
	blkAuxIdx
	blkDataIdx
	blkReloc
	blkAux
	blkData
	blkRefName
	blkEnd
)

const (
	pkgNone     = 1<<31 - 1
	pkgHashed64 = pkgNone - 1
	pkgHashed   = pkgNone - 2
	pkgBuiltin  = pkgNone - 3
	pkgSelf     = pkgNone - 4

	fDupok, fLocal, fTypelink, fLeaf, fNoSplit, fReflectMethod, fGoType              = 1, 2, 4, 8, 16, 32, 64
	f2UsedInIface, f2Itab, f2Dict, f2PkgInit, f2Linkname, f2LinknameStd, f2Wrap, f2W = 1, 2, 4, 8, 16, 32, 64, 128

	symSize, relocSize, auxSize, hashSize = 21, 23, 9, 16

	flagStd = 16
)

func le32(b []byte, o uint32) uint32 { return binary.LittleEndian.Uint32(b[o:]) }

func openObj(b []byte) (*obj, error) {
	if len(b) < 100 || string(b[:8]) != "\x00go120ld" {
		return nil, errors.New("not a Go object of the known format")
	}
	o := &obj{b: b, fp: binary.LittleEndian.Uint64(b[8:]), flg: le32(b, 16)}
	prev := uint32(0)
	for i := range o.o {
		o.o[i] = le32(b, 20+4*uint32(i))
		if o.o[i] < prev || int(o.o[i]) > len(b) {
			return nil, errors.New("object offsets out of order")
		}
		prev = o.o[i]
	}
	n := func(blk int) int { return int(o.o[blk+1]-o.o[blk]) / symSize }
	o.ndef, o.nh64, o.nh, o.nnd, o.nnr = n(blkSymdef), n(blkHashed64def), n(blkHasheddef), n(blkNonpkgdef), n(blkNonpkgref)
	all := uint32(o.nalldef())
	if (o.o[blkRelocIdx+1]-o.o[blkRelocIdx])/4 != all+1 || (o.o[blkAuxIdx+1]-o.o[blkAuxIdx])/4 != all+1 || (o.o[blkDataIdx+1]-o.o[blkDataIdx])/4 != all+1 {
		return nil, errors.New("object index tables have another size")
	}
	return o, nil
}

func (o *obj) nalldef() int { return o.ndef + o.nh64 + o.nh + o.nnd }

func (o *obj) strAt(off uint32) string {
	n, p := le32(o.b, off), le32(o.b, off+4)
	if n == 0 {
		return ""
	}
	s := o.b[p : p+n]
	return unsafe.String(&s[0], len(s))
}

type osym []byte

func (o *obj) sym(i uint32) osym {
	p := o.o[blkSymdef] + i*symSize
	return osym(o.b[p : p+symSize])
}
func (o *obj) name(i uint32) string { return o.strAt(o.o[blkSymdef] + i*symSize) }
func (s osym) abi() uint16          { return binary.LittleEndian.Uint16(s[8:]) }
func (s osym) typ() uint8           { return s[10] }
func (s osym) flag() uint8          { return s[11] }
func (s osym) flag2() uint8         { return s[12] }
func (s osym) size() uint32         { return binary.LittleEndian.Uint32(s[13:]) }
func (s osym) align() uint32        { return binary.LittleEndian.Uint32(s[17:]) }

func (o *obj) hash64(i int) uint64 {
	return binary.LittleEndian.Uint64(o.b[o.o[blkHash64]+uint32(i)*8:])
}
func (o *obj) hash(i int) []byte { p := o.o[blkHash] + uint32(i)*hashSize; return o.b[p : p+hashSize] }

func (o *obj) span(blk int, i uint32) (uint32, uint32) {
	p := o.o[blk] + i*4
	return le32(o.b, p), le32(o.b, p+4)
}

func (o *obj) data(i uint32) []byte {
	a, b := o.span(blkDataIdx, i)
	d := o.o[blkData]
	return o.b[d+a : d+b : d+b]
}

type symRef struct{ pkg, idx uint32 }

type oreloc struct {
	off  int32
	siz  uint8
	typ  uint16
	add  int64
	sref symRef
}

func (o *obj) relocs(i uint32) []oreloc {
	a, b := o.span(blkRelocIdx, i)
	out := make([]oreloc, b-a)
	for k := range out {
		r := o.b[o.o[blkReloc]+(a+uint32(k))*relocSize:]
		out[k] = oreloc{int32(binary.LittleEndian.Uint32(r)), r[4], binary.LittleEndian.Uint16(r[5:]), int64(binary.LittleEndian.Uint64(r[7:])), symRef{binary.LittleEndian.Uint32(r[15:]), binary.LittleEndian.Uint32(r[19:])}}
	}
	return out
}

const (
	auxGotype, auxFuncInfo, auxFuncdata                       = 0, 1, 2
	auxPcsp, auxPcfile, auxPcline, auxPcinline, auxPcdata     = 7, 8, 9, 10, 11
	pcdataInlTreeIndex, funcdataInlTree, fdArgsPtr, fdArgInfo = 2, 3, 0, 5
)

func (o *obj) auxs(i uint32, f func(t uint8, r symRef)) {
	a, b := o.span(blkAuxIdx, i)
	for k := a; k < b; k++ {
		r := o.b[o.o[blkAux]+k*auxSize:]
		f(r[0], symRef{binary.LittleEndian.Uint32(r[1:]), binary.LittleEndian.Uint32(r[5:])})
	}
}

func (o *obj) pkg(i int) string  { return o.strAt(o.o[blkPkgIdx] + uint32(i)*8) }
func (o *obj) nfile() int        { return int(o.o[blkFile+1]-o.o[blkFile]) / 8 }
func (o *obj) file(i int) string { return o.strAt(o.o[blkFile] + uint32(i)*8) }

type importRec struct {
	pkg string
	fp  uint64
}

func (o *obj) autolib() []importRec {
	n := (o.o[blkAutolib+1] - o.o[blkAutolib]) / 16
	out := make([]importRec, n)
	for i := range out {
		p := o.o[blkAutolib] + uint32(i)*16
		out[i] = importRec{o.strAt(p), binary.LittleEndian.Uint64(o.b[p+8:])}
	}
	return out
}

func (o *obj) refFlags(f func(r symRef, flag, flag2 uint8)) {
	for p := o.o[blkRefFlags]; p < o.o[blkRefFlags+1]; p += 10 {
		f(symRef{le32(o.b, p), le32(o.b, p+4)}, o.b[p+8], o.b[p+9])
	}
}

func openArchive(m *maps, name string) (out []*obj, foreign string, err error) {
	b, err := m.file(name, syscall.PROT_READ)
	if err != nil {
		return nil, "", err
	}
	if !bytes.HasPrefix(b, []byte("!<arch>\n")) {
		return nil, "", fmt.Errorf("%s: not an archive", name)
	}
	for p := 8; p+60 <= len(b); {
		nm := strings.TrimRight(string(b[p:p+16]), " ")
		n, err := strconv.Atoi(strings.TrimRight(string(b[p+48:p+58]), " "))
		if err != nil || p+60+n > len(b) {
			return nil, "", fmt.Errorf("%s: malformed archive", name)
		}
		mem := b[p+60 : p+60+n : p+60+n]
		p += 60 + n + n&1
		if nm == "__.PKGDEF" {
			continue
		}
		if nm == "dynimportfail" || nm == "preferlinkext" {
			foreign = nm
			continue
		}
		if len(nm) < 16 && !strings.HasSuffix(nm, ".o") && !strings.HasSuffix(nm, ".syso") {
			continue
		}
		if !bytes.HasPrefix(mem, []byte("go object ")) {
			foreign = nm
			continue
		}
		k := objStart(mem)
		if k < 0 {
			return nil, "", fmt.Errorf("%s: member %s has no object", name, nm)
		}
		o, err := openObj(mem[k:])
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w", name, err)
		}
		out = append(out, o)
	}
	return out, foreign, nil
}

func objStart(m []byte) int {
	p := bytes.IndexByte(m, '\n')
	for mark := 0; p >= 0 && p+2 < len(m); {
		if mark%2 == 0 && m[p+1] == '!' && m[p+2] == '\n' {
			return p + 3
		}
		if m[p+1] == '$' && m[p+2] == '$' {
			mark++
		}
		q := bytes.IndexByte(m[p+1:], '\n')
		if q < 0 {
			return -1
		}
		p += 1 + q
	}
	return -1
}
