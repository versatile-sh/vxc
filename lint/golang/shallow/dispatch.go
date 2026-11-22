package shallow

import (
	"math/bits"

	"github.com/versatile-sh/vxc/kit/port"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// KindSet is a set of node kinds.
type KindSet [4]uint64

// Kinds returns the set of kinds.
func Kinds(kinds ...vx.Kind) (s KindSet) {
	for _, k := range kinds {
		s[k>>6] |= 1 << (k & 63)
	}
	return s
}

// Has reports whether k is in the set.
func (s KindSet) Has(k vx.Kind) bool { return s[k>>6]&(1<<(k&63)) != 0 }

// Intersects reports whether the set and o share a kind.
func (s KindSet) Intersects(o [4]uint64) bool { return s[0]&o[0]|s[1]&o[1]|s[2]&o[2]|s[3]&o[3] != 0 }

// NodeRule is a Rule read by node kind in one store walk per file: Plan returns false to ask for the bodies, as CheckStore
// does, else the function to call on every node of Kinds, or nil when the file holds nothing to report.
type NodeRule interface {
	Rule
	Kinds() KindSet
	Plan(t Tree, report port.Report) (visit func(id vx.NodeID), ok bool)
}

// RunNodes is CheckStore for a NodeRule: it plans the rule and walks the store for it alone.
func RunNodes(r NodeRule, t Tree, report port.Report) bool {
	visit, ok := r.Plan(t, report)
	if !ok || visit == nil {
		return ok
	}
	kinds := r.Kinds()
	for id, k := range t.Store.Kind {
		if kinds.Has(k) {
			visit(vx.NodeID(id))
		}
	}
	return true
}

// Dispatch collects the visitors of the NodeRules of one file and walks its store once, calling each on the kinds it asked for.
// Reuse it across files.
type Dispatch struct {
	by   [256][]func(vx.NodeID)
	used []vx.Kind
}

// Add registers visit for the kinds.
func (d *Dispatch) Add(kinds KindSet, visit func(vx.NodeID)) {
	for w, word := range kinds {
		for ; word != 0; word &= word - 1 {
			k := vx.Kind(uint(w<<6+bits.TrailingZeros64(word)) & 0xff)
			if len(d.by[k]) == 0 {
				d.used = append(d.used, k)
			}
			d.by[k] = append(d.by[k], visit)
		}
	}
}

// Run walks the nodes of s once and empties the Dispatch.
func (d *Dispatch) Run(s *vx.File) {
	if len(d.used) > 0 {
		for id, k := range s.Kind {
			for _, visit := range d.by[k] {
				visit(vx.NodeID(id))
			}
		}
	}
	for _, k := range d.used {
		clear(d.by[k])
		d.by[k] = d.by[k][:0]
	}
	d.used = d.used[:0]
}
