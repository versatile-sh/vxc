package typed_test

import (
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

const (
	rSrc = `package r

import (
	"fmt"
	"sync"
)

type T struct {
	N int
}

func Logf(format string, args ...interface{}) { _ = format; _ = args }

func Body() int { return 1 }

var _ = fmt.Sprint
var _ sync.Mutex
`
	qSrc = `package q

import "example.com/m/r"

var V r.T

func Logf(format string, args ...interface{}) { r.Logf(format, args...) }
`
	pSrc = `package p

import "example.com/m/q"

func Use() {
	w := q.V
	_ = w
	q.Logf("%d", "x")
}
`
)

var shared = cache.NewMemory()

func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	keepOutOfUserCache(t, dir)
	files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "r/r.go": rSrc, "q/q.go": qSrc, "p/p.go": pSrc}
	for name, body := range files {
		writeFile(t, filepath.Join(dir, name), body)
	}
	return dir
}

func keepOutOfUserCache(t *testing.T, dir string) {
	t.Helper()
	user, err := os.UserCacheDir()
	if err != nil || !strings.HasPrefix(dir, user) {
		return
	}
	if os.Getenv("GOCACHE") == "" {
		t.Setenv("GOCACHE", filepath.Join(user, "go-build"))
	}
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, ".usercache"))
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func edit(t *testing.T, path, from, to string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), from) {
		t.Fatalf("%s does not contain %q", path, from)
	}
	writeFile(t, path, strings.Replace(string(b), from, to, 1))
}

func otherArch(arch string) string {
	if arch == "arm64" {
		return "amd64"
	}
	return "arm64"
}

type envLoader struct {
	typed.Loader
	edit func(*typed.Env)
}

func (l envLoader) Load(ctx context.Context, dir string, patterns []string) (typed.Env, []*typed.Package, error) {
	env, pkgs, err := l.Loader.Load(ctx, dir, patterns)
	if l.edit != nil {
		l.edit(&env)
	}
	return env, pkgs, err
}

type run struct {
	findings []string
	checked  []string
	stats    typed.Stats
}

func lint(t *testing.T, dir string, store cache.Store, loader typed.Loader, version string, names ...string) run {
	t.Helper()
	if len(names) == 0 {
		names = []string{"all"}
	}
	as, err := full.Select(names)
	if err != nil {
		t.Fatal(err)
	}
	if loader == nil {
		loader = typed.GoList{}
	}
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: loader, Store: store, Workers: 2, Version: version, Levers: typed.AllLevers()})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("errors: %v", res.Errors)
	}
	var out []string
	for _, f := range res.Findings {
		rel, _ := filepath.Rel(dir, f.Pos.Filename)
		out = append(out, fmt.Sprintf("%s:%d: %s: %s", rel, f.Pos.Line, f.Rule, f.Message))
	}
	var local []string
	for _, id := range res.Checked {
		if strings.HasPrefix(id, "example.com/m") {
			local = append(local, id)
		}
	}
	slices.Sort(local)
	return run{findings: out, checked: local, stats: res.Stats}
}

func TestCacheReplaysTheUncachedFindings(t *testing.T) {
	dir := fixture(t)
	store := shared
	cold := lint(t, dir, store, nil, "v1")
	uncached := lint(t, dir, nil, nil, "v1")
	warm := lint(t, dir, store, nil, "v1")
	if !slices.Equal(cold.findings, uncached.findings) || !slices.Equal(warm.findings, uncached.findings) {
		t.Fatalf("cold %v, warm %v, uncached %v", cold.findings, warm.findings, uncached.findings)
	}
	if warm.stats.Checked != 0 || warm.stats.Hits != warm.stats.Packages {
		t.Fatalf("warm run checked %d of %d packages", warm.stats.Checked, warm.stats.Packages)
	}
}

func TestBodyEditRechecksOnlyThatPackage(t *testing.T) {
	dir := fixture(t)
	store := shared
	lint(t, dir, store, nil, "v1")
	edit(t, filepath.Join(dir, "r/r.go"), "return 1", "x := 2\n\treturn x")
	got := lint(t, dir, store, nil, "v1")
	if !slices.Equal(got.checked, []string{"example.com/m/r"}) {
		t.Fatalf("checked %v, want only r", got.checked)
	}
}

func TestSignatureEditRechecksDependents(t *testing.T) {
	dir := fixture(t)
	store := shared
	lint(t, dir, store, nil, "v1")
	edit(t, filepath.Join(dir, "r/r.go"), "func Body() int", "func Body() int64")
	got := lint(t, dir, store, nil, "v1")
	if !slices.Equal(got.checked, []string{"example.com/m/p", "example.com/m/q", "example.com/m/r"}) {
		t.Fatalf("checked %v, want r, q and p", got.checked)
	}
}

func TestAChangeTwoImportsAwayReachesTheFindings(t *testing.T) {
	dir := fixture(t)
	store := shared
	before := lint(t, dir, store, nil, "v1", "govet", "staticcheck", "unused")
	if len(before.findings) != 0 {
		t.Fatalf("findings before the edit: %v", before.findings)
	}
	edit(t, filepath.Join(dir, "r/r.go"), "N int", "N  int\n\tmu sync.Mutex")
	locks := lint(t, dir, store, nil, "v1", "govet", "staticcheck", "unused")
	edit(t, filepath.Join(dir, "r/r.go"), "{ _ = format; _ = args }", "{ fmt.Printf(format, args...) }")
	both := lint(t, dir, store, nil, "v1", "govet", "staticcheck", "unused")
	for _, c := range []struct {
		name string
		got  run
		want []string
	}{
		{"lock field", locks, []string{"p/p.go:6: copylocks: assignment copies lock value to w: example.com/m/r.T contains sync.Mutex", "p/p.go:7: copylocks: assignment copies lock value to _: example.com/m/r.T contains sync.Mutex", "r/r.go:10: unused: field mu is unused"}},
		{"printf wrapper", both, []string{"p/p.go:6: copylocks: assignment copies lock value to w: example.com/m/r.T contains sync.Mutex", "p/p.go:7: copylocks: assignment copies lock value to _: example.com/m/r.T contains sync.Mutex", "p/p.go:8: printf: example.com/m/q.Logf format %d has arg \"x\" of wrong type string", "r/r.go:10: unused: field mu is unused"}},
	} {
		if !slices.Equal(c.got.findings, c.want) {
			t.Errorf("%s: findings %v, want %v", c.name, c.got.findings, c.want)
		}
		if uncached := lint(t, dir, nil, nil, "v1", "govet", "staticcheck", "unused"); c.name == "printf wrapper" && !slices.Equal(uncached.findings, c.got.findings) {
			t.Errorf("%s: cached %v, uncached %v", c.name, c.got.findings, uncached.findings)
		}
	}
}

func TestADependencyFromTheCacheMixesWithARecheckedOne(t *testing.T) {
	dir := fixture(t)
	store := shared
	lint(t, dir, store, nil, "v1")
	edit(t, filepath.Join(dir, "p/p.go"), "package p\n\nimport \"example.com/m/q\"", "package p\n\nimport (\n\t\"example.com/m/q\"\n\t\"example.com/m/r\"\n)\n\nvar _ r.T")
	lint(t, dir, store, nil, "v1")
	edit(t, filepath.Join(dir, "r/r.go"), "return 1", "return 3")
	edit(t, filepath.Join(dir, "p/p.go"), "_ = w", "_ = w\n\t_ = 1")
	got := lint(t, dir, store, nil, "v1")
	if !slices.Equal(got.checked, []string{"example.com/m/p", "example.com/m/r"}) {
		t.Fatalf("checked %v, want p and r with q from the cache", got.checked)
	}
}

func TestEnvironmentChangesMissTheCache(t *testing.T) {
	dir := fixture(t)
	store := cache.NewMemory()
	first := lint(t, dir, store, nil, "v1")
	for _, c := range []struct {
		name    string
		loader  typed.Loader
		version string
	}{
		{"go version", envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.GoVersion = "go1.99" }}, "v1"},
		{"GOOS", envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.GOOS += "x" }}, "v1"},
		{"GOARCH", envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.GOARCH = otherArch(e.GOARCH) }}, "v1"},
		{"cgo", envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.CgoEnabled += "x" }}, "v1"},
		{"GOFLAGS", envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.GoFlags += " -x" }}, "v1"},
		{"GOEXPERIMENT", envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.Experiment += "x" }}, "v1"},
		{"GOROOT", envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.GOROOT += "x" }}, "v1"},
		{"build tags", typed.GoList{Tags: []string{"integration"}}, "v1"},
		{"analyzer build", nil, "v2"},
	} {
		got := lint(t, dir, store, c.loader, c.version)
		if got.stats.Hits != 0 || got.stats.Checked != first.stats.Packages {
			t.Errorf("%s: %d hits, %d checked of %d packages; want every package checked", c.name, got.stats.Hits, got.stats.Checked, first.stats.Packages)
		}
	}
}

func TestListingCacheSeesANewImport(t *testing.T) {
	dir := fixture(t)
	store := shared
	loader := typed.CachedList{List: typed.GoList{}, Store: store}
	lint(t, dir, store, loader, "v1", "lostcancel")
	edit(t, filepath.Join(dir, "p/p.go"), "import \"example.com/m/q\"", "import (\n\t\"context\"\n\n\t\"example.com/m/q\"\n)\n\nfunc Leak() { _, _ = context.WithCancel(context.TODO()) }")
	got := lint(t, dir, store, loader, "v1", "lostcancel")
	want := []string{"p/p.go:9: lostcancel: the cancel function returned by context.WithCancel should be called, not discarded, to avoid a context leak"}
	if !slices.Equal(got.findings, want) {
		t.Fatalf("findings %v, want %v", got.findings, want)
	}
}

type countingLister struct {
	typed.GoList
	lists *int
}

func (c countingLister) List(ctx context.Context, dir string, patterns []string) ([]*typed.Package, error) {
	*c.lists++
	return c.GoList.List(ctx, dir, patterns)
}

func TestListingCacheKeepsTheListingOnABodyEdit(t *testing.T) {
	dir := fixture(t)
	store := cache.NewMemory()
	lists := 0
	index, err := cache.Open(t.TempDir(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	loader := typed.CachedList{List: countingLister{lists: &lists}, Store: store, Index: index}
	lint(t, dir, store, loader, "v1", "printf")
	edit(t, filepath.Join(dir, "r/r.go"), "{ _ = format; _ = args }", "{ fmt.Printf(format, args...) }")
	got := lint(t, dir, store, loader, "v1", "printf")
	if lists != 1 {
		t.Errorf("listed %d times; a body edit keeps the listing", lists)
	}
	want := []string{"p/p.go:8: printf: example.com/m/q.Logf format %d has arg \"x\" of wrong type string"}
	if !slices.Equal(got.findings, want) {
		t.Errorf("findings %v, want %v", got.findings, want)
	}
}

func TestListingCacheRelistsANewEmbedLine(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "r/data.txt"), "x")
	writeFile(t, filepath.Join(dir, "r/embed.go"), "package r\n\nimport _ `embed`\n\nvar Data string\n")
	store := cache.NewMemory()
	lists := 0
	loader := typed.CachedList{List: countingLister{lists: &lists}, Store: store}
	lint(t, dir, store, loader, "v1", "printf")
	edit(t, filepath.Join(dir, "r/embed.go"), "var Data", "//go:embed data.txt\nvar Data")
	lint(t, dir, store, loader, "v1", "printf")
	if lists != 2 {
		t.Errorf("listed %d times; a new go:embed line changes the listing", lists)
	}
}

func TestAConstantValueEditRechecksItsDependents(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "c/c.go"), "package c\n\nconst F = \"%s\"\n")
	writeFile(t, filepath.Join(dir, "u/u.go"), "package u\n\nimport (\n\t\"fmt\"\n\n\t\"example.com/m/c\"\n)\n\nfunc U() { fmt.Printf(c.F, \"x\") }\n")
	store := cache.NewMemory()
	if got := lint(t, dir, store, nil, "v1", "printf"); len(got.findings) != 0 {
		t.Fatalf("findings before the edit: %v", got.findings)
	}
	edit(t, filepath.Join(dir, "c/c.go"), `"%s"`, `"%d"`)
	got := lint(t, dir, store, nil, "v1", "printf")
	want := []string{"u/u.go:9: printf: fmt.Printf format %d has arg \"x\" of wrong type string"}
	if !slices.Equal(got.findings, want) {
		t.Fatalf("findings %v, want %v", got.findings, want)
	}
}

func wideUnusedModule(t *testing.T, files int) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/w\n\ngo 1.22\n")
	for f := range files {
		var b strings.Builder
		b.WriteString("package w\n")
		for k := range 8 {
			n := fmt.Sprintf("T%dx%d", f, k)
			fmt.Fprintf(&b, "\ntype %s struct {\n\tA, B, C, D, E, F int\n\tu int\n}\n", n)
			for _, m := range []string{"A", "B", "C", "D"} {
				fmt.Fprintf(&b, "func (x *%s) M%s() int { return x.%s }\n", n, m, m)
			}
			fmt.Fprintf(&b, "func (x *%s) um() int { return 1 }\n", n)
		}
		fmt.Fprintf(&b, "\nfunc unusedF%d() {}\n", f)
		writeFile(t, filepath.Join(dir, fmt.Sprintf("f%d.go", f)), b.String())
	}
	return dir
}

func TestUnusedScalesLinearlyWithTheExportedObjectsOfAPackage(t *testing.T) {
	as, err := full.Select([]string{"unused"})
	if err != nil {
		t.Fatal(err)
	}
	took := func(files int) (time.Duration, int) {
		dir := wideUnusedModule(t, files)
		start := time.Now()
		res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 2, Version: "v1", Levers: typed.AllLevers()})
		if err != nil || len(res.Errors) > 0 {
			t.Fatal(err, res.Errors)
		}
		return time.Since(start), len(res.Findings)
	}
	var small, large time.Duration
	for range 3 {
		s, smallFound := took(60)
		l, largeFound := took(240)
		if smallFound != 60*17 || largeFound != 240*17 {
			t.Fatalf("findings %d and %d, want 1020 and 4080", smallFound, largeFound)
		}
		small, large = s, l
		if large <= 8*small+time.Second {
			return
		}
	}
	t.Fatalf("4x the objects took %v against %v on each of 3 tries: unused is superlinear in the exported objects of a package", large, small)
}

func TestSharedImportsGiveTheSameFindings(t *testing.T) {
	dir := fixture(t)
	edit(t, filepath.Join(dir, "r/r.go"), "N int", "N  int\n\tmu sync.Mutex")
	edit(t, filepath.Join(dir, "r/r.go"), "{ _ = format; _ = args }", "{ fmt.Printf(format, args...) }")
	as, err := full.Select([]string{"all"})
	if err != nil {
		t.Fatal(err)
	}
	var got [2][]string
	for i, shared := range []bool{true, false} {
		levers := typed.AllLevers()
		levers.SharedImports = shared
		res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 4, Version: "v1", Levers: levers})
		if err != nil || len(res.Errors) > 0 {
			t.Fatal(err, res.Errors)
		}
		for _, f := range res.Findings {
			got[i] = append(got[i], fmt.Sprintf("%d:%s:%s", f.Pos.Line, f.Rule, f.Message))
		}
	}
	if len(got[0]) == 0 || !slices.Equal(got[0], got[1]) {
		t.Fatalf("shared imports %v, per node %v", got[0], got[1])
	}
}

func TestAMemoryBudgetChangesNothingButTheOrder(t *testing.T) {
	dir := fixture(t)
	edit(t, filepath.Join(dir, "r/r.go"), "{ _ = format; _ = args }", "{ fmt.Printf(format, args...) }")
	as, err := full.Select([]string{"all"})
	if err != nil {
		t.Fatal(err)
	}
	var got [3][]string
	for i, budget := range []int64{0, 1, 4 << 10} {
		res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 4, Version: "v1", Levers: typed.AllLevers(), Budget: budget})
		if err != nil || len(res.Errors) > 0 {
			t.Fatal(err, res.Errors)
		}
		for _, f := range res.Findings {
			got[i] = append(got[i], fmt.Sprintf("%d:%s:%s", f.Pos.Line, f.Rule, f.Message))
		}
	}
	if len(got[0]) == 0 || !slices.Equal(got[0], got[1]) || !slices.Equal(got[0], got[2]) {
		t.Fatalf("no budget %v, one byte %v, 4 KiB %v", got[0], got[1], got[2])
	}
}

func TestAUniverseKeptAcrossRunsGivesTheFindingsOfAFreshRun(t *testing.T) {
	dir := fixture(t)
	as, err := full.Select([]string{"all"})
	if err != nil {
		t.Fatal(err)
	}
	u := typed.NewUniverse()
	store := cache.NewMemory()
	edits := []func(){
		func() {},
		func() { edit(t, filepath.Join(dir, "p/p.go"), "_ = w", "_ = w\n\t_ = 1") },
		func() { edit(t, filepath.Join(dir, "r/r.go"), "N int", "N  int\n\tmu sync.Mutex") },
		func() {
			edit(t, filepath.Join(dir, "r/r.go"), "{ _ = format; _ = args }", "{ fmt.Printf(format, args...) }")
		},
	}
	for i, e := range edits {
		e()
		res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Store: store, Workers: 2, Version: "v1", Levers: typed.AllLevers(), Universe: u})
		if err != nil || len(res.Errors) > 0 {
			t.Fatal(err, res.Errors)
		}
		fresh := lint(t, dir, nil, nil, "v1")
		var got []string
		for _, f := range res.Findings {
			rel, _ := filepath.Rel(dir, f.Pos.Filename)
			got = append(got, fmt.Sprintf("%s:%d: %s: %s", rel, f.Pos.Line, f.Rule, f.Message))
		}
		if !slices.Equal(got, fresh.findings) {
			t.Errorf("edit %d: universe %v, fresh %v", i, got, fresh.findings)
		}
	}
}

func TestSharedImportsKeepTestVariantsApart(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "r/export_test.go"), "package r\n\nfunc Hidden() T { return T{N: 1} }\n")
	writeFile(t, filepath.Join(dir, "r/r_ext_test.go"), "package r_test\n\nimport (\n\t\"fmt\"\n\t\"testing\"\n\n\t\"example.com/m/q\"\n\t\"example.com/m/r\"\n)\n\nfunc TestHidden(t *testing.T) {\n\t_ = q.V\n\tfmt.Printf(\"%s\", r.Hidden())\n}\n")
	as, err := full.Select([]string{"all"})
	if err != nil {
		t.Fatal(err)
	}
	var got [2][]string
	for i, shared := range []bool{true, false} {
		levers := typed.AllLevers()
		levers.SharedImports = shared
		res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 4, Version: "v1", Levers: levers})
		if err != nil || len(res.Errors) > 0 {
			t.Fatal(err, res.Errors)
		}
		for _, f := range res.Findings {
			got[i] = append(got[i], fmt.Sprintf("%s:%d:%s:%s", filepath.Base(f.Pos.Filename), f.Pos.Line, f.Rule, f.Message))
		}
	}
	want := "r_ext_test.go:13:printf:fmt.Printf format %s has arg r.Hidden() of wrong type example.com/m/r.T"
	if !slices.Contains(got[0], want) || !slices.Equal(got[0], got[1]) {
		t.Fatalf("shared imports %v, per node %v, want both with %q", got[0], got[1], want)
	}
}

type markFact struct{ Name string }

func (*markFact) AFact() {}

var markAnalyzer = &analysis.Analyzer{
	Name:      "mark",
	Doc:       "marks every function and reports calls to marked functions of other packages",
	FactTypes: []analysis.Fact{new(markFact)},
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.FuncDecl:
					if obj := pass.TypesInfo.Defs[n.Name]; obj != nil {
						pass.ExportObjectFact(obj, &markFact{Name: obj.Name()})
					}
				case *ast.SelectorExpr:
					var m markFact
					if obj := pass.TypesInfo.Uses[n.Sel]; obj != nil && obj.Pkg() != pass.Pkg && pass.ImportObjectFact(obj, &m) {
						pass.Reportf(n.Pos(), "calls marked %s", m.Name)
					}
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestAnAnalyzerOutsideTheRegistryKeepsItsFactsThroughTheCache(t *testing.T) {
	dir := fixture(t)
	store := cache.NewMemory()
	as := []typed.Analyzer{{Analyzer: markAnalyzer}}
	var got [2][]string
	for i := range got {
		if i == 1 {
			edit(t, filepath.Join(dir, "p/p.go"), "_ = w", "_ = w\n\t_ = 1")
		}
		res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Store: store, Workers: 2, Version: "v1", Levers: typed.AllLevers()})
		if err != nil || len(res.Errors) > 0 {
			t.Fatal(err, res.Errors)
		}
		for _, f := range res.Findings {
			got[i] = append(got[i], fmt.Sprintf("%s:%s", filepath.Base(f.Pos.Filename), f.Message))
		}
	}
	if len(got[0]) == 0 || !slices.Equal(got[0], got[1]) {
		t.Fatalf("first run %v, after an edit with the dependencies from the cache %v", got[0], got[1])
	}
}

func TestPrefilterSkipsPackagesNoAnalyzerCanReport(t *testing.T) {
	dir := fixture(t)
	got := lint(t, dir, nil, nil, "v1", "errorsas")
	if got.stats.Prefilter != got.stats.Roots {
		t.Fatalf("prefiltered %d of %d roots; none imports errors", got.stats.Prefilter, got.stats.Roots)
	}
}

func TestSchemaListsTheTypedAnalyzers(t *testing.T) {
	raw, err := os.ReadFile("../../docs/vxlint.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties struct {
			Typed struct {
				Items struct {
					Enum []string `json:"enum"`
				} `json:"items"`
			} `json:"typed"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	if want := append(full.Names(), "govet", "staticcheck", "versatile", "all"); !slices.Equal(schema.Properties.Typed.Items.Enum, want) {
		t.Fatalf("schema typed = %v, engine = %v", schema.Properties.Typed.Items.Enum, want)
	}
}

func vendorFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":                    "module example.com/m\n\ngo 1.22\n\nrequire example.com/v v1.0.0\n",
		"vendor/modules.txt":        "# example.com/v v1.0.0\n## explicit; go 1.22\nexample.com/v\n",
		"vendor/example.com/v/v.go": "package v\n\nfunc Logf(format string, args ...interface{}) { _ = format; _ = args }\n\nfunc Body() int { return 1 }\n",
		"p/p.go":                    "package p\n\nimport \"example.com/v\"\n\nfunc Use() { v.Logf(\"%d\", \"x\") }\n",
	}
	for name, body := range files {
		writeFile(t, filepath.Join(dir, name), body)
	}
	return dir
}

func lintTiers(t *testing.T, dir string, loader typed.Loader, store, deps cache.Store, levers typed.Levers) (findings []string, checked []string) {
	t.Helper()
	as, err := full.Select([]string{"all"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: loader, Store: store, DepStore: deps, Workers: 2, Version: "v1", Levers: levers})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("errors: %v", res.Errors)
	}
	for _, f := range res.Findings {
		findings = append(findings, fmt.Sprintf("%s:%d: %s", filepath.Base(f.Pos.Filename), f.Pos.Line, f.Rule))
	}
	for _, id := range res.Checked {
		if strings.HasPrefix(id, "example.com/") {
			checked = append(checked, id)
		}
	}
	slices.Sort(checked)
	return findings, checked
}

func TestVendoredPackagesLiveInTheDependencyTier(t *testing.T) {
	dir := vendorFixture(t)
	deps := cache.NewMemory()
	cold, checked := lintTiers(t, dir, typed.GoList{}, cache.NewMemory(), deps, typed.AllLevers())
	if len(cold) == 0 || !slices.Equal(checked, []string{"example.com/m/p", "example.com/v"}) {
		t.Fatalf("cold run: findings %v, checked %v", cold, checked)
	}
	warm, checked := lintTiers(t, dir, typed.GoList{}, cache.NewMemory(), deps, typed.AllLevers())
	if !slices.Equal(warm, cold) || !slices.Equal(checked, []string{"example.com/m/p"}) {
		t.Fatalf("results cleaned, dependency tier kept: findings %v (cold %v), checked %v, want only p", warm, cold, checked)
	}
	edit(t, filepath.Join(dir, "vendor/example.com/v/v.go"), "return 1", "x := 2\n\treturn x")
	_, checked = lintTiers(t, dir, typed.GoList{}, cache.NewMemory(), deps, typed.AllLevers())
	if !slices.Contains(checked, "example.com/v") {
		t.Fatalf("an edited vendored file is checked again, checked %v", checked)
	}
	off := typed.AllLevers()
	off.VendorDeps = false
	_, checked = lintTiers(t, dir, typed.GoList{}, cache.NewMemory(), deps, off)
	if !slices.Equal(checked, []string{"example.com/m/p", "example.com/v"}) {
		t.Fatalf("lever off: vendored packages stay in the project tier, checked %v", checked)
	}
}

func TestAHandEditedVendoredFileMissesTheDependencyTier(t *testing.T) {
	dir := vendorFixture(t)
	index, err := cache.Open(t.TempDir(), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	listing, deps := cache.NewMemory(), cache.NewMemory()
	loader := typed.CachedList{List: typed.GoList{}, Store: listing, Index: index}
	lintTiers(t, dir, loader, cache.NewMemory(), deps, typed.AllLevers())
	_, checked := lintTiers(t, dir, loader, cache.NewMemory(), deps, typed.AllLevers())
	if !slices.Equal(checked, []string{"example.com/m/p"}) {
		t.Fatalf("unedited vendor/ hits the dependency tier, checked %v", checked)
	}
	edit(t, filepath.Join(dir, "vendor/example.com/v/v.go"), "return 1", "return 2")
	_, checked = lintTiers(t, dir, loader, cache.NewMemory(), deps, typed.AllLevers())
	if !slices.Contains(checked, "example.com/v") {
		t.Fatalf("a hand edit inside vendor/ must miss the cache, checked %v", checked)
	}
}
