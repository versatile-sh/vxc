package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const anchorStoreKeep = 4

var anchorParses atomic.Int64

type anchorStore struct {
	path    string
	once    sync.Once
	mu      sync.Mutex
	disk    map[string][]string
	added   map[string][]string
	changed bool
}

func openAnchorStore(dir, id string) *anchorStore {
	if dir == "" || id == "" {
		return nil
	}
	return &anchorStore{path: filepath.Join(dir, "anchors-"+id+".json"), added: map[string][]string{}}
}

func buildID() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	info, err := os.Stat(exe)
	if err != nil {
		return ""
	}
	h := sha256.New()
	h.Write([]byte(exe + "\x00" + strconv.FormatInt(info.Size(), 10) + "\x00" + strconv.FormatInt(info.ModTime().UnixNano(), 10)))
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "vcs.revision" || s.Key == "vcs.modified" {
				h.Write([]byte(s.Key + "=" + s.Value))
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

func anchorKey(pkg string, src []byte) string {
	h := sha256.New()
	h.Write([]byte(pkg + "\x00"))
	h.Write(src)
	return hex.EncodeToString(h.Sum(nil))
}

func (s *anchorStore) get(key string) ([]string, bool) {
	if s == nil {
		return nil, false
	}
	s.once.Do(func() {
		if b, err := os.ReadFile(filepath.Clean(s.path)); err == nil {
			_ = json.Unmarshal(b, &s.disk)
		}
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.disk[key]
	return v, ok
}

func (s *anchorStore) put(key string, names []string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.added[key] = names
	s.changed = true
	s.mu.Unlock()
}

func (s *anchorStore) flush() {
	if s == nil {
		return
	}
	s.mu.Lock()
	changed, added := s.changed, maps.Clone(s.added)
	s.mu.Unlock()
	if !changed || os.MkdirAll(filepath.Dir(s.path), 0o750) != nil {
		return
	}
	merged := map[string][]string{}
	if b, err := os.ReadFile(filepath.Clean(s.path)); err == nil {
		_ = json.Unmarshal(b, &merged)
	}
	for k, v := range added {
		merged[k] = v
	}
	raw, err := json.Marshal(merged)
	if err != nil {
		return
	}
	dir := filepath.Dir(s.path)
	root, err := os.OpenRoot(dir)
	if err != nil {
		return
	}
	defer root.Close()
	tmpName := ".tmp-anchors-" + strconv.Itoa(os.Getpid()) + "-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	tmp, err := root.OpenFile(tmpName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return
	}
	_, werr := tmp.Write(raw)
	if cerr := tmp.Close(); werr != nil || cerr != nil || root.Rename(tmpName, filepath.Base(s.path)) != nil {
		_ = root.Remove(tmpName)
		return
	}
	trimAnchorStores(root, dir, filepath.Base(s.path))
}

func trimAnchorStores(root *os.Root, dir, keep string) {
	files, _ := filepath.Glob(filepath.Join(dir, "anchors-*.json"))
	if len(files) <= anchorStoreKeep {
		return
	}
	mod := func(p string) int64 {
		if i, err := root.Stat(filepath.Base(p)); err == nil {
			return i.ModTime().UnixNano()
		}
		return 0
	}
	slices.SortFunc(files, func(a, b string) int { return int(mod(a) - mod(b)) })
	for _, f := range files[:len(files)-anchorStoreKeep] {
		if filepath.Base(f) != keep {
			_ = root.Remove(filepath.Base(f))
		}
	}
}

func (a anchors) cachedFile(store *anchorStore, pkg, path string) {
	if store == nil {
		a.file(pkg, path)
		return
	}
	src, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		a[pkg+".init"], a[pkg+".glob."] = true, true
		return
	}
	key := anchorKey(pkg, src)
	if names, ok := store.get(key); ok {
		for _, n := range names {
			a[n] = true
		}
		return
	}
	one := anchors{}
	one.parse(pkg, path, src)
	names := make([]string, 0, len(one))
	for n := range one {
		a[n] = true
		names = append(names, n)
	}
	slices.Sort(names)
	store.put(key, names)
}
