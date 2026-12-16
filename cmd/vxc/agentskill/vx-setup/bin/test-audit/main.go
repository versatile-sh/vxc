// Command test-audit reports how the Go tests of a module are classified, which big tests have no subtests,
// which serial tests could be parallel and where setup is shared; -json adds the times of a go test -json run.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type testInfo struct {
	Pkg, File, Name       string
	Lines                 int
	Class                 string
	Subtests              int
	InLoop                bool
	Parallel, SubParallel bool
	Blocker               string
	UsesShort             bool
	Tags                  string
	Needs                 string
	Seconds               float64
	PkgSeconds            float64
	Measured              bool
}

type pkgInfo struct {
	Dir        string
	TestMain   bool
	Once       bool
	SharedVars []string
	Tests      int
}

var integrationImports = []string{"database/sql", "net/http/httptest", "os/exec", "testcontainers", "dockertest", "docker", "gorm.io", "redis", "kafka", "grpc"}

func main() {
	events := flag.String("json", "", "go test -json output to read measured times from")
	big := flag.Int("big", 60, "body lines above which a test without subtests is reported as big")
	flag.Parse()
	root := "."
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		fmt.Fprintf(os.Stderr, "test-audit: %s is not a directory\n", root)
		os.Exit(2)
	}
	tests, pkgs := scan(root, *big)
	for _, t := range tests {
		if r, err := filepath.Rel(root, t.File); err == nil {
			t.File = r
		}
	}
	if *events != "" {
		applyTimes(*events, root, tests)
	}
	report(tests, pkgs, *big, *events != "")
}

func scan(root string, big int) ([]*testInfo, map[string]*pkgInfo) {
	fset := token.NewFileSet()
	var tests []*testInfo
	pkgs := map[string]*pkgInfo{}
	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if unreadable(path, err) {
			return nil
		}
		if d.IsDir() {
			n := d.Name()
			if n == "vendor" || n == "testdata" || n == "node_modules" || (strings.HasPrefix(n, ".") && n != ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f := parseTest(fset, path)
		if f == nil {
			return nil
		}
		dir := filepath.Dir(path)
		p := pkgs[dir]
		if p == nil {
			p = &pkgInfo{Dir: dir}
			pkgs[dir] = p
		}
		tags := buildTags(f)
		heavy := false
		for _, im := range f.Imports {
			for _, s := range integrationImports {
				if strings.Contains(im.Path.Value, s) {
					heavy = true
				}
			}
		}
		needs := fileNeeds(f)
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok == token.VAR {
					for _, sp := range d.Specs {
						vs := sp.(*ast.ValueSpec)
						for i, v := range vs.Values {
							if _, ok := v.(*ast.CallExpr); ok && i < len(vs.Names) && vs.Names[i].Name != "_" {
								p.SharedVars = append(p.SharedVars, vs.Names[i].Name)
							}
						}
					}
				}
			case *ast.FuncDecl:
				if d.Recv != nil || d.Body == nil {
					continue
				}
				if d.Name.Name == "TestMain" {
					p.TestMain = true
					continue
				}
				if !strings.HasPrefix(d.Name.Name, "Test") || !takesT(d) {
					continue
				}
				ti := inspect(fset, path, d, tags, heavy)
				ti.Needs = needs
				ti.Pkg = dir
				p.Tests++
				tests = append(tests, ti)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Once" {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == "sync" {
					p.Once = true
				}
			}
			return true
		})
		return nil
	})
	if walkErr != nil {
		fmt.Fprintln(os.Stderr, "test-audit:", walkErr)
	}
	return tests, pkgs
}

func fileNeeds(f *ast.File) string {
	var need []string
	docker, network := false, false
	for _, im := range f.Imports {
		if strings.Contains(im.Path.Value, "testcontainers") || strings.Contains(im.Path.Value, "dockertest") || strings.Contains(im.Path.Value, "docker/docker") {
			docker = true
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.BasicLit:
			if v.Kind == token.STRING {
				l := strings.ToLower(v.Value)
				if strings.Contains(l, "docker") || strings.Contains(l, "podman") {
					docker = true
				}
			}
		case *ast.CallExpr:
			if sel, ok := v.Fun.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok {
					if id.Name == "net" && strings.HasPrefix(sel.Sel.Name, "Dial") || id.Name == "http" && (sel.Sel.Name == "Get" || sel.Sel.Name == "Post") {
						network = true
					}
				}
			}
		}
		return true
	})
	if docker {
		need = append(need, "docker")
	}
	if network {
		need = append(need, "network")
	}
	return strings.Join(need, "+")
}

func takesT(d *ast.FuncDecl) bool {
	ps := d.Type.Params.List
	if len(ps) != 1 {
		return false
	}
	st, ok := ps[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := st.X.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "T"
}

func buildTags(f *ast.File) string {
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if strings.HasPrefix(c.Text, "//go:build ") {
				return strings.TrimPrefix(c.Text, "//go:build ")
			}
		}
	}
	return ""
}

func inspect(fset *token.FileSet, path string, d *ast.FuncDecl, tags string, heavy bool) *testInfo {
	ti := &testInfo{File: path, Name: d.Name.Name, Tags: tags}
	ti.Lines = fset.Position(d.End()).Line - fset.Position(d.Pos()).Line + 1
	tparam := ""
	if n := d.Type.Params.List[0].Names; len(n) > 0 {
		tparam = n[0].Name
	}
	var walk func(n ast.Node, inLoop bool, inSub bool)
	walk = func(n ast.Node, inLoop bool, inSub bool) {
		ast.Inspect(n, func(x ast.Node) bool {
			switch v := x.(type) {
			case *ast.RangeStmt:
				walk(v.Body, true, inSub)
				return false
			case *ast.ForStmt:
				walk(v.Body, true, inSub)
				return false
			case *ast.CallExpr:
				sel, ok := v.Fun.(*ast.SelectorExpr)
				if !ok {
					if id, ok := v.Fun.(*ast.Ident); ok && id.Name == "Short" {
						ti.UsesShort = true
					}
					return true
				}
				if pk, ok := sel.X.(*ast.Ident); ok {
					switch {
					case pk.Name == "testing" && sel.Sel.Name == "Short":
						ti.UsesShort = true
					case pk.Name == "os" && (sel.Sel.Name == "Setenv" || sel.Sel.Name == "Chdir"):
						ti.Blocker = "os." + sel.Sel.Name
					case pk.Name == tparam && sel.Sel.Name == "Run" && !inSub:
						ti.Subtests++
						if inLoop {
							ti.InLoop = true
						}
						if len(v.Args) == 2 {
							if fl, ok := v.Args[1].(*ast.FuncLit); ok {
								sub := false
								ast.Inspect(fl.Body, func(y ast.Node) bool {
									if c, ok := y.(*ast.CallExpr); ok {
										if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Parallel" {
											sub = true
										}
									}
									return true
								})
								if sub {
									ti.SubParallel = true
								}
							}
						}
					case pk.Name == tparam && sel.Sel.Name == "Parallel":
						if !inSub {
							ti.Parallel = true
						}
					case pk.Name == tparam && (sel.Sel.Name == "Setenv" || sel.Sel.Name == "Chdir"):
						ti.Blocker = "t." + sel.Sel.Name
					}
				}
			}
			return true
		})
	}
	walk(d.Body, false, false)
	switch {
	case strings.Contains(tags, "e2e") || strings.Contains(d.Name.Name, "E2E") || strings.Contains(d.Name.Name, "EndToEnd"):
		ti.Class = "e2e"
	case strings.Contains(tags, "integration") || strings.Contains(d.Name.Name, "Integration") || heavy:
		ti.Class = "integration"
	default:
		ti.Class = "unit"
	}
	return ti
}

func applyTimes(file, root string, tests []*testInfo) {
	fh, err := os.Open(filepath.Clean(file))
	if err != nil {
		fmt.Fprintln(os.Stderr, "test-audit:", err)
		return
	}
	defer fh.Close()
	type ev struct {
		Action, Package, Test string
		Elapsed               float64
	}
	byKey := map[string]float64{}
	pkgSec := map[string]float64{}
	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var e ev
		if json.Unmarshal(sc.Bytes(), &e) != nil || e.Action != "pass" && e.Action != "fail" {
			continue
		}
		if e.Test == "" {
			pkgSec[e.Package] = e.Elapsed
		} else if !strings.Contains(e.Test, "/") {
			byKey[e.Package+"|"+e.Test] = e.Elapsed
		}
	}
	for _, t := range tests {
		rel, err := filepath.Rel(root, t.Pkg)
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		for k, v := range byKey {
			i := strings.LastIndex(k, "|")
			pkg := k[:i]
			if k[i+1:] != t.Name {
				continue
			}
			if rel == "." || pkg == rel || strings.HasSuffix(pkg, "/"+rel) {
				t.Seconds, t.Measured, t.PkgSeconds = v, true, pkgSec[pkg]
			}
		}
	}
}

func report(tests []*testInfo, pkgs map[string]*pkgInfo, big int, measured bool) {
	cls := map[string]int{}
	short, tagged, serial, blocked := 0, 0, 0, 0
	for _, t := range tests {
		cls[t.Class]++
		if t.UsesShort {
			short++
		}
		if t.Tags != "" {
			tagged++
		}
		if !t.Parallel {
			serial++
			if t.Blocker != "" {
				blocked++
			}
		}
	}
	fmt.Printf("# Test audit\n\n%d top-level tests in %d packages.\n\n", len(tests), len(pkgs))
	fmt.Println("| classification | tests |\n|---|---|")
	for _, c := range []string{"unit", "integration", "e2e"} {
		fmt.Printf("| %s | %d |\n", c, cls[c])
	}
	fmt.Printf("\n| signal | tests |\n|---|---|\n| files with a build tag | %d |\n| tests that read `testing.Short()` | %d |\n| tests without `t.Parallel()` | %d |\n| of those, blocked by Setenv or Chdir | %d |\n\n", tagged, short, serial, blocked)

	var bigNoSub, serialSubs, tableSerial []*testInfo
	for _, t := range tests {
		if isCutCandidate(t, big, measured) {
			bigNoSub = append(bigNoSub, t)
		}
		if t.Subtests > 1 && !t.SubParallel && !t.Parallel && t.Blocker == "" {
			serialSubs = append(serialSubs, t)
		}
		if t.Subtests == 0 && !t.Parallel && t.Blocker == "" && t.Lines < big && t.Class == "unit" {
			tableSerial = append(tableSerial, t)
		}
	}
	sort.Slice(bigNoSub, func(i, j int) bool {
		return bigNoSub[i].Seconds+float64(bigNoSub[i].Lines)/1e3 > bigNoSub[j].Seconds+float64(bigNoSub[j].Lines)/1e3
	})
	sort.Slice(serialSubs, func(i, j int) bool { return serialSubs[i].Subtests > serialSubs[j].Subtests })

	fmt.Printf("## A. Big tests with no subtests (cut candidates, %d)\n\nvtc cuts a dominant test only by its first-level subtests. Rule: with a measurement (`-json`), a measured test of at least %.0f s with no `t.Run`; without one, a test of at least %d lines.\n\n", len(bigNoSub), cutSeconds, big)
	if verdict := noLongTests(tests, bigNoSub, measured); verdict != "" {
		fmt.Println(verdict + "\n")
	}
	fmt.Println("| test | lines | seconds | class | file |\n|---|---|---|---|---|")
	for i, t := range bigNoSub {
		if i == 25 {
			break
		}
		fmt.Printf("| %s | %d | %s | %s | %s |\n", t.Name, t.Lines, sec(t), t.Class, t.File)
	}
	fmt.Printf("\n## B. Tests with subtests that run serially (parallel candidates, %d)\n\nVerify each for shared state (globals, files, ports, env) before adding `t.Parallel()` to the test and to the subtests.\n\n", len(serialSubs))
	fmt.Println("| test | subtests | in a loop (table-driven) | seconds | file |\n|---|---|---|---|---|")
	for i, t := range serialSubs {
		if i == 25 {
			break
		}
		fmt.Printf("| %s | %d | %v | %s | %s |\n", t.Name, t.Subtests, t.InLoop, sec(t), t.File)
	}
	fmt.Printf("\n## C. Small serial unit tests (%d)\n\nUnit tests of fewer than %d lines with no `t.Parallel()` and no Setenv or Chdir. Parallel only helps when a package has many of them or each waits; measure before adding.\n", len(tableSerial), big)

	fmt.Println("\n## D. Tests that need Docker or network (decide the scope with the user)\n\nFile-level hints: a Docker string or import, `net.Dial*`, `http.Get` or `http.Post`. Such tests fail offline, so a benchmark scope either excludes their packages or the user confirms the environment has them.")
	fmt.Println("| package | tests | needs |\n|---|---|---|")
	needByPkg := map[string]map[string]int{}
	for _, t := range tests {
		if t.Needs != "" {
			if needByPkg[t.Pkg] == nil {
				needByPkg[t.Pkg] = map[string]int{}
			}
			needByPkg[t.Pkg][t.Needs]++
		}
	}
	var np []string
	for k := range needByPkg {
		np = append(np, k)
	}
	sort.Strings(np)
	for _, k := range np {
		for need, n := range needByPkg[k] {
			fmt.Printf("| %s | %d | %s |\n", k, n, need)
		}
	}
	fmt.Println("\n## E. Shared setup\n\n| package | TestMain | sync.Once | package vars from a call | tests |\n|---|---|---|---|---|")
	var dirs []string
	for d, p := range pkgs {
		if p.TestMain || p.Once || len(p.SharedVars) > 0 {
			dirs = append(dirs, d)
		}
	}
	sort.Strings(dirs)
	for _, d := range dirs {
		p := pkgs[d]
		fmt.Printf("| %s | %v | %v | %s | %d |\n", d, p.TestMain, p.Once, strings.Join(p.SharedVars, ", "), p.Tests)
	}
	fmt.Println("\nA package with a `TestMain` runs whole; a shared setup shared by many tests is paid once per package process, so cutting the package into more processes repeats it.")
}

const cutSeconds = 2.0

func isCutCandidate(t *testInfo, big int, measured bool) bool {
	if t.Subtests != 0 {
		return false
	}
	if measured && t.Measured {
		return t.Seconds >= cutSeconds
	}
	return t.Lines >= big
}

func noLongTests(tests, candidates []*testInfo, measured bool) string {
	if !measured || len(candidates) > 0 {
		return ""
	}
	slowest := 0.0
	for _, t := range tests {
		if t.Measured && t.Seconds > slowest {
			slowest = t.Seconds
		}
	}
	return fmt.Sprintf("No long tests: the slowest measured test takes %.1f s, under %.0f s. No test dominates the suite, so cutting tests or sharding them by subtest does not help here.", slowest, cutSeconds)
}

func sec(t *testInfo) string {
	if !t.Measured {
		return "-"
	}
	return fmt.Sprintf("%.1f", t.Seconds)
}

func unreadable(path string, err error) bool {
	if err == nil {
		return false
	}
	fmt.Fprintln(os.Stderr, "test-audit: skipped", path+":", err)
	return true
}

func parseTest(fset *token.FileSet, path string) *ast.File {
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		fmt.Fprintln(os.Stderr, "test-audit: skipped", path+":", err)
		return nil
	}
	return f
}
