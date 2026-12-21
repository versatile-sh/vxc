package format

import (
	"bytes"
	"context"

	"github.com/versatile-sh/vxc/fmt/gomod"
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

func (p *Pipeline) storeClean(ctx context.Context, c *Checker, filename string, src []byte, gm *gomod.GoMod, explicit bool) (out []byte, local, ok bool) {
	local = true
	if c == nil {
		c = new(Checker)
	}
	if p.Golines != nil && !lines.Untouched(src, *p.Golines) {
		return nil, false, false
	}
	defer c.release(src)
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil {
		return nil, false, false
	}
	simplify := p.GoFmt != nil && p.GoFmt.Simplify
	if p.GoFumpt != nil {
		o := p.fumptOptions(gm)
		lang, known := c.fumptLang(o)
		if !known || c.fumptFile(f, src, o, lang, explicit, simplify) != VerdictClean {
			return nil, false, false
		}
	} else if !c.cleanFile(f, src, simplify) {
		return nil, false, false
	}
	if p.GoImports != nil {
		var clean bool
		if clean, local = c.storeImports(ctx, f, filename, p.Source, p.GoImports.LocalPrefix, p.GoImports.FormatOnly); !clean {
			return nil, false, false
		}
	}
	if p.Gci == nil {
		return src, local, true
	}
	dist, known := c.gciDist(f, src, p.Gci)
	switch {
	case !known:
		return nil, false, false
	case bytes.Equal(dist, src):
		return src, local, true
	case p.Golines == nil && c.Clean(dist, false):
		return dist, local, true
	}
	return nil, false, false
}

// Proof is which formatters alone leave a file as it is, proved by one print and one parse, or two when a rewrite rule may
// match. ImportsLocal is false when goimports' answer read the siblings of the file.
type Proof struct {
	GoFmt, GoFumpt, GoImports, Gci, Golines, ImportsLocal bool
}

// Prove proves each enabled formatter alone on the node store; a false field means unknown. gofumpt takes a generated
// file too.
func (p *Pipeline) Prove(ctx context.Context, c *Checker, filename string, src []byte) (proof Proof) {
	if c == nil || !p.TokenCheck || p.Exact {
		return Proof{}
	}
	defer func() {
		if recover() != nil {
			proof = Proof{}
		}
	}()
	rulesIdle := p.GoFmt != nil && (len(p.GoFmt.Rules) == 0 || c.RulesIdle(src, p.GoFmt.Rules))
	defer c.release(src)
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil || !c.cleanFile(f, src, false) {
		return Proof{}
	}
	proof.GoFmt = rulesIdle && (!p.GoFmt.Simplify || !simplifiable(f))
	if p.GoFumpt != nil {
		var gm *gomod.GoMod
		if !p.GoFumpt.IgnoreGoMod {
			gm = p.Project.ModFor(dirOf(filename))
		}
		o := p.fumptOptions(gm)
		if lang, ok := c.fumptLang(o); ok && !simplifiable(f) {
			c.fumpt = newFumptCheck(f, o, lang)
			proof.GoFumpt = !c.fumpt.extraMayFire(o.Extra) && !c.fumpt.fires()
		}
	}
	if p.GoImports != nil {
		proof.GoImports, proof.ImportsLocal = c.storeImports(ctx, f, filename, p.Source, p.GoImports.LocalPrefix, p.GoImports.FormatOnly)
	}
	if p.Gci != nil {
		dist, known := c.gciDist(f, src, p.Gci)
		proof.Gci = known && bytes.Equal(dist, src)
	}
	proof.Golines = p.Golines != nil && lines.Untouched(src, *p.Golines)
	return proof
}
