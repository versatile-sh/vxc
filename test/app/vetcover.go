package app

import (
	"bytes"
	"context"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/kit/port"
)

type coverShift struct {
	ctx   context.Context
	tools coverTools
	mode  string
	on    func(*load.Package) bool
}

func (c *coverShift) apply(p *load.Package, findings []port.Finding) []port.Finding {
	if c == nil || !c.on(p) || len(p.CgoFiles) > 0 {
		return findings
	}
	files := map[string]string{}
	for _, f := range p.GoFiles {
		files[filepath.Join(p.Dir, f)] = f
	}
	if !slices.ContainsFunc(findings, func(f port.Finding) bool { _, ok := files[f.Pos.Filename]; return ok && f.Pos.Column > 0 }) {
		return findings
	}
	dir, err := os.MkdirTemp("", "vxtest-vetcover-")
	if err != nil {
		return findings
	}
	defer os.RemoveAll(dir)
	if _, err := coverMeta(c.ctx, c.tools, p, c.mode, dir); err != nil {
		return findings
	}
	maps := map[string]*columnMap{}
	out := slices.Clone(findings)
	for i, f := range out {
		name, ok := files[f.Pos.Filename]
		if !ok || f.Pos.Column <= 0 {
			continue
		}
		m, seen := maps[f.Pos.Filename]
		if !seen {
			m = newColumnMap(f.Pos.Filename, filepath.Join(dir, strings.TrimSuffix(name, ".go")+".cover.go"))
			maps[f.Pos.Filename] = m
		}
		if line, col, ok := m.at(f.Pos.Line, f.Pos.Column); ok {
			out[i].Pos.Line, out[i].Pos.Column = line, col
		}
	}
	return out
}

type coverToken struct {
	off int
	tok token.Token
	lit string
}

func coverTokens(src []byte) []coverToken {
	fset := token.NewFileSet()
	file := fset.AddFile("", -1, len(src))
	var s scanner.Scanner
	s.Init(file, src, nil, 0)
	var out []coverToken
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}
		out = append(out, coverToken{off: file.Offset(pos), tok: tok, lit: lit})
	}
}

type columnMap struct {
	starts []int
	src    []coverToken
	moved  []int
	body   []byte
}

func newColumnMap(src, covered string) *columnMap {
	orig, err := os.ReadFile(src)
	if err != nil {
		return nil
	}
	out, err := os.ReadFile(covered)
	if err != nil {
		return nil
	}
	_, body, ok := bytes.Cut(out, []byte("\n"))
	if !ok {
		return nil
	}
	from, to := coverTokens(orig), coverTokens(body)
	at, j := make([]int, len(from)), 0
	for k, t := range from {
		for j < len(to) && (to[j].tok != t.tok || to[j].lit != t.lit) {
			j++
		}
		if j == len(to) {
			return nil
		}
		at[k] = to[j].off
		j++
	}
	starts := []int{0}
	for i, b := range orig {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return &columnMap{starts: starts, src: from, moved: at, body: body}
}

func (m *columnMap) at(line, col int) (int, int, bool) {
	if m == nil || line < 1 || line > len(m.starts) {
		return 0, 0, false
	}
	off := m.starts[line-1] + col - 1
	k := sort.Search(len(m.src), func(k int) bool { return m.src[k].off > off }) - 1
	if k < 0 {
		return line, col, true
	}
	n := m.moved[k] + off - m.src[k].off
	if n > len(m.body) {
		return 0, 0, false
	}
	head := m.body[:n]
	return bytes.Count(head, []byte("\n")) + 1, n - bytes.LastIndexByte(head, '\n'), true
}
