package typed

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"fmt"
	"go/types"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
)

type entry struct {
	Out       cache.Key
	Findings  []finding
	DepErrors bool
	Facts     bool
}

func part(k cache.Key, name string) cache.Key {
	return sha256.Sum256(append(k[:], name...))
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
	n.out, n.findings, n.depErrors, n.hasFacts = e.Out, e.Findings, e.DepErrors, e.Facts
	n.hit = true
	return true
}

func (n *node) exportData() []byte {
	if n.hit {
		n.exportOnce.Do(func() {
			if raw, ok, err := n.g.opts.Store.Get(part(n.key, "export")); err == nil && ok {
				n.export = raw
			}
		})
	}
	return n.export
}

func (n *node) factRecords() []factRecord {
	if n.hit && n.hasFacts {
		if raw, ok, err := n.g.opts.Store.Get(part(n.key, "facts")); err == nil && ok {
			var recs []factRecord
			if gob.NewDecoder(bytes.NewReader(raw)).Decode(&recs) == nil {
				return recs
			}
		}
	}
	return n.records
}

func (n *node) save() {
	s := n.g.opts.Store
	if s == nil {
		return
	}
	err := s.Put(part(n.key, "export"), n.export)
	if err == nil && len(n.records) > 0 {
		var b bytes.Buffer
		if err = gob.NewEncoder(&b).Encode(n.records); err == nil {
			err = s.Put(part(n.key, "facts"), b.Bytes())
		}
	}
	if err == nil {
		var b bytes.Buffer
		if err = gob.NewEncoder(&b).Encode(entry{Out: n.out, Findings: n.findings, DepErrors: n.depErrors, Facts: len(n.records) > 0}); err == nil {
			err = s.Put(n.key, b.Bytes())
		}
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
		line := types.ObjectString(obj, qual)
		if c, ok := obj.(*types.Const); ok {
			line += " = " + c.Val().ExactString()
		}
		lines = append(lines, line)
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
