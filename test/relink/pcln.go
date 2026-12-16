//go:build unix

package relink

import (
	"encoding/binary"
	"sort"
)

type pcln struct {
	funcs            []uint32
	recs             [][]uint32
	nameOff          []uint32
	names            []uint32
	nameLen          uint64
	cuOff            []uint32
	cus              []int
	cuMax            []uint32
	cuLen            uint32
	fileOff          []uint32
	fileList         []uint32
	fileLen          uint64
	pcOff            []uint32
	pcs              []uint32
	pcLen            uint64
	start            []uint32
	tabLen           uint64
	fd               []fdSym
	fdBase           []uint32
	inlOff           []uint32
	fdLen            uint64
	hdr, name, cu    uint32
	file, pc, tab, f uint32
	find             uint32
}

type fdSym struct {
	g     uint32
	fn    int32
	align uint8
	size  uint32
}

func (r *relinker) nameRef(g uint32) string {
	if f := r.fr[g]; f != nil && r.mark[g]&mFresh != 0 {
		return f.name
	}
	if n, ok := r.funcName(g); ok {
		return n
	}
	return r.nameOf(g)
}

func (r *relinker) fileName(id uint32) string {
	if n := len(r.files) / 2; int(id) >= n {
		s := r.newFiles[int(id)-n]
		if len(s) > 8 && s[:8] == "$GOROOT/" {
			fail("file of the Go installation in a changed package")
		}
		return s
	}
	return r.str(r.files[2*id+1])
}

func (r *relinker) cuFiles(k int) []uint32 {
	b := &r.objs[k]
	old := r.fileidx[b.files : b.files+b.nfile]
	c := r.ch[k]
	if c == nil {
		return old
	}
	out := make([]uint32, c.o.nfile())
	for i := range out {
		n := c.o.file(i)
		if i < len(old) && r.str(r.files[2*old[i]]) == n {
			out[i] = old[i]
			continue
		}
		if r.fileID == nil {
			r.fileID = map[string]uint32{}
			for j := 0; j < len(r.files)/2; j++ {
				r.fileID[r.str(r.files[2*j])] = uint32(j)
			}
		}
		id, ok := r.fileID[n]
		if !ok {
			id = uint32(len(r.files)/2 + len(r.newFiles))
			r.newFiles = append(r.newFiles, n)
			r.fileID[n] = id
		}
		out[i] = id
	}
	return out
}

func (r *relinker) pclnSize() *pcln {
	p := &pcln{}
	nm := len(r.mark)
	p.nameOff = make([]uint32, nm)
	p.pcOff = make([]uint32, nm)
	p.fdBase = make([]uint32, nm)
	cuIdx := make([]int32, len(r.objs)+1)
	units := make([][]uint32, len(r.objs)+1)
	for i := range cuIdx {
		cuIdx[i] = -1
	}
	p.funcs = make([]uint32, 0, len(r.textp))
	p.recs = make([][]uint32, 0, len(r.textp))
	for _, g := range r.textp {
		if r.sy(g).attr&aContains != 0 {
			continue
		}
		fr := r.frec2(g)
		if fr == nil {
			fail("function %s has no record", r.nameOf(g))
		}
		p.funcs = append(p.funcs, g)
		p.recs = append(p.recs, fr)
		if cu := fr[0]; cu != 0 && cuIdx[cu] < 0 {
			cuIdx[cu] = int32(len(p.cus))
			p.cus = append(p.cus, int(cu)-1)
			units[cu] = r.cuFiles(int(cu) - 1)
		}
	}
	p.cuMax = make([]uint32, len(p.cus))
	p.fileOff = make([]uint32, len(r.files)/2+len(r.newFiles))
	name := func(g uint32) {
		if p.nameOff[g] == 0 {
			p.nameOff[g] = uint32(p.nameLen) + 1
			p.names = append(p.names, g)
			p.nameLen += uint64(len(r.nameRef(g))) + 1
		}
	}
	p.pcLen = 1
	pc := func(g uint32) {
		if g != 0 && p.pcOff[g] == 0 {
			if n := r.sy(g).size; n != 0 {
				p.pcOff[g] = uint32(p.pcLen)
				p.pcs = append(p.pcs, g)
				p.pcLen += uint64(n)
			}
		}
	}
	p.start = make([]uint32, len(p.funcs))
	p.inlOff = make([]uint32, len(p.funcs))
	tab := uint64(len(p.funcs)*8 + 4)
	seen := make([]bool, nm)
	for i, fr := range p.recs {
		name(p.funcs[i])
		tab = rnd(tab, 8)
		p.start[i] = uint32(tab)
		tab += 44
		if fr[3]>>16 == 0 {
			continue
		}
		npc, nfd, nf, ni := fr[5], fr[6], fr[7], fr[8]
		body := fr[13:]
		fds := body[npc : npc+nfd]
		files := body[npc+nfd : npc+nfd+nf]
		inl := body[npc+nfd+nf : npc+nfd+nf+5*ni]
		cu := cuIdx[fr[0]]
		uf := units[fr[0]]
		file := func(l uint32) {
			if l+1 > p.cuMax[cu] {
				p.cuMax[cu] = l + 1
			}
			id := uf[l]
			if p.fileOff[id] == 0 {
				p.fileOff[id] = uint32(p.fileLen) + 1
				p.fileList = append(p.fileList, id)
				p.fileLen += uint64(len(r.fileName(id))) + 1
			}
		}
		for _, l := range files {
			file(l)
		}
		for k := uint32(0); k < ni; k++ {
			name(inl[5*k])
			file(inl[5*k+1])
		}
		pc(fr[9])
		pc(fr[10])
		pc(fr[11])
		for _, g := range body[:npc] {
			pc(g)
		}
		if ni > 0 {
			pc(fr[12])
			npc = max(npc, pcdataInlTreeIndex+1)
		}
		tab += uint64(npc)*4 + uint64(nfd)*4
		for j, g := range fds {
			if j == funcdataInlTree && ni > 0 {
				p.fd = append(p.fd, fdSym{fn: int32(i), align: 4, size: 16 * ni})
				continue
			}
			if g == 0 || seen[g] {
				continue
			}
			seen[g] = true
			s := r.sy(g)
			p.fd = append(p.fd, fdSym{g, -1, uint8(r.symalign(s)), s.size})
		}
	}
	p.tabLen = tab
	p.cuOff = make([]uint32, len(r.objs)+1)
	for i, k := range p.cus {
		p.cuOff[k+1] = p.cuLen
		p.cuLen += p.cuMax[i]
	}
	sort.SliceStable(p.fd, func(i, j int) bool { return p.fd[i].align > p.fd[j].align })
	for i := range p.fd {
		f := &p.fd[i]
		if f.size == 0 {
			fail("empty function data")
		}
		p.fdLen = rnd(p.fdLen, uint64(f.align))
		if f.g != 0 {
			p.fdBase[f.g] = uint32(p.fdLen)
		} else {
			p.inlOff[f.fn] = uint32(p.fdLen)
		}
		p.fdLen += uint64(f.size)
	}
	p.hdr, p.name, p.cu, p.file, p.pc, p.tab, p.f = r.named["runtime.pcheader"], r.named["runtime.funcnametab"], r.named["runtime.cutab"], r.named["runtime.filetab"], r.named["runtime.pctab"], r.named["runtime.functab"], r.named["go:func.*"]
	p.find = r.named["runtime.findfunctab"]
	size := func(g uint32, n uint64) {
		if g == 0 {
			fail("a table of the previous binary is missing")
		}
		r.sy(g).size = uint32(n)
	}
	size(p.name, rnd(p.nameLen, 8))
	size(p.cu, rnd(uint64(p.cuLen)*4, 8))
	size(p.file, rnd(p.fileLen, 8))
	size(p.pc, rnd(p.pcLen, 8))
	size(p.tab, rnd(p.tabLen, 8))
	size(p.f, rnd(p.fdLen, 8))
	if len(p.fd) > 0 {
		r.sy(p.f).align = log2(p.fd[0].align) + 1
	}
	return p
}

func log2(a uint8) uint8 {
	n := uint8(0)
	for a > 1 {
		a >>= 1
		n++
	}
	return n
}

func (r *relinker) textEnd() (lo, hi uint64) {
	va := rnd(r.info[2], funcAlign)
	first := true
	for _, g := range r.textp {
		s := r.sy(g)
		if s.attr&aSub != 0 {
			continue
		}
		a := uint64(funcAlign)
		if s.align != 0 && 1<<(s.align-1) > a {
			a = 1 << (s.align - 1)
		}
		va = rnd(va, a)
		if first {
			lo, first = va, false
		}
		hi = va + uint64(s.size)
		va += max(uint64(s.size), minFunc)
	}
	last := r.textp[len(r.textp)-1]
	if r.sy(last).attr&aSub != 0 {
		fail("C code at the end of the text")
	}
	return lo, hi
}

func (r *relinker) pclnWrite(out []byte, p *pcln) {
	le := binary.LittleEndian
	at := func(g uint32) []byte {
		o := r.off(g)
		return out[o : o+uint64(r.sy(g).size)]
	}
	h := at(p.hdr)
	copy(h, r.base[r.baseOff(uint64(r.syms[p.hdr].val)):][:8])
	le.PutUint64(h[8:], uint64(len(p.funcs)))
	le.PutUint64(h[16:], uint64(len(p.fileList)))
	le.PutUint64(h[24:], 0)
	for i, g := range []uint32{p.name, p.cu, p.file, p.pc, p.tab} {
		le.PutUint64(h[32+8*i:], r.val[g]-r.val[p.hdr])
	}
	par(
		func() {
			d := at(p.name)
			for _, g := range p.names {
				copy(d[p.nameOff[g]-1:], r.nameRef(g))
			}
		},
		func() {
			d := at(p.cu)
			o := 0
			for i, k := range p.cus {
				uf := r.cuFiles(k)
				for j := uint32(0); j < p.cuMax[i]; j++ {
					le.PutUint32(d[o:], p.fileOff[uf[j]]-1)
					o += 4
				}
			}
			d = at(p.file)
			for _, id := range p.fileList {
				copy(d[p.fileOff[id]-1:], r.fileName(id))
			}
		},
		func() {
			d := at(p.pc)
			old := r.base[r.baseOff(uint64(r.syms[p.pc].val)):]
			for _, g := range p.pcs {
				if r.mark[g]&mFresh != 0 {
					copy(d[p.pcOff[g]:], r.fr[g].data)
				} else {
					s := r.sy(g)
					if s.attr&aReach == 0 {
						copy(d[p.pcOff[g]:], r.dataOf(g))
						continue
					}
					copy(d[p.pcOff[g]:], old[s.val:s.val+s.size])
				}
			}
		},
		func() { r.functab(at(p.tab), p) },
		func() {
			d := at(p.f)
			old := r.base[r.baseOff(uint64(r.syms[p.f].val)):]
			var buf []relRec
			for i := range p.fd {
				f := &p.fd[i]
				if f.g == 0 {
					fr := p.recs[f.fn]
					inl := fr[13+fr[5]+fr[6]+fr[7]:]
					q := d[p.inlOff[f.fn]:]
					for k := uint32(0); k < fr[8]; k++ {
						x := inl[5*k:]
						q[16*k] = uint8(x[3])
						le.PutUint32(q[16*k+4:], p.nameOff[x[0]]-1)
						le.PutUint32(q[16*k+8:], x[2])
						le.PutUint32(q[16*k+12:], x[4])
					}
					continue
				}
				s := r.sy(f.g)
				o := p.fdBase[f.g]
				q := d[o : o+f.size : o+f.size]
				var rs []relRec
				if r.mark[f.g]&mFresh != 0 {
					copy(q, r.fr[f.g].data)
					rs = r.fr[f.g].rel
				} else {
					copy(q, old[s.val:s.val+s.size])
					buf = r.baseRels(f.g, buf)
					rs = buf
				}
				if len(rs) != 0 {
					r.apply(f.g, rs, 0, q)
				}
			}
		},
		func() { r.findfunc(at(p.find), p) },
	)
}

func (r *relinker) functab(d []byte, p *pcln) {
	le := binary.LittleEndian
	text := r.sec[0].nvaddr
	for i, g := range p.funcs {
		fr := p.recs[i]
		e := uint32(r.val[g] - text)
		le.PutUint32(d[8*i:], e)
		le.PutUint32(d[8*i+4:], p.start[i])
		q := d[p.start[i]:]
		le.PutUint32(q, e)
		le.PutUint32(q[4:], p.nameOff[g]-1)
		le.PutUint32(q[8:], fr[1])
		le.PutUint32(q[12:], fr[4])
		npc, nfd, ni := uint32(0), uint32(0), uint32(0)
		valid := fr[3]>>16 != 0
		if valid {
			npc, nfd, ni = fr[5], fr[6], fr[8]
			le.PutUint32(q[16:], p.pcOff[fr[9]])
			le.PutUint32(q[20:], p.pcOff[fr[10]])
			le.PutUint32(q[24:], p.pcOff[fr[11]])
		}
		n := npc
		if ni > 0 {
			n = max(n, pcdataInlTreeIndex+1)
		}
		le.PutUint32(q[28:], n)
		cu := ^uint32(0)
		if fr[0] != 0 {
			cu = p.cuOff[fr[0]]
		}
		le.PutUint32(q[32:], cu)
		le.PutUint32(q[36:], fr[2])
		q[40], q[41], q[43] = uint8(fr[3]), uint8(fr[3]>>8), uint8(nfd)
		if !valid {
			continue
		}
		q = q[44:]
		for j := uint32(0); j < npc; j++ {
			le.PutUint32(q[4*j:], p.pcOff[fr[13+j]])
		}
		if ni > 0 {
			le.PutUint32(q[4*pcdataInlTreeIndex:], p.pcOff[fr[12]])
		}
		q = q[4*n:]
		for j := uint32(0); j < nfd; j++ {
			v := ^uint32(0)
			if x := fr[13+npc+j]; j == funcdataInlTree && ni > 0 {
				v = p.inlOff[i]
			} else if x != 0 {
				v = p.fdBase[x]
			}
			le.PutUint32(q[4*j:], v)
		}
	}
	last := p.funcs[len(p.funcs)-1]
	le.PutUint32(d[8*len(p.funcs):], uint32(r.val[last]-text)+r.sy(last).size)
}

func (r *relinker) findfunc(d []byte, p *pcln) {
	const sub, nsub = 256, 16
	lo, hi := r.textLo, r.textHi
	n := (hi - lo + sub - 1) / sub
	idx := make([]int32, n)
	for i := range idx {
		idx[i] = 0x7fffffff
	}
	for i, g := range p.funcs {
		a, b := r.val[g], hi
		if i+1 < len(p.funcs) {
			b = r.val[p.funcs[i+1]]
		}
		x := int32(i)
		for ; a < b; a += sub {
			if k := (a - lo) / sub; idx[k] > x {
				idx[k] = x
			}
		}
		if k := (b - 1 - lo) / sub; idx[k] > x {
			idx[k] = x
		}
	}
	le := binary.LittleEndian
	for i := uint64(0); i*nsub < n; i++ {
		b := idx[i*nsub]
		le.PutUint32(d[i*(4+nsub):], uint32(b))
		for j := uint64(0); j < nsub && i*nsub+j < n; j++ {
			v := idx[i*nsub+j]
			if v == 0x7fffffff || v-b >= 256 {
				r.bad(p.find, &relRec{})
				return
			}
			d[i*(4+nsub)+4+j] = uint8(v - b)
		}
	}
}
