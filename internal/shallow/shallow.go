// Package shallow parses a Go file without its function bodies when no rule reads them: go/parser gets the source with
// each body cut down to its comments, so every other node, line, column and comment group is the real one.
package shallow

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/versatile-sh/go-versatile/internal/scan"
	"github.com/versatile-sh/go-versatile/port"
)

const mode = parser.ParseComments | parser.SkipObjectResolution

type body struct{ open, close int }

// Parser holds the buffers of one worker; it is not safe for concurrent use.
type Parser struct {
	sc     scan.Scanner
	buf    []byte
	bodies []body
	lines  []int
}

// Offset returns the offset in src of a position of a tree that Parse reported as shallow, from its line and column.
func (p *Parser) Offset(src []byte, pos token.Position) int {
	if len(p.lines) == 0 {
		p.lines = append(p.lines[:0], 0)
		for off := 0; ; {
			i := bytes.IndexByte(src[off:], '\n')
			if i < 0 {
				break
			}
			off += i + 1
			p.lines = append(p.lines, off)
		}
	}
	return p.lines[pos.Line-1] + pos.Column - 1
}

// Parse returns the tree of src, and whether its bodies are empty: when need, given the tree with bodies squeezed, asks for none.
// A shallow tree has the lines and columns of src but shorter offsets; Offset translates them.
func (p *Parser) Parse(fset *token.FileSet, path string, src []byte, need func(*ast.File) port.Need) (*ast.File, bool, error) {
	p.lines = p.lines[:0]
	if !p.prepare(src) || len(p.bodies) == 0 {
		f, err := parser.ParseFile(fset, path, src, mode)
		return f, false, err
	}
	f, err := parser.ParseFile(fset, path, p.squeeze(src), mode)
	if err != nil || p.needsBodies(need(f)) {
		f, err = parser.ParseFile(fset, path, src, mode)
		return f, false, err
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			fn.Body.List = nil
		}
	}
	return f, true, nil
}

func (p *Parser) prepare(src []byte) bool {
	if p.sc.Scan(src) != nil || len(p.sc.Errors()) > 0 {
		return false
	}
	kinds := p.sc.Kinds()
	p.bodies = p.bodies[:0]
	for i, k := range kinds {
		if k == scan.Comment && lineDirective(p.sc.Text(i)) {
			return false
		}
	}
	depth, start := 0, true
	for i := 0; i < len(kinds); i++ {
		k := kinds[i]
		switch {
		case k == scan.Comment:
			continue
		case k == scan.Func && depth == 0 && start:
			open, end, ok := funcBody(kinds, i)
			if !ok {
				return false
			}
			if open > 0 {
				p.bodies = append(p.bodies, body{open, end})
			}
			i, start = end, open == 0
			continue
		case k == scan.Lparen || k == scan.Lbrack || k == scan.Lbrace:
			depth++
		case k == scan.Rparen || k == scan.Rbrack || k == scan.Rbrace:
			if depth--; depth < 0 {
				return false
			}
		}
		start = depth == 0 && (k == scan.Semicolon || k == scan.AutoSemi)
	}
	return depth == 0
}

func lineDirective(text []byte) bool {
	return bytes.HasPrefix(text, []byte("//line ")) || bytes.HasPrefix(text, []byte("/*line "))
}

func funcBody(kinds []scan.Kind, i int) (open, end int, ok bool) {
	depth := 0
	for j := i + 1; j < len(kinds); j++ {
		switch kinds[j] {
		case scan.Lparen, scan.Lbrack:
			depth++
		case scan.Rparen, scan.Rbrack, scan.Rbrace:
			if depth--; depth < 0 {
				return 0, 0, false
			}
		case scan.Lbrace:
			if depth > 0 || typeBrace(kinds, j) {
				depth++
				continue
			}
			end = matching(kinds, j)
			return j, end, end > 0
		case scan.Semicolon, scan.AutoSemi:
			if depth == 0 {
				return 0, j, true
			}
		case scan.EOF:
			return 0, 0, false
		}
	}
	return 0, 0, false
}

func typeBrace(kinds []scan.Kind, j int) bool {
	for j--; j > 0; j-- {
		if kinds[j] != scan.Comment {
			return kinds[j] == scan.Struct || kinds[j] == scan.Interface
		}
	}
	return false
}

func matching(kinds []scan.Kind, open int) int {
	depth := 0
	for j := open; j < len(kinds); j++ {
		switch kinds[j] {
		case scan.Lbrace:
			depth++
		case scan.Rbrace:
			if depth--; depth == 0 {
				return j
			}
		}
	}
	return 0
}

func (p *Parser) squeeze(src []byte) []byte {
	p.buf = p.buf[:0]
	kinds, offs, ends := p.sc.Kinds(), p.sc.Offsets(), p.sc.Ends()
	last := 0
	for _, b := range p.bodies {
		cur := int(ends[b.open])
		p.buf = append(p.buf, src[last:cur]...)
		prev, run := b.open, false
		for t := b.open + 1; t < b.close; t++ {
			switch kinds[t] {
			case scan.AutoSemi:
			case scan.Comment:
				if !run && prev > b.open {
					cur = p.keep(src, cur, int(ends[prev])-1, semicolon)
				}
				cur, run = p.keep(src, cur, int(offs[t]), src[offs[t]:ends[t]]), true
			default:
				prev, run = t, false
			}
		}
		cur = p.keep(src, cur, int(offs[b.close]), src[offs[b.close]:ends[b.close]])
		last = cur
	}
	p.buf = append(p.buf, src[last:]...)
	return p.buf
}

var semicolon = []byte{';'}

func (p *Parser) keep(src []byte, from, start int, text []byte) int {
	gap := src[from:start]
	if nl := bytes.LastIndexByte(gap, '\n'); nl >= 0 {
		for range bytes.Count(gap, newline) {
			p.buf = append(p.buf, '\n')
		}
		gap = gap[nl+1:]
	}
	for range len(gap) {
		p.buf = append(p.buf, ' ')
	}
	p.buf = append(p.buf, text...)
	return start + len(text)
}

var newline = []byte{'\n'}

func (p *Parser) needsBodies(need port.Need) bool {
	if need.All {
		return true
	}
	if len(need.Uses) == 0 && need.Literal == nil {
		return false
	}
	kinds := p.sc.Kinds()
	for _, b := range p.bodies {
		for t := b.open + 1; t < b.close; t++ {
			switch kinds[t] {
			case scan.Ident:
				for _, u := range need.Uses {
					if p.uses(u, t, b.close) {
						return true
					}
				}
			case scan.String:
				if need.Literal != nil && need.Literal(p.sc.Text(t)) {
					return true
				}
			}
		}
	}
	return false
}

func (p *Parser) uses(u port.Use, t, limit int) bool {
	if u.Qualifier == "" {
		return u.Match(p.sc.Text(t))
	}
	if string(p.sc.Text(t)) != u.Qualifier {
		return false
	}
	dot := p.next(t, limit)
	sel := p.next(dot, limit)
	kinds := p.sc.Kinds()
	return sel < limit && kinds[dot] == scan.Period && kinds[sel] == scan.Ident && u.Match(p.sc.Text(sel))
}

func (p *Parser) next(t, limit int) int {
	kinds := p.sc.Kinds()
	for t++; t < limit && kinds[t] == scan.Comment; t++ {
	}
	return t
}
