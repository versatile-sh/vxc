package load

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"sync"

	"github.com/versatile-sh/vxc/kit/cache"
)

const (
	indexDir   = "index-v2"
	indexMagic = "vxc-load-index-2\n"
)

type indexEntry struct {
	fp  cache.Key
	val []byte
}

type indexShard struct {
	path string
	once sync.Once
	disk map[cache.Key]indexEntry
	mu   sync.Mutex
	new  map[cache.Key]indexEntry
}

type index struct {
	root   string
	mu     sync.Mutex
	shards map[string]*indexShard
}

func openIndex(dir string) *index {
	if dir == "" {
		return nil
	}
	return &index{root: filepath.Join(dir, indexDir), shards: map[string]*indexShard{}}
}

func shardPath(root, scope string) string {
	sum := sha256.Sum256([]byte(scope))
	h := hex.EncodeToString(sum[:])
	return filepath.Join(root, h[:2], h[2:])
}

func (x *index) shard(scope string) *indexShard {
	x.mu.Lock()
	s := x.shards[scope]
	if s == nil {
		s = &indexShard{path: shardPath(x.root, scope), new: map[cache.Key]indexEntry{}}
		x.shards[scope] = s
	}
	x.mu.Unlock()
	return s
}

func (s *indexShard) load() {
	s.once.Do(func() { s.disk = readIndexFile(s.path) })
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

func (x *index) get(scope string, id, fp cache.Key) ([]byte, bool) {
	s := x.shard(scope)
	s.load()
	if e, ok := s.disk[id]; ok && e.fp == fp {
		return e.val, true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.new[id]; ok && e.fp == fp {
		return e.val, true
	}
	return nil, false
}

func (x *index) put(scope string, id, fp cache.Key, val []byte) {
	s := x.shard(scope)
	s.mu.Lock()
	s.new[id] = indexEntry{fp: fp, val: val}
	s.mu.Unlock()
}

func (x *index) flush() {
	if x == nil {
		return
	}
	x.mu.Lock()
	shards := make([]*indexShard, 0, len(x.shards))
	for _, s := range x.shards {
		shards = append(shards, s)
	}
	x.mu.Unlock()
	for _, s := range shards {
		s.flush()
	}
}

func (s *indexShard) flush() {
	s.mu.Lock()
	if len(s.new) == 0 {
		s.mu.Unlock()
		return
	}
	added := s.new
	s.mu.Unlock()
	merged := readIndexFile(s.path)
	for id, e := range added {
		merged[id] = e
	}
	total := len(indexMagic) + sha256.Size
	for _, e := range merged {
		total += 2*sha256.Size + binary.MaxVarintLen64 + len(e.val)
	}
	var buf bytes.Buffer
	buf.Grow(total)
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
	if os.MkdirAll(filepath.Dir(s.path), 0o750) != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".tmp-load-index-")
	if err != nil {
		return
	}
	_, werr := tmp.Write(buf.Bytes())
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), s.path) != nil {
		_ = os.Remove(tmp.Name())
	}
}
