// Package fork is go/parser run over the token arrays of lint/golang/scan, with function bodies skipped by brace matching
// and parsed on demand from the same tokens.
package fork

import (
	"bytes"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"sort"

	"github.com/versatile-sh/vxc/lint/golang/scan"
)

// Mode is a set of go/parser flags plus SkipBodies.
type Mode uint

// The go/parser flags this fork honours, and SkipBodies.
const (
	PackageClauseOnly    = Mode(goparser.PackageClauseOnly)
	ImportsOnly          = Mode(goparser.ImportsOnly)
	ParseComments        = Mode(goparser.ParseComments)
	Trace                = Mode(goparser.Trace)
	DeclarationErrors    = Mode(goparser.DeclarationErrors)
	AllErrors            = Mode(goparser.AllErrors)
	SkipObjectResolution = Mode(goparser.SkipObjectResolution)
	SkipBodies           = Mode(1 << 10)
)

// Parser keeps the token arrays of the last file it parsed; it is not safe for concurrent use.
type Parser struct {
	sc   scan.Scanner
	src  []byte
	file *token.File
	mode Mode
}

// Prepare scans src and adds it to fset for ParseFile and Decl; it is false, and nothing is added, when the scanner reports
// a lexical error or the file holds a line directive, the cases left to go/parser.
func (q *Parser) Prepare(fset *token.FileSet, filename string, src []byte, mode Mode) bool {
	if q.sc.Scan(src) != nil || len(q.sc.Errors()) > 0 || q.lineDirective() {
		return false
	}
	q.src, q.mode = src, mode
	q.file = fset.AddFile(filename, -1, len(src))
	q.file.SetLines(lines(src))
	return true
}

// Tokens returns the scanner that holds the tokens of the last prepared file.
func (q *Parser) Tokens() *scan.Scanner { return &q.sc }

// ParseFile parses src like go/parser.ParseFile with SkipObjectResolution; ok is false, and nothing is parsed, where
// Prepare declines.
func (q *Parser) ParseFile(fset *token.FileSet, filename string, src []byte, mode Mode) (f *ast.File, ok bool, err error) {
	if !q.Prepare(fset, filename, src, mode) {
		return nil, false, nil
	}
	var p parser
	defer func() {
		if e := recover(); e != nil {
			if _, bail := e.(bailout); !bail {
				panic(e)
			}
		}
		if f == nil {
			f = &ast.File{Name: new(ast.Ident), Scope: ast.NewScope(nil)}
		}
		f.FileStart = token.Pos(q.file.Base())
		f.FileEnd = q.file.End()
		p.errors.Sort()
		err = p.errors.Err()
	}()
	p.init(q.file, &q.sc, src, mode|SkipObjectResolution)
	p.next()
	return p.parseFile(), true, nil
}

// Decl parses the top-level declaration that follows token i, the semicolon that ends the previous declaration or the
// package clause, of the last prepared file; its comment groups are fresh, its doc comment is set as in ParseFile.
func (q *Parser) Decl(i int) (d ast.Decl, err error) {
	var p parser
	defer func() {
		if e := recover(); e != nil {
			if _, bail := e.(bailout); !bail {
				panic(e)
			}
		}
		p.errors.Sort()
		err = p.errors.Err()
	}()
	p.init(q.file, &q.sc, q.src, q.mode|SkipObjectResolution)
	p.top = false
	p.seek(i)
	p.next()
	if p.tok == token.IMPORT {
		return p.parseGenDecl(token.IMPORT, p.parseImportSpec), nil
	}
	return p.parseDecl(declStart), nil
}

// Parse parses src with the fork and falls back to go/parser where the fork declines; skipped reports empty bodies.
func (q *Parser) Parse(fset *token.FileSet, filename string, src []byte, mode Mode) (f *ast.File, skipped bool, err error) {
	f, ok, err := q.ParseFile(fset, filename, src, mode)
	if ok {
		return f, mode&SkipBodies != 0, err
	}
	f, err = goparser.ParseFile(fset, filename, src, goparser.Mode(mode&^SkipBodies)|goparser.SkipObjectResolution)
	return f, false, err
}

// Body parses the statements of fn, a declaration of the tree that the last ParseFile with SkipBodies returned, from the
// same tokens; its comment groups and doc comments are the ones already in f.Comments.
func (q *Parser) Body(f *ast.File, fn *ast.FuncDecl) (err error) {
	if fn.Body == nil || len(fn.Body.List) > 0 {
		return nil
	}
	open := int(fn.Body.Lbrace) - q.file.Base()
	offs := q.sc.Offsets()
	i := sort.Search(len(offs), func(k int) bool { return int(offs[k]) >= open })
	p := parser{replay: true, comments: f.Comments}
	p.ci = sort.Search(len(f.Comments), func(k int) bool { return f.Comments[k].Pos() > fn.Body.Lbrace })
	defer func() {
		if e := recover(); e != nil {
			if _, bail := e.(bailout); !bail {
				panic(e)
			}
		}
		if err == nil {
			p.errors.Sort()
			err = p.errors.Err()
		}
	}()
	p.init(q.file, &q.sc, q.src, q.mode|SkipObjectResolution)
	p.i = i
	p.next()
	fn.Body.List = p.parseBody().List
	return nil
}

func (q *Parser) lineDirective() bool {
	for i, k := range q.sc.Kinds() {
		if k == scan.Comment {
			t := q.sc.Text(i)
			if bytes.HasPrefix(t, []byte("//line ")) || bytes.HasPrefix(t, []byte("/*line ")) {
				return true
			}
		}
	}
	return false
}

func lines(src []byte) []int {
	out := make([]int, 1, bytes.Count(src, []byte{'\n'})+1)
	for off := 0; ; {
		i := bytes.IndexByte(src[off:], '\n')
		if i < 0 || off+i+1 >= len(src) {
			return out
		}
		off += i + 1
		out = append(out, off)
	}
}
