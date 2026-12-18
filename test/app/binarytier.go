package app

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
	"path/filepath"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/build"
	"github.com/versatile-sh/vxc/test/resultcache"
)

func binaryKey(bin string, rf goFlags) (cache.Key, bool) {
	k, err := resultcache.ContentKey(bin, rf.keyArgs())
	return k, err == nil
}

func replayBinary(store resultcache.Results, h *hold, key, bk cache.Key, p *load.Package, rf goFlags, out *outcome, stderr io.Writer) bool {
	if !hit(store, bk, p, rf, out) {
		return false
	}
	h.store(func() { aliasResult(store, bk, key, stderr) })
	return true
}

func aliasResult(store resultcache.Results, from, to cache.Key, stderr io.Writer) {
	if err := store.Alias(from, to); err != nil {
		fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
	}
}

func copyResult(store resultcache.Results, from, to cache.Key, stderr io.Writer) {
	if err := store.Copy(from, to); err != nil && !errors.Is(err, resultcache.ErrMiss) {
		fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
	}
}

func nameResult(store resultcache.Results, h *hold, key, k cache.Key, rf goFlags, stderr io.Writer) {
	if named := resultcache.ArgsKey(k, rf.keyArgs()); named != key {
		h.store(func() { aliasResult(store, key, named, stderr) })
	}
}

func (b binaries) equal(pkg string, k cache.Key, bin string) iter.Seq[cache.Key] {
	return func(yield func(cache.Key) bool) {
		f, err := os.Open(filepath.Clean(bin))
		if err != nil {
			return
		}
		defer f.Close()
		dir, at := b.dir(pkg), int64(0)
		for _, v := range versions(dir, "") {
			raw, err := hex.DecodeString(v.name)
			if err != nil || len(raw) != len(k) || cache.Key(raw) == k {
				continue
			}
			old, err := os.Open(filepath.Join(dir, v.name))
			if err != nil {
				continue
			}
			phase(pkg, "binary_compared")
			same, where, err := resultcache.SameContent(f, old, at)
			old.Close()
			if err != nil || !same {
				at = where
				continue
			}
			phase(pkg, "binary_equal")
			if !yield(cache.Key(raw)) {
				return
			}
		}
	}
}

func (b binaries) replayEqual(links *build.PatchLinks, store resultcache.Results, h *hold, key, k cache.Key, bin string, p *load.Package, rf goFlags, out *outcome, stderr io.Writer) bool {
	for _, dir := range links.BinaryDirs() {
		if binaries(dir).replayed(copyResult, store, h, key, k, bin, p, rf, out, stderr) {
			return true
		}
	}
	return b.replayed(aliasResult, store, h, key, k, bin, p, rf, out, stderr)
}

func (b binaries) replayed(name func(store resultcache.Results, from, to cache.Key, stderr io.Writer), store resultcache.Results, h *hold, key, k cache.Key, bin string, p *load.Package, rf goFlags, out *outcome, stderr io.Writer) bool {
	for old := range b.equal(p.ImportPath, k, bin) {
		if from := resultcache.ArgsKey(old, rf.keyArgs()); hit(store, from, p, rf, out) {
			h.store(func() { name(store, from, key, stderr) })
			return true
		}
	}
	return false
}
