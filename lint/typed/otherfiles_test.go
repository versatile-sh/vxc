package typed_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

var otherFilesProbe = &analysis.Analyzer{
	Name: "otherfilesprobe",
	Doc:  "reports the non-Go files a pass is given, with their sizes, and one diagnostic inside each of them",
	Run: func(pass *analysis.Pass) (any, error) {
		var names []string
		for _, f := range pass.OtherFiles {
			src, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			names = append(names, filepath.Base(f)+"="+string(rune('0'+len(src))))
			tf := pass.Fset.AddFile(f, -1, len(src))
			tf.SetLinesForContent(src)
			pass.Reportf(tf.Pos(0), "inside %s", filepath.Base(f))
		}
		pass.Reportf(pass.Files[0].Package, "%s: %s", pass.Pkg.Name(), strings.Join(names, " "))
		return nil, nil
	},
}

func probe(t *testing.T, dir string, store cache.Store, loader typed.Loader) []string {
	t.Helper()
	as := []typed.Analyzer{{Linter: full.Registry["buildtag"].Linter, Ext: full.Extension(), Analyzer: otherFilesProbe}}
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: loader, Store: store, Workers: 2, Levers: typed.AllLevers()})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("errors: %v", res.Errors)
	}
	var out []string
	for _, f := range res.Findings {
		out = append(out, filepath.Base(f.Pos.Filename)+": "+f.Message)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func TestNonGoFilesReachTheAnalyzersAsGoPackagesListsThem(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "a.go"), "package m\n\nfunc f()\n")
	writeFile(t, filepath.Join(dir, "a_test.go"), "package m\n")
	writeFile(t, filepath.Join(dir, "x_test.go"), "package m_test\n")
	writeFile(t, filepath.Join(dir, "f_amd64.s"), "RET\n")
	writeFile(t, filepath.Join(dir, "f_arm64.s"), "RET\n")
	writeFile(t, filepath.Join(dir, "g.s"), "//go:build ignore\n")
	writeFile(t, filepath.Join(dir, "h.h"), "")
	t.Setenv("GOARCH", "amd64")
	want := []string{"a.go: m: h.h=0 f_amd64.s=4", "x_test.go: m_test: "}
	store := cache.NewMemory()
	for _, loader := range []typed.Loader{typed.GoList{}, typed.KitLoad{CacheDir: t.TempDir()}} {
		for _, st := range []cache.Store{nil, store, store} {
			if got := probe(t, dir, st, loader); !slices.Equal(got, want) {
				t.Fatalf("%T: findings = %q, want %q (none inside a .s or .h file, which golangci-lint 2.15.0 drops)", loader, got, want)
			}
		}
	}
	edit(t, filepath.Join(dir, "f_amd64.s"), "RET", "NOP\nRET")
	want = []string{"a.go: m: h.h=0 f_amd64.s=8", "x_test.go: m_test: "}
	if got := probe(t, dir, store, typed.GoList{}); !slices.Equal(got, want) {
		t.Fatalf("after editing the assembly, findings = %q, want %q", got, want)
	}
}

func TestAnUnreadableNonGoFileIsLeftOutAsGoListLeavesItOut(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "a.go"), "package m\n")
	writeFile(t, filepath.Join(dir, "h.h"), "")
	store := cache.NewMemory()
	if got := probe(t, dir, store, typed.GoList{}); !slices.Equal(got, []string{"a.go: m: h.h=0"}) {
		t.Fatalf("findings = %q", got)
	}
	if os.Geteuid() == 0 && os.Getenv("VXC_SKIP_ROOT_TESTS") != "" {
		t.Skip("root reads everything")
	}
	if err := os.Chmod(filepath.Join(dir, "h.h"), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, "h.h"), 0o644) })
	if got := probe(t, dir, store, typed.GoList{}); !slices.Equal(got, []string{"a.go: m: "}) {
		t.Fatalf("findings = %q, want the unreadable h.h left out, as go list leaves it out of HFiles", got)
	}
}
