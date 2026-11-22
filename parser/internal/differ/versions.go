package differ

import (
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"sort"
	"strings"

	"github.com/versatile-sh/vxc/parser/syntax"
	"github.com/versatile-sh/vxc/parser/version"
)

type noImports struct{}

func (noImports) Import(string) (*types.Package, error) { return nil, errors.New("no imports") }

var gated = func() map[string]bool {
	m := map[string]bool{}
	for _, g := range version.Syntactic {
		m[g.Feature+" requires "+g.Since+" or later"] = true
	}
	return m
}()

// CompareVersions type-checks src alone with go/types at the module version and compares its errors for the gates the
// version pass owns with the pass's diagnostics on the fully parsed store.
func (d *Differ) CompareVersions(filename string, src []byte, module string) (class Class, diff string) {
	fset, want, gerrs := goParse(filename, src)
	if len(gerrs) > 0 {
		return BothReject, ""
	}
	var g []string
	conf := types.Config{GoVersion: module, Importer: noImports{}, Error: func(err error) {
		var te types.Error
		if errors.As(err, &te) && gated[te.Msg] {
			g = append(g, fmt.Sprintf("%d %s", fset.Position(te.Pos).Offset, te.Msg))
		}
	}}
	func() {
		defer func() {
			if r := recover(); r != nil {
				class, diff = VersionDiff, fmt.Sprint("go/types panicked: ", r)
			}
		}()
		_, _ = conf.Check("p", fset, []*ast.File{want}, nil)
	}()
	if class != "" {
		return class, diff
	}
	d.p.Bodies = syntax.All
	f, _ := d.p.Parse(src)
	var v []string
	for _, x := range version.Check(f, module) {
		v = append(v, fmt.Sprintf("%d %s", x.Offset, x.Msg))
	}
	sort.Strings(g)
	sort.Strings(v)
	if !reflect.DeepEqual(g, v) && strings.Join(g, "|") != strings.Join(v, "|") {
		return VersionDiff, fmt.Sprintf("go/types %v, vxc %v", g, v)
	}
	if len(g) > 0 {
		return Gated, ""
	}
	return Equal, ""
}
