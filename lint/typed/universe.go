package typed

import (
	"bytes"
	"crypto/sha256"
	"go/token"
	"go/types"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/kit/cache"
)

// Universe keeps the decoded types and facts of a run's packages for the next run of the same process, as the daemon
// does: types while the package's whole import closure is byte for byte the same, facts while its key is.
type Universe struct {
	mu   sync.Mutex
	fset *token.FileSet
	pkgs map[string]resident
}

type resident struct {
	deep, key cache.Key
	types     *types.Package
	facts     map[factKey]analysis.Fact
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
		if n.deep == (cache.Key{}) {
			continue
		}
		r := resident{deep: n.deep, key: n.key, facts: n.factsMap}
		if n.types.Complete() {
			r.types = n.types
		}
		if r.types != nil || r.facts != nil {
			pkgs[n.pkg.ID] = r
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
	r, ok := u.pkgs[n.pkg.ID]
	if !ok {
		return
	}
	if r.deep == n.deep && r.types != nil {
		n.types = r.types
		if n.g.opts.Levers.SharedImports {
			n.g.byTypes.Store(n.types, n)
		}
	}
	if r.key == n.key && r.facts != nil {
		n.factsOnce.Do(func() { n.factsMap = r.facts })
	}
}
