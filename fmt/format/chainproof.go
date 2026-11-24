package format

import (
	"bytes"

	"github.com/versatile-sh/vxc/fmt/gomod"
	"github.com/versatile-sh/vxc/fmt/internal/goimports"
	"github.com/versatile-sh/vxc/fmt/internal/lines"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func (p *Pipeline) stageCount() int {
	n := 0
	for _, on := range []bool{p.GoFmt != nil, p.GoFumpt != nil, p.GoImports != nil, p.Gci != nil, p.Golines != nil} {
		if on {
			n++
		}
	}
	return n
}

func (p *Pipeline) chained() bool {
	return p.stageCount() >= 2 && !p.fumptOnly() && !p.importsOnly() && !p.gciOnly() && (p.GoFmt == nil || len(p.GoFmt.Rules) == 0)
}

func (p *Pipeline) storeClean(c *Checker, src []byte, gm *gomod.GoMod, explicit bool) (out []byte, ok bool) {
	if c == nil {
		c = new(Checker)
	}
	if p.Golines != nil && !lines.Untouched(src, *p.Golines) {
		return nil, false
	}
	defer c.release(src)
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil {
		return nil, false
	}
	simplify := p.GoFmt != nil && p.GoFmt.Simplify
	if p.GoFumpt != nil {
		o := p.fumptOptions(gm)
		lang, known := c.fumptLang(o)
		if !known || c.fumptFile(f, src, o, lang, explicit, simplify) != VerdictClean {
			return nil, false
		}
	} else if !c.cleanFile(f, src, simplify) {
		return nil, false
	}
	if p.GoImports != nil {
		if !p.GoImports.FormatOnly {
			c.scopes.Resolve(f, &c.info)
		}
		if clean, known := goimports.StoreClean(f, &c.info, p.GoImports.LocalPrefix, p.GoImports.FormatOnly); !clean || !known {
			return nil, false
		}
	}
	if p.Gci == nil {
		return src, true
	}
	dist, known := c.gciDist(f, src, p.Gci)
	switch {
	case !known:
		return nil, false
	case bytes.Equal(dist, src):
		return src, true
	case p.Golines == nil && c.Clean(dist, false):
		return dist, true
	}
	return nil, false
}
