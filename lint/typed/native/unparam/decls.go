package unparam

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type pkgDecls struct {
	dups  map[string]bool
	fault any
}

type dirDecls struct {
	stamp string
	once  sync.Once
	none  bool
	pkgs  map[string]*pkgDecls
}

var dirs sync.Map

func stamp(dir string) (string, bool) {
	list, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	var b strings.Builder
	for _, d := range list {
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
			continue
		}
		info, err := d.Info()
		if err != nil {
			return "", false
		}
		fmt.Fprintf(&b, "%s\x00%d\x00%d\x00", d.Name(), info.Size(), info.ModTime().UnixNano())
	}
	return b.String(), true
}

func declsOf(dir string, parsed map[string]*ast.File) *dirDecls {
	s, ok := stamp(dir)
	if !ok {
		return &dirDecls{none: true}
	}
	fresh := &dirDecls{stamp: s}
	v, loaded := dirs.LoadOrStore(dir, fresh)
	e := v.(*dirDecls)
	if loaded && e.stamp != s {
		dirs.Store(dir, fresh)
		e = fresh
	}
	e.once.Do(func() { e.parse(dir, parsed) })
	return e
}

func (e *dirDecls) parse(dir string, parsed map[string]*ast.File) {
	list, err := os.ReadDir(dir)
	if err != nil {
		e.none = true
		return
	}
	fset := token.NewFileSet()
	files := map[string][]*ast.File{}
	for _, d := range list {
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
			continue
		}
		path := filepath.Join(dir, d.Name())
		f, ok := parsed[path]
		if !ok {
			var err error
			if f, err = parser.ParseFile(fset, path, nil, parser.SkipObjectResolution); err != nil {
				e.none = true
				return
			}
		}
		files[f.Name.Name] = append(files[f.Name.Name], f)
	}
	if len(files) == 0 {
		e.none = true
		return
	}
	e.pkgs = map[string]*pkgDecls{}
	for name, fs := range files {
		e.pkgs[name] = count(fs)
	}
}

func count(files []*ast.File) (p *pkgDecls) {
	p = &pkgDecls{dups: map[string]bool{}}
	defer func() {
		if r := recover(); r != nil {
			p.dups, p.fault = nil, r
		}
	}()
	seen := map[string]bool{}
	for _, file := range files {
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			name := recvPrefix(fd.Recv) + fd.Name.Name
			if seen[name] {
				p.dups[name] = true
			}
			seen[name] = true
		}
	}
	return p
}

func multiplyDeclared(read map[string]*dirDecls, parsed map[string]*ast.File, dir, pkgName, name string) bool {
	e, ok := read[dir]
	if !ok {
		e = declsOf(dir, parsed)
		read[dir] = e
	}
	if e.none {
		return false
	}
	p, ok := e.pkgs[pkgName]
	if !ok {
		panic(fmt.Sprintf("unparam: no package %s among the files of %s", pkgName, dir))
	}
	if p.fault != nil {
		panic(p.fault)
	}
	return p.dups[name]
}
