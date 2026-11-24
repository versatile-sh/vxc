package load

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/wallclock"
)

const cacheMagic = "vxc-load-2"

const racyWindow = 2 * time.Second

func (l *loader) cacheKey(dir string) (cache.Key, bool) {
	if l.cfg.CacheDir == "" {
		return cache.Key{}, false
	}
	h := sha256.New()
	for _, s := range []string{cacheMagic, runtime.Version(), l.cfg.GoVersion, dir, l.ctx.GOOS, l.ctx.GOARCH, strconv.FormatBool(l.ctx.CgoEnabled),
		strings.Join(l.ctx.BuildTags, ","), strings.Join(l.ctx.ToolTags, ","), strings.Join(l.ctx.ReleaseTags, ",")} {
		h.Write([]byte(s))
		h.Write([]byte{0})
	}
	if !l.immutable(dir) && !fingerprint(h, l.entries(dir), wallclock.Now().Add(-racyWindow)) {
		return cache.Key{}, false
	}
	return cache.Key(h.Sum(nil)), true
}

func (l *loader) immutable(dir string) bool {
	under := func(root string) bool {
		return root != "" && strings.HasPrefix(dir, root+string(filepath.Separator))
	}
	return under(filepath.Join(l.cfg.GOROOT, "src")) || under(l.cfg.GOMODCACHE) && !under(filepath.Join(l.cfg.GOMODCACHE, "cache"))
}

func fingerprint(h hash.Hash, entries []os.DirEntry, cutoff time.Time) bool {
	if entries == nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !e.Type().IsRegular() {
			return false
		}
		info, err := e.Info()
		if err != nil || info.ModTime().After(cutoff) {
			return false
		}
		fmt.Fprintf(h, "%s\x00%d\x00%d\n", e.Name(), info.ModTime().UnixNano(), info.Size())
	}
	return true
}

func cachedLists(p *Package, info *sourceInfo) []*[]string {
	return []*[]string{&p.GoFiles, &p.CgoFiles, &p.TestGoFiles, &p.XTestGoFiles, &info.imports, &info.testImports, &info.xtestImports,
		&info.embeds, &info.testEmbeds, &info.xtestEmbeds}
}

func writeCache(store cache.Store, k cache.Key, p *Package, info *sourceInfo) {
	errText := ""
	if p.Err != nil {
		errText = p.Err.Error()
	}
	noGo := ""
	if info.noGo {
		noGo = "1"
	}
	fields := []string{cacheMagic, p.Name, strconv.Quote(errText), noGo}
	for _, list := range cachedLists(p, info) {
		for _, s := range *list {
			if strings.ContainsAny(s, "\n\x00") {
				return
			}
		}
		fields = append(fields, strings.Join(*list, "\x00"))
	}
	_ = store.Put(k, []byte(strings.Join(fields, "\n")))
}

func readCache(store cache.Store, k cache.Key, p *Package) (*sourceInfo, bool) {
	data, ok, err := store.Get(k)
	if !ok || err != nil {
		return nil, false
	}
	info := &sourceInfo{}
	lists := cachedLists(p, info)
	f := bytes.Split(data, []byte("\n"))
	if len(f) != 4+len(lists) || string(f[0]) != cacheMagic {
		return nil, false
	}
	errText, err := strconv.Unquote(string(f[2]))
	if err != nil {
		return nil, false
	}
	p.Name = string(f[1])
	if errText != "" {
		p.Err = errors.New(errText)
	}
	info.noGo = string(f[3]) == "1"
	for i, list := range lists {
		if len(f[4+i]) > 0 {
			*list = strings.Split(string(f[4+i]), "\x00")
		}
	}
	p.Cgo = len(p.CgoFiles) > 0
	return info, true
}
