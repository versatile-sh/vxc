package load

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"sync"

	"github.com/versatile-sh/vxc/kit/cache"
)

const indexMagic = "vxc-load-index-1\n"

type indexEntry struct {
	fp  cache.Key
	val []byte
}

type index struct {
	path string
	mu   sync.Mutex
	disk map[cache.Key]indexEntry
	new  map[cache.Key]indexEntry
}

func openIndex(dir string) *index {
	if dir == "" {
		return nil
	}
	path := filepath.Join(dir, "load-index-v1")
	return &index{path: path, disk: readIndexFile(path), new: map[cache.Key]indexEntry{}}
}

func readIndexFile(path string) map[cache.Key]indexEntry {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil || !bytes.HasPrefix(data, []byte(indexMagic)) || len(data) < len(indexMagic)+sha256.Size {
		return map[cache.Key]indexEntry{}
	}
	body, sum := data[len(indexMagic):len(data)-sha256.Size], data[len(data)-sha256.Size:]
	if h := sha256.Sum256(data[:len(data)-sha256.Size]); !bytes.Equal(h[:], sum) {
		return map[cache.Key]indexEntry{}
	}
	m := map[cache.Key]indexEntry{}
	for len(body) > 0 {
		if len(body) < 2*sha256.Size {
			return map[cache.Key]indexEntry{}
		}
		var id cache.Key
		var e indexEntry
		copy(id[:], body)
		copy(e.fp[:], body[sha256.Size:])
		body = body[2*sha256.Size:]
		n, w := binary.Uvarint(body)
		if w <= 0 || n > math.MaxInt32 {
			return map[cache.Key]indexEntry{}
		}
		size := int(n)
		if size > len(body)-w {
			return map[cache.Key]indexEntry{}
		}
		e.val, body = body[w:w+size:w+size], body[w+size:]
		m[id] = e
	}
	return m
}

func (x *index) get(id, fp cache.Key) ([]byte, bool) {
	if e, ok := x.disk[id]; ok && e.fp == fp {
		return e.val, true
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if e, ok := x.new[id]; ok && e.fp == fp {
		return e.val, true
	}
	return nil, false
}

func (x *index) put(id, fp cache.Key, val []byte) {
	x.mu.Lock()
	x.new[id] = indexEntry{fp: fp, val: val}
	x.mu.Unlock()
}

func (x *index) flush() {
	if x == nil || len(x.new) == 0 {
		return
	}
	merged := readIndexFile(x.path)
	for id, e := range x.new {
		merged[id] = e
	}
	var buf bytes.Buffer
	buf.WriteString(indexMagic)
	var n [binary.MaxVarintLen64]byte
	for id, e := range merged {
		buf.Write(id[:])
		buf.Write(e.fp[:])
		buf.Write(n[:binary.PutUvarint(n[:], uint64(len(e.val)))])
		buf.Write(e.val)
	}
	sum := sha256.Sum256(buf.Bytes())
	buf.Write(sum[:])
	if os.MkdirAll(filepath.Dir(x.path), 0o750) != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(x.path), ".tmp-load-index-")
	if err != nil {
		return
	}
	_, werr := tmp.Write(buf.Bytes())
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), x.path) != nil {
		_ = os.Remove(tmp.Name())
	}
}
