package format

import (
	"bytes"

	"github.com/versatile-sh/vxc/fmt/internal/goimports"
	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/scan"
	"github.com/versatile-sh/vxc/parser/syntax"
)

// ImportsFormat prints src twice as goimports does when the node store proves it: sorted, deduplicated and grouped imports.
// Without formatOnly, no import may need adding or removing; ok false means goimports must run.
func (c *Checker) ImportsFormat(src []byte, localPrefix string, formatOnly bool) (out []byte, ok bool) {
	if c == nil {
		c = new(Checker)
	}
	defer c.release(src)
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil || goimports.HasEmbedComment(f) || indentedComment(f) || signatureComment(f) {
		return nil, false
	}
	if !formatOnly {
		c.scopes.Resolve(f, &c.info)
		if !goimports.FixFree(f, &c.info) {
			return nil, false
		}
	}
	next, ok := goimports.LayoutRewrite(f, src, localPrefix)
	if !ok {
		return nil, false
	}
	out, ok = c.format(next, false, 1)
	if !ok {
		return nil, false
	}
	return c.format(out, false, 0)
}

func signatureComment(f *vx.File) bool {
	for t, k := range f.TokKind {
		if k == scan.Func && signatureHasComment(f.TokKind[t+1:]) {
			return true
		}
	}
	return false
}

func signatureHasComment(kinds []scan.Kind) bool {
	for _, k := range kinds {
		switch k {
		case scan.Comment:
			return true
		case scan.Lbrace, scan.Semicolon, scan.AutoSemi, scan.EOF:
			return false
		}
	}
	return false
}

func indentedComment(f *vx.File) bool {
	for _, g := range f.Groups {
		if !docDeclFollows(f, g) {
			continue
		}
		for _, t := range f.Comments[g.Start:g.End] {
			if indentedText(f.TokText(t)) {
				return true
			}
		}
	}
	return false
}

func docDeclFollows(f *vx.File, g vx.Group) bool {
	end := f.TokEnd[f.Comments[g.End-1]]
	if int(end) >= len(f.Src) || f.Src[end] != '\n' {
		return false
	}
	rest := f.Src[end+1:]
	return len(rest) > 0 && rest[0] != ' ' && rest[0] != '\t' && rest[0] != '\n' && rest[0] != '/'
}

func indentedText(text []byte) bool {
	if !bytes.HasPrefix(text, []byte("//")) {
		return bytes.Contains(text, []byte("\n\t")) || bytes.Contains(text, []byte("\n  "))
	}
	b := text[2:]
	return len(b) > 1 && (b[0] == '\t' || b[0] == ' ' && (b[1] == ' ' || b[1] == '\t'))
}
