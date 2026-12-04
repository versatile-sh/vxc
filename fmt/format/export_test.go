package format

import (
	"slices"

	goversion "go/version"

	gofumpt "mvdan.cc/gofumpt/format"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func (c *Checker) FiringRules(src []byte, o gofumpt.Options, strict bool) []string {
	defer c.release(src)
	lang, ok := c.fumptLang(o)
	if !ok {
		return nil
	}
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil {
		return nil
	}
	r := fumptCheck{f: f, octal: goversion.Compare(lang, "go1.13") >= 0, modulePrefix: modulePrefix(o.ModulePath), strict: strict}
	var names []string
	for _, rule := range fumptFileRules {
		if rule.fire(&r) {
			names = append(names, rule.name)
		}
	}
	for id, k := range f.Kind {
		for _, rule := range fumptByKind[k] {
			if rule.fire(&r, vx.NodeID(id)) {
				names = append(names, rule.name)
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}
