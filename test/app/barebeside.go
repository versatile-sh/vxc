package app

import (
	"sync"

	"github.com/versatile-sh/vxc/kit/load"
)

type bareBeside struct {
	mu    sync.Mutex
	pkgs  []*load.Package
	built map[string]bool
}

func (o options) bareBeside(pkgs []*load.Package, bare []int) *bareBeside {
	b := &bareBeside{built: map[string]bool{}}
	if o.build != "go" || o.bareVetEngine() != "go" {
		return b
	}
	for _, i := range bare {
		b.pkgs = append(b.pkgs, pkgs[i])
	}
	return b
}

func (b *bareBeside) take(batch []*load.Package, vetOff bool) []string {
	if b == nil || vetOff {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	names, paths := map[string]bool{}, []string(nil)
	for _, p := range batch {
		names[execName(p.ImportPath)] = true
	}
	for _, p := range b.pkgs {
		if name := execName(p.ImportPath); !names[name] {
			names[name] = true
			paths = append(paths, p.ImportPath)
		}
	}
	b.pkgs = nil
	return paths
}

func (b *bareBeside) clean(paths []string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, p := range paths {
		b.built[p] = true
	}
}

func (b *bareBeside) holds(path string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.built[path]
}
