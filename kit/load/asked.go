package load

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/versatile-sh/vxc/kit/cache"
)

type pathKind uint32

const (
	kindAbsent pathKind = iota
	kindRegular
	kindDir
	kindOther
)

func kindAt(path string) pathKind {
	info, err := os.Stat(path)
	switch {
	case err != nil:
		return kindAbsent
	case info.Mode().IsRegular():
		return kindRegular
	case info.IsDir():
		return kindDir
	}
	return kindOther
}

type asked struct {
	mu    sync.Mutex
	files map[string]cache.Hash
	kinds map[string]pathKind
	infos map[string]dirAnswer
	embed []embedAnswer
	moved bool
}

type embedAnswer struct {
	dir             string
	patterns, files []string
}

type dirAnswer struct {
	stamp   cache.Hash
	stamped bool
	info    cache.Hash
}

func newAsked() *asked {
	return &asked{files: map[string]cache.Hash{}, kinds: map[string]pathKind{}, infos: map[string]dirAnswer{}}
}

func (a *asked) readFile(path string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Clean(path))
	if a == nil || err != nil && !os.IsNotExist(err) {
		return b, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	sum := contentSum(b, err)
	if was, ok := a.files[path]; ok && was != sum {
		a.moved = true
	}
	a.files[path] = sum
	return b, err
}

func contentSum(b []byte, err error) cache.Hash {
	if err != nil {
		return cache.SumOf([]byte("absent"))
	}
	return cache.SumOf([]byte("present"), b)
}

func (a *asked) kind(path string) pathKind {
	k := kindAt(path)
	if a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		if was, ok := a.kinds[path]; ok && was != k {
			a.moved = true
		}
		a.kinds[path] = k
	}
	return k
}

func (a *asked) embedded(e embedAnswer) {
	a.mu.Lock()
	a.embed = append(a.embed, e)
	a.mu.Unlock()
}

func (a *asked) scanned(dir string, d dirAnswer) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if was, ok := a.infos[dir]; ok && was != d {
		a.moved = a.moved || was.info != d.info
	}
	a.infos[dir] = d
}
