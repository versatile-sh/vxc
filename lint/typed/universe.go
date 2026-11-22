package typed

import (
	"bytes"
	"crypto/sha256"
	"go/token"
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/kit/cache"
)

// Universe keeps the decoded types of a run's packages for the next run of the same process, as the daemon does: a
// package is reused while its whole import closure is byte for byte the same.
type Universe struct {
	mu   sync.Mutex
	fset *token.FileSet
	pkgs map[string]resident
}

type resident struct {
	deep  cache.Key
	types *types.Package
}

// NewUniverse returns an empty Universe.
func NewUniverse() *Universe { return &Universe{} }

const universeBase = 1 << 30

func (u *Universe) reset() *token.FileSet {
	if u.fset == nil || u.fset.Base() > universeBase {
		u.fset, u.pkgs = token.NewFileSet(), nil
	}
	return u.fset
}

func (u *Universe) keep(nodes []*node) {
	pkgs := make(map[string]resident, len(nodes))
	for _, n := range nodes {
		if n.types.Complete() && n.deep != (cache.Key{}) {
			pkgs[n.pkg.ID] = resident{n.deep, n.types}
		}
	}
	u.pkgs = pkgs
}

func (n *node) reuse() {
	u := n.g.universe
	if u == nil {
		return
	}
	var b bytes.Buffer
	b.Write(n.key[:])
	for _, d := range n.deps {
		b.Write(d.deep[:])
	}
	n.deep = sha256.Sum256(b.Bytes())
	if r, ok := u.pkgs[n.pkg.ID]; ok && r.deep == n.deep {
		n.types = r.types
	}
}
