package app

import (
	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/resultcache"
)

func binaryKey(bin string, rf goFlags) (cache.Key, bool) {
	k, err := resultcache.ContentKey(bin, rf.test)
	return k, err == nil
}

func replayBinary(store resultcache.Results, key, bk cache.Key, p *load.Package, rf goFlags, out *outcome) bool {
	if !hit(store, bk, p, rf, out) {
		return false
	}
	_ = aliasResult(store, bk, key)
	return true
}

func aliasResult(store resultcache.Results, from, to cache.Key) error {
	ins, ok := store.Inputs(from)
	if !ok {
		return resultcache.ErrMiss
	}
	r, err := store.Get(from, true)
	if err != nil {
		return err
	}
	return store.Put(to, ins, r)
}
