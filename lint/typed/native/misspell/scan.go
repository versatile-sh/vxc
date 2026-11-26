package misspell

import "math/bits"

const maxScanRun = 64

var foldTable = func() (t [256]byte) {
	for c := 'a'; c <= 'z'; c++ {
		t[c], t[c-'a'+'A'] = byte(c), byte(c)
	}
	for c := '0'; c <= '9'; c++ {
		t[c] = byte(c)
	}
	t['\''] = '\''
	return t
}()

const (
	fnvOffset = 14695981039346656037
	fnvPrime  = 1099511628211
)

type gate struct {
	keys    []string
	slots   []uint64
	mask    uint64
	lengths uint64
}

func newGate(replacements []string) *gate {
	g := &gate{}
	for i := 0; i < len(replacements); i += 2 {
		if k := replacements[i]; wordBytes(k) && len(k) < maxScanRun {
			g.keys = append(g.keys, k)
			g.lengths |= 1 << len(k)
		}
	}
	size := uint64(1) << bits.Len(uint(2*len(g.keys)+1))
	g.slots, g.mask = make([]uint64, size), size-1
	for i, k := range g.keys {
		h := hashWord(k)
		s := h & g.mask
		for g.slots[s] != 0 {
			s = (s + 1) & g.mask
		}
		g.slots[s] = h>>32<<32 | uint64(i+1)
	}
	return g
}

func wordBytes(k string) bool {
	for i := range len(k) {
		if c := foldTable[k[i]]; c == 0 || c != k[i] {
			return false
		}
	}
	return true
}

func hashWord(k string) uint64 {
	h := uint64(fnvOffset)
	for i := range len(k) {
		h = (h ^ uint64(k[i])) * fnvPrime
	}
	return mix(h)
}

func mix(h uint64) uint64 { return h ^ h>>29 }

func (g *gate) has(run []byte, h uint64) bool {
	for s := h & g.mask; ; s = (s + 1) & g.mask {
		e := g.slots[s]
		if e == 0 {
			return false
		}
		if e>>32 == h>>32 && equalFolded(run, g.keys[e&0xffffffff-1]) {
			return true
		}
	}
}

func equalFolded(run []byte, key string) bool {
	if len(run) != len(key) {
		return false
	}
	for i, b := range run {
		if foldTable[b] != key[i] {
			return false
		}
	}
	return true
}

func (g *gate) flagged(src []byte, emit func(start, end, line int)) {
	n, start, line := len(src), 0, 1
	hit := false
	for i := 0; i < n; {
		if foldTable[src[i]] != 0 {
			from, h := i, uint64(fnvOffset)
			for i < n {
				c := foldTable[src[i]]
				if c == 0 {
					break
				}
				h = (h ^ uint64(c)) * fnvPrime
				i++
			}
			if l := i - from; l >= maxScanRun || l < 64 && g.lengths>>l&1 != 0 && g.has(src[from:i], mix(h)) {
				hit = true
			}
			continue
		}
		switch src[i] {
		case '\n':
			if hit {
				emit(start, i+1, line)
				hit = false
			}
			start, line = i+1, line+1
		case '\\':
			hit = hit || i+1 < n && src[i+1] >= 'a' && src[i+1] <= 'z'
		case '@':
			hit = true
		case ':':
			hit = hit || i+2 < n && src[i+1] == '/' && src[i+2] == '/'
		}
		i++
	}
	if hit {
		emit(start, n, line)
	}
}
