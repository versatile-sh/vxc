// Package cache keeps the findings of each linted file on disk, keyed by the file's content and everything else that can
// change them, so a run over files that did not change reads results instead of parsing.
package cache

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/zeebo/xxh3"
)

// Hash is an XXH3 128-bit hash.
type Hash [16]byte

// Sum returns the hash of b.
func Sum(b []byte) Hash { return xxh3.Hash128(b).Bytes() }

// SumOf returns the hash of the parts, each prefixed by its length so no two lists of parts collide by concatenation.
func SumOf(parts ...[]byte) Hash {
	var buf []byte
	for _, p := range parts {
		buf = binary.AppendUvarint(buf, uint64(len(p)))
		buf = append(buf, p...)
	}
	return Sum(buf)
}

const (
	version = "v1"
	// DefaultMax is the size above which the store drops its least recently used files.
	DefaultMax = 1 << 30
	trimEvery  = time.Hour
)

var entryMagic = []byte("vxe1")

// Store is a cache directory: entries under a two-letter fan-out folder and one index per linted root. Every file is
// written to a temporary name and renamed, so concurrent runs never read a partial file.
type Store struct {
	dir string
	now port.Clock
	// Max bounds the bytes on disk; past it the oldest files are removed down to three quarters of it.
	Max int64
}

// Open returns the store in dir, creating it, or an error when dir cannot be written.
func Open(dir string, now port.Clock) (*Store, error) {
	s := &Store{dir: filepath.Join(dir, version), now: now, Max: DefaultMax}
	for _, d := range []string{s.entries(), s.indexes()} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			return nil, err
		}
	}
	probe, err := os.CreateTemp(s.dir, ".probe-*")
	if err != nil {
		return nil, err
	}
	return s, errors.Join(probe.Close(), os.Remove(probe.Name()))
}

func (s *Store) entries() string { return filepath.Join(s.dir, "entries") }

func (s *Store) indexes() string { return filepath.Join(s.dir, "index") }

func (s *Store) entry(k Hash) string {
	h := hex.EncodeToString(k[:])
	return filepath.Join(s.entries(), h[:2], h[2:])
}

// Get returns the entry under k; a missing, short or corrupt entry is a miss.
func (s *Store) Get(k Hash) ([]byte, bool) {
	p := s.entry(k)
	b, err := os.ReadFile(p)
	if err != nil || len(b) < len(entryMagic)+8 || !bytes.Equal(b[:len(entryMagic)], entryMagic) {
		return nil, false
	}
	body := b[len(entryMagic)+8:]
	if binary.LittleEndian.Uint64(b[len(entryMagic):]) != xxh3.Hash(body) {
		return nil, false
	}
	now := s.now()
	_ = os.Chtimes(p, now, now)
	return body, true
}

// Put writes v under k.
func (s *Store) Put(k Hash, v []byte) error {
	b := append(binary.LittleEndian.AppendUint64(slices.Clone(entryMagic), xxh3.Hash(v)), v...)
	return writeFile(s.entry(k), b)
}

func writeFile(p string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".tmp-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(b)
	if err := errors.Join(werr, tmp.Close()); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return os.Rename(tmp.Name(), p)
}

func (s *Store) trim() error {
	stamp := filepath.Join(s.dir, "trimmed")
	now := s.now()
	if fi, err := os.Stat(stamp); err == nil && now.Sub(fi.ModTime()) < trimEvery {
		return nil
	}
	if err := os.WriteFile(stamp, nil, 0o600); err != nil {
		return err
	}
	type file struct {
		path string
		size int64
		mod  time.Time
	}
	var files []file
	var total int64
	err := filepath.WalkDir(s.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || p == stamp {
			return nil
		}
		if fi, err := d.Info(); err == nil {
			files = append(files, file{p, fi.Size(), fi.ModTime()})
			total += fi.Size()
		}
		return nil
	})
	if total <= s.Max {
		return err
	}
	slices.SortFunc(files, func(a, b file) int { return a.mod.Compare(b.mod) })
	for _, f := range files {
		if total <= s.Max/4*3 {
			break
		}
		if os.Remove(f.path) == nil {
			total -= f.size
		}
	}
	return err
}

// Stats counts the entries, the indexes and their bytes.
type Stats struct {
	Dir     string
	Entries int
	Indexes int
	Bytes   int64
}

// Stat returns the counts of the store in dir; a missing directory is an empty store.
func Stat(dir string) (Stats, error) {
	st := Stats{Dir: dir}
	err := filepath.WalkDir(filepath.Join(dir, version), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		st.Bytes += fi.Size()
		switch filepath.Base(filepath.Dir(filepath.Dir(p))) {
		case "entries":
			st.Entries++
		}
		if filepath.Base(filepath.Dir(p)) == "index" {
			st.Indexes++
		}
		return nil
	})
	return st, err
}

// Clean removes the store in dir.
func Clean(dir string) error { return os.RemoveAll(dir) }
