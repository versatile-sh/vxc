package app

import (
	"context"
	"os"
	"path/filepath"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/resultcache"
)

func (o options) results(ctx context.Context, dir string) resultcache.Results {
	return resultcache.Results{Store: o.resultStore(), Root: repoRoot(ctx, dir), Ignore: resultcache.DefaultIgnore, Getenv: os.LookupEnv}
}

func records(store *resultcache.Results, ld loaded, keys map[string]cache.Key) (map[string][]string, []string) {
	spawns := resultcache.Spawners(ld.res.Packages)
	reads := map[string][]string{}
	var unrecorded []string
	for _, p := range ld.universe {
		if len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 {
			continue
		}
		k, ok := keys[p.ImportPath]
		var ins []resultcache.Input
		if ok && store != nil && !spawns[p.ImportPath] {
			ins, ok = store.Inputs(k)
		} else {
			ok = false
		}
		if !ok {
			unrecorded = append(unrecorded, p.ImportPath)
			continue
		}
		for _, in := range ins {
			if in.Op == "getenv" {
				continue
			}
			abs := filepath.Join(store.Root, filepath.FromSlash(in.Name))
			reads[abs] = append(reads[abs], p.ImportPath)
			if r := real(abs); r != abs {
				reads[r] = append(reads[r], p.ImportPath)
			}
		}
	}
	return reads, unrecorded
}
