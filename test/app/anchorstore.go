package app

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	anchorStoreDir   = "vxtest-anchors"
	anchorTrimMark   = "trim"
	anchorTrimEvery  = 24 * time.Hour
	anchorMaxAge     = 30 * 24 * time.Hour
	anchorTouchAge   = 24 * time.Hour
	anchorTmpAge     = time.Hour
	anchorMaxBytes   = 64 << 20
	anchorMaxEntries = 32768
	anchorBlock      = 4096
	anchorMagic      = "vxanchors1\n"
	anchorTmpPrefix  = ".tmp-"
)

type anchorStore struct {
	dir   string
	id    string
	once  sync.Once
	root  *os.Root
	mu    sync.Mutex
	added map[string][]string
}

func openAnchorStore(dir, id string) *anchorStore {
	if dir == "" || id == "" {
		return nil
	}
	return &anchorStore{dir: filepath.Join(dir, anchorStoreDir), id: id, added: map[string][]string{}}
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

func (s *anchorStore) key(pkg string, src []byte) string {
	h := sha256.New()
	h.Write([]byte(s.id + "\x00" + pkg + "\x00"))
	h.Write(src)
	return hex.EncodeToString(h.Sum(nil))
}

func entryName(key string) string {
	return path.Join(key[:2], key)
}

func (s *anchorStore) open() *os.Root {
	s.once.Do(func() {
		if r, err := os.OpenRoot(s.dir); err == nil {
			s.root = r
		}
	})
	return s.root
}

func (s *anchorStore) get(key string) ([]string, bool) {
	if s == nil {
		return nil, false
	}
	root := s.open()
	if root == nil {
		return nil, false
	}
	f, err := root.Open(entryName(key))
	if err != nil {
		return nil, false
	}
	defer f.Close()
	raw, err := io.ReadAll(f)
	if err != nil {
		return nil, false
	}
	names, ok := decodeAnchorEntry(raw)
	if !ok {
		return nil, false
	}
	if info, err := f.Stat(); err == nil && time.Since(info.ModTime()) > anchorTouchAge {
		now := time.Now()
		_ = root.Chtimes(entryName(key), now, now)
	}
	return names, true
}

func anchorSum(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:8])
}

func encodeAnchorEntry(names []string) string {
	body := ""
	if len(names) > 0 {
		body = strings.Join(names, "\n") + "\n"
	}
	return anchorMagic + body + "end " + strconv.Itoa(len(body)) + " " + anchorSum(body) + "\n"
}

func decodeAnchorEntry(raw []byte) ([]string, bool) {
	rest, ok := strings.CutPrefix(string(raw), anchorMagic)
	if !ok {
		return nil, false
	}
	rest, ok = strings.CutSuffix(rest, "\n")
	if !ok {
		return nil, false
	}
	body, trailer := "", rest
	if i := strings.LastIndex(rest, "\n"); i >= 0 {
		body, trailer = rest[:i+1], rest[i+1:]
	}
	var n int
	var sum string
	if _, err := fmt.Sscanf(trailer, "end %d %s", &n, &sum); err != nil || n != len(body) || sum != anchorSum(body) {
		return nil, false
	}
	if body == "" {
		return nil, true
	}
	return strings.Split(strings.TrimSuffix(body, "\n"), "\n"), true
}

func (s *anchorStore) put(key string, names []string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.added[key] = names
	s.mu.Unlock()
}

func (s *anchorStore) flush() {
	if s == nil {
		return
	}
	s.mu.Lock()
	added := s.added
	s.added = map[string][]string{}
	s.mu.Unlock()
	root := s.open()
	if root == nil && len(added) > 0 && os.MkdirAll(s.dir, 0o750) == nil {
		root, _ = os.OpenRoot(s.dir)
	}
	if root == nil {
		return
	}
	defer root.Close()
	for key, names := range added {
		writeAnchorEntry(root, key, names)
	}
	trimAnchors(root, time.Now())
}

func writeAnchorEntry(root *os.Root, key string, names []string) {
	shard := key[:2]
	if root.MkdirAll(shard, 0o750) != nil {
		return
	}
	tmp := path.Join(shard, anchorTmpPrefix+strconv.Itoa(os.Getpid())+"-"+strconv.FormatInt(time.Now().UnixNano(), 36))
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return
	}
	_, werr := f.WriteString(encodeAnchorEntry(names))
	if cerr := f.Close(); werr != nil || cerr != nil || root.Rename(tmp, entryName(key)) != nil {
		_ = root.Remove(tmp)
	}
}

type anchorEntry struct {
	name string
	size int64
	mod  time.Time
}

func anchorEntries(root *os.Root) []anchorEntry {
	var out []anchorEntry
	shards, _ := fs.ReadDir(root.FS(), ".")
	for _, sh := range shards {
		if !sh.IsDir() {
			continue
		}
		files, _ := fs.ReadDir(root.FS(), sh.Name())
		for _, f := range files {
			if info, err := f.Info(); err == nil && !f.IsDir() {
				out = append(out, anchorEntry{path.Join(sh.Name(), f.Name()), info.Size(), info.ModTime()})
			}
		}
	}
	return out
}

func trimAnchors(root *os.Root, now time.Time) {
	trimAnchorsWith(root, now, anchorMaxBytes, anchorMaxEntries)
}

func trimAnchorsWith(root *os.Root, now time.Time, maxBytes int64, maxEntries int) {
	if info, err := root.Stat(anchorTrimMark); err == nil && now.Sub(info.ModTime()) < anchorTrimEvery {
		return
	}
	if root.WriteFile(anchorTrimMark, nil, 0o600) != nil {
		return
	}
	_ = root.Chtimes(anchorTrimMark, now, now)
	var live []anchorEntry
	var total int64
	for _, e := range anchorEntries(root) {
		age := now.Sub(e.mod)
		switch {
		case strings.HasPrefix(path.Base(e.name), anchorTmpPrefix):
			if age > anchorTmpAge {
				_ = root.Remove(e.name)
			}
		case age > anchorMaxAge:
			_ = root.Remove(e.name)
		default:
			live = append(live, e)
			total += max(e.size, anchorBlock)
		}
	}
	count := len(live)
	if total <= maxBytes && count <= maxEntries {
		return
	}
	slices.SortFunc(live, func(a, b anchorEntry) int { return cmp.Compare(a.mod.UnixNano(), b.mod.UnixNano()) })
	for _, e := range live {
		if total <= maxBytes && count <= maxEntries {
			return
		}
		if root.Remove(e.name) == nil {
			total -= max(e.size, anchorBlock)
			count--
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
	key := store.key(pkg, src)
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
