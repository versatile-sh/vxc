package cache

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/zeebo/xxh3"
)

const racyWindow = 2 * time.Second

var indexMagic = []byte("vxi2")

type stat struct {
	size, mtime, ctime int64
	ino, dev           uint64
}

type record struct {
	st      stat
	sum     Hash
	key     Hash
	val     []byte
	trusted bool
	hasVal  bool
}

// Run is the cache of one lint run over one root: the index of that root, read once, and the records of this run.
// Context must be set before the first Get.
type Run struct {
	store *Files
	file  string
	start time.Time
	old   map[string]record

	mu      sync.Mutex
	next    map[string]record
	changed bool
	err     error

	// Salt is the hash of every input shared by all the files of the run.
	Salt Hash
	// Context returns what else, beyond the file's bytes and path, can change the file's findings.
	Context func(path string) []byte
	// Retain keeps, on Close, the records of files this run did not touch that are still regular files.
	Retain bool
}

// Probe is what the cache knows about one file: its stat and, when Known, the hash of its bytes.
type Probe struct {
	path   string
	st     stat
	stated bool
	exact  bool
	sum    Hash
	key    Hash
	// Known reports that the hash of the file's bytes is known without reading it.
	Known bool
}

// Begin reads the index of root, an absolute path, under salt; a missing or corrupt index is empty. Each salt has its
// own index, so runs with different settings over the same root do not evict each other.
func (s *Files) Begin(root string, salt Hash) *Run {
	sum := SumOf([]byte(root), salt[:])
	r := &Run{store: s, file: filepath.Join(s.indexes(), hex.EncodeToString(sum[:])), start: s.now(), next: map[string]record{}, Salt: salt}
	if b, err := os.ReadFile(filepath.Clean(r.file)); err == nil {
		r.old = decodeIndex(b)
	}
	return r
}

// Probe stats path and looks it up in the index. The hash is Known only when the stat matches a record taken long
// enough after the file last changed, so a write within the same timestamp tick is never missed.
func (r *Run) Probe(path string) Probe {
	p := Probe{path: path}
	st, exact, err := statOf(path)
	if err != nil {
		return p
	}
	p.st, p.stated, p.exact = st, true, exact
	if rec, ok := r.old[path]; ok && exact && rec.trusted && rec.st == st {
		p.sum, p.Known = rec.sum, true
	}
	return p
}

// Read sets the hash from the file's bytes and reports whether it was unknown or differs from the one the stat gave.
func (r *Run) Read(p *Probe, src []byte) bool {
	sum := Sum(src)
	changed := !p.Known || sum != p.sum
	p.sum, p.Known = sum, true
	return changed
}

// Get returns the value recorded for the file's current key in the index; the file's hash must be Known.
func (r *Run) Get(p *Probe) ([]byte, bool) {
	var ctx []byte
	if r.Context != nil {
		ctx = r.Context(p.path)
	}
	var stack [sumStack]byte
	buf := appendPart(appendPart(appendPart(appendPart(stack[:0], r.Salt[:]), p.path), p.sum[:]), ctx)
	p.key = Sum(buf)
	if rec, ok := r.old[p.path]; ok && rec.hasVal && rec.key == p.key {
		r.keep(p, rec.val, true)
		return rec.val, true
	}
	return nil, false
}

// Put records v as the file's value after a Get that missed; the value lives in the root's index only.
func (r *Run) Put(p *Probe, v []byte) { r.keep(p, v, true) }

// ReadFile reads the probed file through one descriptor and takes the probe's stat from it, trusted only when the stat
// before and after the read agree, so the record describes the bytes read even when the path changes meanwhile.
func (r *Run) ReadFile(p *Probe) ([]byte, error) {
	f, err := os.Open(filepath.Clean(p.path))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	before, exact, err := statFile(f, p.path)
	if err != nil {
		return nil, err
	}
	src, err := readAll(f, before.size)
	if err != nil {
		return nil, err
	}
	after, _, err := statFile(f, p.path)
	p.st, p.stated, p.exact = before, true, exact && err == nil && after == before
	return src, nil
}

func readAll(f *os.File, size int64) ([]byte, error) {
	b := make([]byte, 0, max(size, 0)+1)
	for {
		n, err := f.Read(b[len(b):cap(b)])
		b = b[:len(b)+n]
		if errors.Is(err, io.EOF) {
			return b, nil
		}
		if err != nil {
			return nil, err
		}
		if len(b) == cap(b) {
			b = append(b, 0)[:len(b)]
		}
	}
}

// FileSum returns the hash of the file at path, read only when its stat does not match the index.
func (r *Run) FileSum(path string) (Hash, error) {
	p := r.Probe(path)
	if !p.Known {
		b, err := r.ReadFile(&p)
		if err != nil {
			return Hash{}, err
		}
		r.Read(&p, b)
	}
	r.keep(&p, nil, false)
	return p.sum, nil
}

func (r *Run) keep(p *Probe, v []byte, hasVal bool) {
	if !p.stated {
		return
	}
	cut := r.start.Add(-racyWindow).UnixNano()
	rec := record{st: p.st, sum: p.sum, key: p.key, val: v, hasVal: hasVal, trusted: p.exact && p.st.mtime < cut && p.st.ctime < cut}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next[p.path] = rec
	if old, ok := r.old[p.path]; !ok || old.st != rec.st || old.sum != rec.sum || old.key != rec.key || old.trusted != rec.trusted ||
		old.hasVal != rec.hasVal || !bytes.Equal(old.val, rec.val) {
		r.changed = true
	}
}

// Close writes the index when this run changed it, trims the store when a trim is due, and returns the write errors.
func (r *Run) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	err := r.err
	if r.Retain {
		r.retain()
	}
	if r.changed || len(r.next) != len(r.old) {
		err = errors.Join(err, writeFile(r.file, encodeIndex(r.next)))
	} else if fi, statErr := os.Stat(r.file); statErr == nil && r.start.Sub(fi.ModTime()) > trimEvery {
		_ = os.Chtimes(r.file, r.start, r.start)
	}
	return errors.Join(err, r.store.trim())
}

func (r *Run) retain() {
	for p, rec := range r.old {
		if _, ok := r.next[p]; ok {
			continue
		}
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() {
			r.next[p] = rec
		}
	}
}

func encodeIndex(m map[string]record) []byte {
	b := binary.AppendUvarint(bytes.Clone(indexMagic), uint64(len(m)))
	for path, rec := range m {
		b = binary.AppendUvarint(b, uint64(len(path)))
		b = append(b, path...)
		b = binary.AppendVarint(b, rec.st.size)
		b = binary.AppendVarint(b, rec.st.mtime)
		b = binary.AppendVarint(b, rec.st.ctime)
		b = binary.AppendUvarint(b, rec.st.ino)
		b = binary.AppendUvarint(b, rec.st.dev)
		b = append(b, rec.sum[:]...)
		b = append(b, rec.key[:]...)
		var flags byte
		if rec.trusted {
			flags |= 1
		}
		if rec.hasVal {
			flags |= 2
		}
		b = append(b, flags)
		b = binary.AppendUvarint(b, uint64(len(rec.val)))
		b = append(b, rec.val...)
	}
	return binary.LittleEndian.AppendUint64(b, xxh3.Hash(b))
}

func decodeIndex(b []byte) map[string]record {
	if len(b) < len(indexMagic)+8 || !bytes.HasPrefix(b, indexMagic) {
		return nil
	}
	body := b[:len(b)-8]
	if binary.LittleEndian.Uint64(b[len(body):]) != xxh3.Hash(body) {
		return nil
	}
	d := decoder{b: body[len(indexMagic):]}
	n := d.uvarint()
	m := make(map[string]record, min(n, uint64(len(d.b))))
	for range n {
		path := string(d.bytes())
		var rec record
		rec.st = stat{size: d.varint(), mtime: d.varint(), ctime: d.varint(), ino: d.uvarint(), dev: d.uvarint()}
		copy(rec.sum[:], d.take(16))
		copy(rec.key[:], d.take(16))
		flags := d.take(1)
		rec.val = d.bytes()
		if d.bad {
			return nil
		}
		rec.trusted, rec.hasVal = flags[0]&1 != 0, flags[0]&2 != 0
		m[path] = rec
	}
	if d.bad || len(d.b) != 0 {
		return nil
	}
	return m
}

type decoder struct {
	b   []byte
	bad bool
}

func (d *decoder) uvarint() uint64 {
	v, n := binary.Uvarint(d.b)
	if n <= 0 {
		d.bad = true
		return 0
	}
	d.b = d.b[n:]
	return v
}

func (d *decoder) varint() int64 {
	v, n := binary.Varint(d.b)
	if n <= 0 {
		d.bad = true
		return 0
	}
	d.b = d.b[n:]
	return v
}

func (d *decoder) take(n int) []byte {
	if d.bad || n > len(d.b) {
		d.bad = true
		return make([]byte, n)
	}
	out := d.b[:n]
	d.b = d.b[n:]
	return out
}

func (d *decoder) bytes() []byte {
	n := d.uvarint()
	if n > uint64(len(d.b)) || n > math.MaxInt32 {
		d.bad = true
		return nil
	}
	return d.take(int(n))
}

// ExecutableSum returns the SHA-256 of the running executable through the stat index of s, so an unchanged binary is not
// read again. Each executable path has its own index, so binaries that alternate do not evict each other.
func ExecutableSum(s *Files) (Hash, error) {
	exe, err := os.Executable()
	if err != nil {
		return Hash{}, err
	}
	return fileSum(s, exe)
}

func fileSum(s *Files, path string) (Hash, error) {
	run := s.Begin("vxlint executable "+path, Hash{})
	sum, err := run.FileSum(path)
	return sum, errors.Join(err, run.Close())
}

// Settled reports that the probe holds an exact stat of a file that last changed before t.
func (p Probe) Settled(t time.Time) bool {
	return p.stated && p.exact && p.st.mtime < t.UnixNano() && p.st.ctime < t.UnixNano()
}

// Settled reports that path has an exact stat and last changed before t; for a directory, that no entry was added,
// removed or renamed since.
func Settled(path string, t time.Time) bool {
	st, exact, err := statOf(path)
	return err == nil && exact && st.mtime < t.UnixNano() && st.ctime < t.UnixNano()
}

// RacyWindow is how long after a change a timestamp can still miss a write in the same tick.
const RacyWindow = racyWindow

// StatKey returns the device, inode, size and modification and change times of path, and whether they identify its
// bytes: an exact stat on a file system with reliable change times, of a file that last changed before t.
func StatKey(path string, t time.Time) ([]byte, bool) {
	st, exact, err := statOf(path)
	if err != nil || !exact || st.mtime >= t.UnixNano() || st.ctime >= t.UnixNano() {
		return nil, false
	}
	b := binary.AppendVarint(nil, st.size)
	b = binary.AppendVarint(b, st.mtime)
	b = binary.AppendVarint(b, st.ctime)
	b = binary.AppendUvarint(b, st.ino)
	return binary.AppendUvarint(b, st.dev), true
}
