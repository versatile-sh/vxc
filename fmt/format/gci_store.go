package format

import (
	"bytes"
	"sort"
	"strings"

	gciconfig "github.com/daixiang0/gci/pkg/config"
	"github.com/daixiang0/gci/pkg/parse"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func groupStart(f *vx.File, g uint32) int { return int(f.TokOff[f.Comments[f.Groups[g-1].Start]]) }

func groupEnd(f *vx.File, g uint32) int { return int(f.TokEnd[f.Comments[f.Groups[g-1].End-1]]) }

func gciStoreImports(f *vx.File, src []byte) (data parse.ImportList, headEnd, tailStart, cStart, cEnd int) {
	for index, d := range f.Root(1).Decls() {
		if f.Kind[d] != vx.KindGenDecl || f.TokKind[f.Tok[d]].Token().String() != "import" {
			continue
		}
		g := f.GenDecl(d)
		if headEnd == 0 {
			headEnd = int(f.TokOff[g.Tok()])
		}
		specs := g.Specs()
		if g.Lparen() != vx.NoTok {
			tailStart = min(int(f.TokEnd[g.Rparen()])+1, len(src))
		} else if len(specs) > 0 {
			tailStart = min(int(f.TokEnd[f.Tok[f.ImportSpec(specs[len(specs)-1]).Path()]])+1, len(src))
		}
		for _, s := range specs {
			is := f.ImportSpec(s)
			pathTok := f.Tok[is.Path()]
			text := string(f.TokText(pathTok))
			if text == cImport {
				if g.Doc() != 0 {
					cStart = groupStart(f, g.Doc())
					if index == 0 {
						headEnd = cStart
					}
				} else {
					cStart = int(f.TokOff[g.Tok()])
				}
				if g.Lparen() != vx.NoTok {
					cEnd = int(f.TokEnd[g.Rparen()]) + 1
				} else {
					cEnd = int(f.TokEnd[pathTok]) + 1
				}
				continue
			}
			var start, end int
			var name string
			switch {
			case is.Doc() != 0:
				start = groupStart(f, is.Doc())
			case is.Name() != 0:
				start = int(f.IdentOffset(is.Name()))
			default:
				start = int(f.TokOff[pathTok])
			}
			if is.Name() != 0 {
				name = string(f.Name(f.Ident(is.Name()).NameID()))
			}
			if is.Comment() != 0 {
				end = groupEnd(f, is.Comment()) + 1
			} else {
				end = int(f.TokEnd[pathTok]) + 1
			}
			data = append(data, &parse.GciImports{Start: start, End: end, Name: name, Path: strings.Trim(text, `"`)})
		}
	}
	sort.Sort(data)
	return data, headEnd, tailStart, cStart, cEnd
}

func (c *Checker) gciDist(f *vx.File, src []byte, cfg *gciconfig.Config) (dist []byte, ok bool) {
	if bytes.IndexByte(src, '\r') >= 0 || cfg.SkipGenerated && parse.IsGeneratedFileByComment(string(src)) {
		return nil, false
	}
	imports, headEnd, tailStart, cStart, cEnd := gciStoreImports(f, src)
	if len(imports) <= 1 {
		return src, true
	}
	dist, err := gciAssemble(src, cfg, imports, headEnd, tailStart, cStart, cEnd)
	return dist, err == nil
}

// GciFormat returns what gci would print for src, read from the node store, when the result is proved gofmt-clean
// as gci's final go/format pass requires; ok is false for anything it cannot prove, which gci must then format.
func (c *Checker) GciFormat(src []byte, cfg *gciconfig.Config) (out []byte, ok bool) {
	if c == nil {
		c = new(Checker)
	}
	if bytes.IndexByte(src, '\r') >= 0 || cfg.SkipGenerated && parse.IsGeneratedFileByComment(string(src)) {
		return nil, false
	}
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil {
		return nil, false
	}
	imports, headEnd, tailStart, cStart, cEnd := gciStoreImports(f, src)
	if len(imports) <= 1 {
		defer c.release(src)
		return src, c.cleanFile(f, src, false)
	}
	dist, err := gciAssemble(src, cfg, imports, headEnd, tailStart, cStart, cEnd)
	if err != nil {
		return nil, false
	}
	if bytes.Equal(dist, src) {
		defer c.release(src)
		return src, c.cleanFile(f, src, false)
	}
	return dist, c.Clean(dist, false)
}
