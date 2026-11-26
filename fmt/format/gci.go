package format

import (
	"bytes"
	"errors"
	"go/ast"
	"go/token"
	"sort"
	"strings"

	gciconfig "github.com/daixiang0/gci/pkg/config"
	"github.com/daixiang0/gci/pkg/parse"
	"github.com/versatile-sh/vxc/fmt/internal/gcicore"
)

const cImport = "\"C\""

var (
	errNoImports   = errors.New("no imports")
	errSpanPastEnd = errors.New("import span runs past the end of the source")
)

func gciImports(tf *token.File, f *ast.File, src []byte) (parse.ImportList, int, int, int, int, error) {
	if len(f.Imports) == 0 {
		return nil, 0, 0, 0, 0, errNoImports
	}
	off := func(p token.Pos) int { return int(p) - tf.Base() }
	var headEnd, tailStart, cStart, cEnd int
	var data parse.ImportList
	for index, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			continue
		}
		if headEnd == 0 {
			headEnd = off(decl.Pos())
		}
		tailStart = min(off(decl.End())+1, len(src))
		for _, spec := range gd.Specs {
			imp := spec.(*ast.ImportSpec)
			if imp.Path.Value == cImport {
				if gd.Doc != nil {
					cStart = off(gd.Doc.Pos())
					if index == 0 {
						headEnd = cStart
					}
				} else {
					cStart = off(decl.Pos())
				}
				cEnd = off(decl.End()) + 1
				continue
			}
			start, end, name := gciSpan(imp, off)
			data = append(data, &parse.GciImports{Start: start, End: end, Name: name, Path: strings.Trim(imp.Path.Value, `"`)})
		}
	}
	sort.Sort(data)
	return data, headEnd, tailStart, cStart, cEnd, nil
}

func gciSpan(imp *ast.ImportSpec, off func(token.Pos) int) (start, end int, name string) {
	switch {
	case imp.Doc != nil:
		start = off(imp.Doc.Pos())
	case imp.Name != nil:
		start = off(imp.Name.Pos())
	default:
		start = off(imp.Path.Pos())
	}
	if imp.Name != nil {
		name = imp.Name.Name
	}
	if imp.Comment != nil {
		end = off(imp.Comment.End()) + 1
	} else {
		end = off(imp.Path.End()) + 1
	}
	return start, end, name
}

func gciRaw(tf *token.File, f *ast.File, src []byte, cfg *gciconfig.Config) ([]byte, error) {
	if cfg.SkipGenerated && parse.IsGeneratedFileByComment(string(src)) {
		return src, nil
	}
	imports, headEnd, tailStart, cStart, cEnd, err := gciImports(tf, f, src)
	if errors.Is(err, errNoImports) || len(imports) <= 1 {
		return src, nil
	}
	return gciAssemble(src, cfg, imports, headEnd, tailStart, cStart, cEnd)
}

func gciAssemble(src []byte, cfg *gciconfig.Config, imports parse.ImportList, headEnd, tailStart, cStart, cEnd int) ([]byte, error) {
	if cEnd > len(src) {
		return nil, errSpanPastEnd
	}
	for _, d := range imports {
		if d.End > len(src) {
			return nil, errSpanPastEnd
		}
	}
	result, err := gcicore.Format(imports, cfg)
	if err != nil {
		return nil, err
	}
	var body []byte
	for _, s := range cfg.Sections {
		if len(result[s.String()]) == 0 {
			continue
		}
		if len(body) > 0 {
			body = append(body, '\n')
		}
		for _, d := range result[s.String()] {
			body = append(body, '\t')
			body = append(body, src[d.Start:d.End]...)
		}
	}
	head := append([]byte(nil), src[:headEnd]...)
	if cStart != 0 {
		head = append(head, src[cStart:cEnd]...)
		head = append(head, '\n')
	}
	head = append(head, "import (\n"...)
	body = append(body, ')', '\n')
	dist := make([]byte, 0, len(head)+len(body)+len(src)-tailStart)
	dist = append(dist, head...)
	dist = append(dist, body...)
	dist = append(dist, src[tailStart:]...)
	return bytes.ReplaceAll(dist, []byte{'\r'}, []byte{'\n'}), nil
}
