// Package cache remembers which files a configuration already leaves unchanged, and which it changes, keyed by tool version, configuration,
// module context and file bytes, so a rerun skips them; a stat match skips even the read.
package cache

import (
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Key is the content key of a file under one namespace.
type Key [16]byte

type entry struct {
	Size        int64
	MTime       int64
	Key         Key
	Dir         Key
	Unformatted bool
	Stamped     int64
}

const racyWindow = 2 * time.Second

func racy(mtime, at int64) bool { return at-mtime < int64(racyWindow) }

// Verdict is what the cache knows of a file under its key.
type Verdict uint8

const (
	// Unknown means the file was never recorded, or changed since.
	Unknown Verdict = iota
	// Clean means the configuration leaves the file unchanged.
	Clean
	// Unformatted means the configuration changes the file; a run that only lists files can answer from it.
	Unformatted
)

func (e entry) verdict() Verdict {
	if e.Unformatted {
		return Unformatted
	}
	return Clean
}

// Cache is the set of files known clean under one namespace; it is safe for concurrent use.
type Cache struct {
	path    string
	ns      []byte
	mu      sync.Mutex
	entries map[string]entry
	dirty   bool
	dirs    sync.Map
	now     func() time.Time
}

// Open loads the cache of namespace ns under dir, stamping entries with now; a missing or unreadable file starts an empty cache.
func Open(dir, ns string, now func() time.Time) *Cache {
	sum := sha256.Sum256([]byte(ns))
	c := &Cache{path: filepath.Join(dir, hex.EncodeToString(sum[:16])+".gob"), ns: sum[:], entries: map[string]entry{}, now: now}
	if f, err := os.Open(c.path); err == nil {
		if gob.NewDecoder(f).Decode(&c.entries) != nil {
			c.entries = map[string]entry{}
		}
		_ = f.Close()
	}
	return c
}

// ContentKey hashes the namespace, the governing go.mod and the file bytes.
func (c *Cache) ContentKey(modHash string, src []byte) Key {
	h := sha256.New()
	_, _ = h.Write(c.ns)
	_, _ = h.Write([]byte(modHash))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write(src)
	var k Key
	copy(k[:], h.Sum(nil))
	return k
}

// Stat returns what is known of path by its size and modification time alone; an entry recorded within two seconds of
// the file's modification time is not trusted, since a same-size rewrite in that window keeps both.
func (c *Cache) Stat(path string, info fs.FileInfo) Verdict {
	c.mu.Lock()
	e, ok := c.entries[path]
	c.mu.Unlock()
	if ok && !racy(e.MTime, e.Stamped) && e.Size == info.Size() && e.MTime == info.ModTime().UnixNano() && c.dirOK(path, e.Dir) {
		return e.verdict()
	}
	return Unknown
}

// Content returns what is known of path with content key k, and refreshes its stat when it is known.
func (c *Cache) Content(path string, info fs.FileInfo, k Key) Verdict {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[path]
	if !ok || e.Key != k || !c.dirOK(path, e.Dir) {
		return Unknown
	}
	e.Size, e.MTime, e.Stamped = info.Size(), info.ModTime().UnixNano(), c.now().UnixNano()
	c.entries[path] = e
	c.dirty = true
	return e.verdict()
}

// Put records path as clean with content key k; local is false when the result read the file's siblings, so a change
// to any Go file of its directory invalidates it.
func (c *Cache) Put(path string, info fs.FileInfo, k Key, local bool) {
	c.put(path, info, k, local, false)
}

// PutUnformatted records path as changed by the configuration, with the same key and sibling rules as Put.
func (c *Cache) PutUnformatted(path string, info fs.FileInfo, k Key, local bool) {
	c.put(path, info, k, local, true)
}

func (c *Cache) put(path string, info fs.FileInfo, k Key, local, unformatted bool) {
	e := entry{Size: info.Size(), MTime: info.ModTime().UnixNano(), Key: k, Unformatted: unformatted, Stamped: c.now().UnixNano()}
	if !local {
		e.Dir = c.dirStamp(filepath.Dir(path))
	}
	c.mu.Lock()
	c.entries[path] = e
	c.dirty = true
	c.mu.Unlock()
}

// Forget drops path, after a write changed it or when it is no longer clean.
func (c *Cache) Forget(path string) {
	c.mu.Lock()
	if _, ok := c.entries[path]; ok {
		delete(c.entries, path)
		c.dirty = true
	}
	c.mu.Unlock()
}

func (c *Cache) dirOK(path string, want Key) bool {
	return want == Key{} || c.dirStamp(filepath.Dir(path)) == want
}

func (c *Cache) dirStamp(dir string) Key {
	if v, ok := c.dirs.Load(dir); ok {
		k, _ := v.(Key)
		return k
	}
	h := sha256.New()
	entries, err := os.ReadDir(dir)
	if err == nil {
		names := make([]string, 0, len(entries))
		infos := map[string]fs.FileInfo{}
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".go") {
				if info, err := e.Info(); err == nil {
					names = append(names, e.Name())
					infos[e.Name()] = info
				}
			}
		}
		sort.Strings(names)
		at := c.now().UnixNano()
		for _, n := range names {
			i := infos[n]
			_, _ = h.Write([]byte(n))
			_, _ = h.Write(strconv.AppendInt(strconv.AppendInt(append([]byte{0}, ':'), i.Size(), 10), i.ModTime().UnixNano(), 10))
			if racy(i.ModTime().UnixNano(), at) {
				if data, err := fs.ReadFile(os.DirFS(dir), n); err == nil {
					_, _ = h.Write(data)
				}
			}
		}
	}
	var k Key
	copy(k[:], h.Sum(nil))
	k[0] |= 1
	c.dirs.Store(dir, k)
	return k
}

// Save writes the cache when it changed, dropping entries of files that no longer exist under the run's roots.
func (c *Cache) Save(keep func(path string) bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for p := range c.entries {
		if keep != nil && !keep(p) {
			delete(c.entries, p)
			c.dirty = true
		}
	}
	if !c.dirty {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(c.path), ".tmp-*")
	if err != nil {
		return err
	}
	if err := gob.NewEncoder(tmp).Encode(c.entries); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	c.dirty = false
	return os.Rename(tmp.Name(), c.path)
}

// Len returns the number of files recorded.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}
