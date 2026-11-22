package typed

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"go/types"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
)

type entry struct {
	Out       cache.Key
	Export    []byte
	Facts     []factRecord
	Findings  []finding
	DepErrors bool
}

func (n *node) load() bool {
	s := n.g.opts.Store
	if s == nil {
		return false
	}
	raw, ok, err := s.Get(n.key)
	if err != nil || !ok {
		return false
	}
	var e entry
	if gob.NewDecoder(bytes.NewReader(raw)).Decode(&e) != nil {
		return false
	}
	n.out, n.export, n.records, n.findings, n.depErrors = e.Out, e.Export, e.Facts, e.Findings, e.DepErrors
	n.hit = true
	return true
}

func (n *node) save() {
	s := n.g.opts.Store
	if s == nil {
		return
	}
	var b bytes.Buffer
	err := gob.NewEncoder(&b).Encode(entry{Out: n.out, Export: n.export, Facts: n.records, Findings: n.findings, DepErrors: n.depErrors})
	if err == nil {
		err = s.Put(n.key, b.Bytes())
	}
	if err != nil {
		e := fmt.Errorf("%s: %w", n.pkg.ID, err)
		n.g.cacheErr.CompareAndSwap(nil, &e)
	}
}

func fingerprint(pkg *types.Package) string {
	qual := func(p *types.Package) string { return p.Path() }
	scope := pkg.Scope()
	names := scope.Names()
	lines := make([]string, 0, len(names)+1)
	lines = append(lines, "package "+pkg.Name())
	for _, name := range names {
		obj := scope.Lookup(name)
		lines = append(lines, types.ObjectString(obj, qual))
		if tn, ok := obj.(*types.TypeName); ok {
			if named, ok := tn.Type().(*types.Named); ok {
				for m := range named.Methods() {
					lines = append(lines, types.ObjectString(m, qual))
				}
			}
		}
	}
	slices.Sort(lines[1:])
	return strings.Join(lines, "\n")
}
