package app

import (
	"fmt"
	"io"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/resultcache"
)

func binaryKey(bin string, rf goFlags) (cache.Key, bool) {
	k, err := resultcache.ContentKey(bin, rf.test)
	return k, err == nil
}

func replayBinary(store resultcache.Results, key, bk cache.Key, p *load.Package, rf goFlags, out *outcome, stderr io.Writer) bool {
	if !hit(store, bk, p, rf, out) {
		return false
	}
	aliasResult(store, bk, key, stderr)
	return true
}

func aliasResult(store resultcache.Results, from, to cache.Key, stderr io.Writer) {
	if err := store.Alias(from, to); err != nil {
		fmt.Fprintln(stderr, "vxtest: warning: result cache:", err)
	}
}
