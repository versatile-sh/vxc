package typed

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"sync"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/host"
)

const staticcheckConfName = "staticcheck.conf"

type confDigests struct {
	mu  sync.Mutex
	dir map[string]cache.Key
}

func newConfDigests() *confDigests { return &confDigests{dir: map[string]cache.Key{}} }

func (c *confDigests) of(dir string) cache.Key {
	if dir == "" || !host.ReadsStaticcheckConf() {
		return cache.Key{}
	}
	return confChain(dir, c)
}

func confChain(dir string, c *confDigests) cache.Key {
	if c != nil {
		c.mu.Lock()
		k, ok := c.dir[dir]
		c.mu.Unlock()
		if ok {
			return k
		}
	}
	h := sha256.New()
	path := filepath.Join(dir, staticcheckConfName)
	if fi, err := os.Stat(path); err == nil && fi.Mode().IsRegular() {
		src, rerr := os.ReadFile(filepath.Clean(path))
		sum := sha256.Sum256(src)
		h.Write([]byte{1})
		h.Write(sum[:])
		if rerr != nil {
			h.Write([]byte(rerr.Error()))
		}
	} else if err != nil && !os.IsNotExist(err) {
		h.Write([]byte{2})
		h.Write([]byte(err.Error()))
	} else {
		h.Write([]byte{0})
	}
	if parent := filepath.Dir(dir); parent != dir {
		up := confChain(parent, c)
		h.Write(up[:])
	}
	var k cache.Key
	copy(k[:], h.Sum(nil))
	if c != nil {
		c.mu.Lock()
		c.dir[dir] = k
		c.mu.Unlock()
	}
	return k
}
