package app

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

var gcOnlyDirectives = [][]byte{[]byte("//go:linkname"), []byte("//go:wasmimport"), []byte("//go:wasmexport"), []byte("//go:cgo_")}

func gcOnlyRisk(pkgs []listedPackage) []string {
	var local []listedPackage
	for _, p := range pkgs {
		if !p.Standard && p.ForTest == "" && !strings.Contains(p.ImportPath, " ") && editable(p.Module) {
			local = append(local, p)
		}
	}
	risky := make([]bool, len(local))
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := range next {
				p := local[i]
				risky[i] = len(p.SFiles)+len(p.SysoFiles) > 0 || slices.ContainsFunc(slices.Concat(p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles), func(f string) bool { return fileRisk(filepath.Join(p.Dir, f)) })
			}
		})
	}
	for i := range local {
		next <- i
	}
	close(next)
	wg.Wait()
	var out []string
	for i, p := range local {
		if risky[i] {
			out = append(out, p.ImportPath)
		}
	}
	return out
}

func editable(m *listedModule) bool {
	return m == nil || m.Main || m.Replace != nil && m.Replace.Version == ""
}

func fileRisk(path string) bool {
	src, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return false
	}
	for _, d := range gcOnlyDirectives {
		if bytes.Contains(src, d) {
			return true
		}
	}
	f, _ := parser.ParseFile(token.NewFileSet(), path, src, parser.SkipObjectResolution)
	if f == nil {
		return false
	}
	return slices.ContainsFunc(f.Decls, func(d ast.Decl) bool {
		fn, ok := d.(*ast.FuncDecl)
		return ok && fn.Body == nil
	})
}

func compileFails(root, modRoot string, risky []string, build buildFlags) bool {
	if len(risky) == 0 {
		return false
	}
	out, _, err := goOutput(root, modRoot, []string{"list", "-e", "-test", "-export", "-json=ImportPath,Error,DepsErrors"}, risky, build)
	if err != nil {
		return true
	}
	return slices.ContainsFunc(decodeList(out), func(p listedPackage) bool { return p.Error != nil || len(p.DepsErrors) > 0 })
}
