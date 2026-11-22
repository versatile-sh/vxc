package service_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile/core/doccomment"
	"github.com/versatile-sh/go-versatile/core/layout"
	"github.com/versatile-sh/go-versatile/port"
	"github.com/versatile-sh/go-versatile/service"
	"github.com/versatile-sh/go-versatile/source"
)

func corpus(tb testing.TB, packages, filesPer int) []string {
	tb.Helper()
	root := tb.TempDir()
	var paths []string
	for p := range packages {
		dir := filepath.Join(root, fmt.Sprintf("p%03d", p))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			tb.Fatal(err)
		}
		for f := range filesPer {
			var b strings.Builder
			fmt.Fprintf(&b, "package p%03d\n\n", p)
			for i := range 20 {
				switch i % 4 {
				case 0:
					fmt.Fprintf(&b, "// F%d_%d is documented.\nfunc F%d_%d() {}\n\n", f, i, f, i)
				case 1:
					fmt.Fprintf(&b, "func G%d_%d() {}\n\n", f, i)
				case 2:
					fmt.Fprintf(&b, "func h%d_%d() int {\n\t// inline\n\treturn %d\n}\n\n", f, i, i)
				default:
					fmt.Fprintf(&b, "// T%d_%d is long.\n// Two.\n// Three.\ntype T%d_%d struct{ X int // x\n}\n\n", f, i, f, i)
				}
			}
			path := filepath.Join(dir, fmt.Sprintf("f%02d.go", f))
			if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
				tb.Fatal(err)
			}
			paths = append(paths, path)
		}
	}
	return paths
}

func run(files []string, workers int, s service.Schedule) service.Result {
	return service.Lint(files, service.Options{Rules: []port.SyntaxRule{doccomment.Rule{}}, Load: source.Load, Workers: workers, Schedule: s})
}

func TestEveryScheduleAndWorkerCountGivesTheSameFindings(t *testing.T) {
	files := corpus(t, 12, 7)
	base := run(files, 1, service.Pool)
	if len(base.Findings) != 12*7*20 {
		t.Fatalf("baseline found %d, want %d", len(base.Findings), 12*7*20)
	}
	for _, s := range []service.Schedule{service.Pool, service.PackageBatch, service.StaticShards, service.GoroutinePerFile} {
		for _, w := range []int{1, 2, 3, 8, 64} {
			got := run(files, w, s)
			if !slices.Equal(got.Findings, base.Findings) {
				t.Fatalf("schedule %d with %d workers differs from the baseline", s, w)
			}
		}
	}
}

func TestFindingsAreSortedByPosition(t *testing.T) {
	res := run(corpus(t, 3, 3), 4, service.Pool)
	if !slices.IsSortedFunc(res.Findings, func(a, b port.Finding) int {
		return strings.Compare(fmt.Sprintf("%s\x00%09d\x00%09d", a.Pos.Filename, a.Pos.Line, a.Pos.Column), fmt.Sprintf("%s\x00%09d\x00%09d", b.Pos.Filename, b.Pos.Line, b.Pos.Column))
	}) {
		t.Fatal("findings are not sorted by file, line and column")
	}
}

func TestLoadErrorsParseErrorsAndExclusionsAreCounted(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	files := []string{
		write("ok.go", "package p\n"),
		write("broken.go", "package p\nfunc {\n"),
		write("skip.go", "//go:build ignore\n\npackage p\n"),
		filepath.Join(dir, "missing.go"),
	}
	res := run(files, 2, service.Pool)
	if res.Files != 4 || res.Excluded != 1 || len(res.Errors) != 2 {
		t.Fatalf("files=%d excluded=%d errors=%v", res.Files, res.Excluded, res.Errors)
	}
}

func TestZeroWorkersFallsBackToGOMAXPROCS(t *testing.T) {
	if res := run(corpus(t, 1, 2), 0, service.Pool); len(res.Findings) != 2*20 {
		t.Fatalf("found %d, want %d", len(res.Findings), 2*20)
	}
}

func BenchmarkLint(b *testing.B) {
	files := corpus(b, 40, 10)
	for _, s := range []struct {
		name string
		s    service.Schedule
	}{{"pool", service.Pool}, {"batch", service.PackageBatch}, {"shards", service.StaticShards}, {"perfile", service.GoroutinePerFile}} {
		b.Run(s.name, func(b *testing.B) {
			for b.Loop() {
				run(files, 4, s.s)
			}
		})
	}
}

func TestModuleMapsFilesToImportPaths(t *testing.T) {
	m := service.Module{Root: filepath.FromSlash("/w/repo"), Path: "example.com/m"}
	cases := map[string]string{
		"/w/repo/a.go":          "example.com/m",
		"/w/repo/core/x/x.go":   "example.com/m/core/x",
		"/w/other/b.go":         "",
		"/w/repo/../repo2/c.go": "",
	}
	for file, want := range cases {
		if got := m.PkgPath(filepath.FromSlash(file)); got != want {
			t.Errorf("PkgPath(%s) = %q, want %q", file, got, want)
		}
	}
	if got := (service.Module{}).PkgPath("/w/repo/a.go"); got != "" {
		t.Errorf("zero Module gave %q", got)
	}
}

type recordRule struct{ seen chan port.File }

func (recordRule) Name() string { return "record" }

func (r recordRule) Check(f port.File, _ port.Report) { r.seen <- f }

func TestRulesReceiveThePathAndThePackagePath(t *testing.T) {
	files := corpus(t, 1, 1)
	root := filepath.Dir(filepath.Dir(files[0]))
	seen := make(chan port.File, 1)
	service.Lint(files, service.Options{Rules: []port.SyntaxRule{recordRule{seen}}, Load: source.Load, Workers: 1, Module: service.Module{Root: root, Path: "example.com/m"}})
	f := <-seen
	if f.Path != files[0] || f.PkgPath != "example.com/m/p000" || f.Rel != "p000" || f.Module != "example.com/m" {
		t.Fatalf("path=%s pkg=%s rel=%q module=%s", f.Path, f.PkgPath, f.Rel, f.Module)
	}
}

func TestRelativeFilePathsAreResolvedAgainstTheModuleRoot(t *testing.T) {
	files := corpus(t, 1, 1)
	root := filepath.Dir(filepath.Dir(files[0]))
	t.Chdir(root)
	seen := make(chan port.File, 1)
	service.Lint([]string{filepath.Join("p000", "f00.go")}, service.Options{Rules: []port.SyntaxRule{recordRule{seen}}, Load: source.Load, Workers: 1, Module: service.Module{Root: root, Path: "example.com/m"}})
	if f := <-seen; f.PkgPath != "example.com/m/p000" || f.Rel != "p000" {
		t.Fatalf("pkg=%s rel=%q", f.PkgPath, f.Rel)
	}
}

func TestErrorsAreSortedByPath(t *testing.T) {
	root := t.TempDir()
	var files []string
	for _, name := range []string{"c.go", "a.go", "b.go"} {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte("package\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, path)
	}
	res := service.Lint(files, service.Options{Load: source.Load, Workers: 1})
	var got []string
	for _, err := range res.Errors {
		got = append(got, filepath.Base(strings.SplitN(err.Error(), ":", 2)[0]))
	}
	if !slices.Equal(got, []string{"a.go", "b.go", "c.go"}) {
		t.Fatalf("errors in order %v", got)
	}
}

func TestPackageScopedFindingIsReportedOncePerPackage(t *testing.T) {
	root := t.TempDir()
	var files []string
	for name, pkg := range map[string]string{"c.go": "util", "b.go": "util", "a_test.go": "util", "x_test.go": "util_test"} {
		path := filepath.Join(root, "util", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("package "+pkg+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, path)
	}
	for _, s := range []service.Schedule{service.Pool, service.PackageBatch, service.StaticShards, service.GoroutinePerFile} {
		res := service.Lint(files, service.Options{Rules: []port.SyntaxRule{layout.Rule{}}, Load: source.Load, Schedule: s, Module: service.Module{Root: root, Path: "example.com/m"}})
		var got []string
		for _, f := range res.Findings {
			got = append(got, filepath.Base(f.Pos.Filename))
		}
		if !slices.Equal(got, []string{"b.go", "x_test.go"}) {
			t.Fatalf("schedule %v: got %v, want [b.go x_test.go]", s, got)
		}
	}
}
