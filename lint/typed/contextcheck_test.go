package typed_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

const contextcheckDep = `package ext

import "context"

func use(ctx context.Context) {}

func Remote() { use(context.TODO()) }

func Chain() { Remote() }
`

func contextcheckProject(t *testing.T, root, module string) string {
	t.Helper()
	dir := filepath.Join(root, strings.ReplaceAll(module, "/", "_"))
	files := map[string]string{
		"go.mod": "module " + module + "\n\ngo 1.22\n\nrequire (\n\tgithub.com/x/m/ext v0.0.0\n\tgithub.com/y/ext v0.0.0\n)\n\nreplace (\n\tgithub.com/x/m/ext => ../samerepo\n\tgithub.com/y/ext => ../other\n)\n",
		"dep/dep.go": `package dep

import "context"

func use(ctx context.Context) {}

func Remote() { use(context.TODO()) }
`,
		"a/a.go": `package a

import (
	"context"

	same "github.com/x/m/ext"
	other "github.com/y/ext"
	"` + module + `/dep"
)

func use(ctx context.Context) {}

func Local() { use(context.TODO()) }

func Caller(ctx context.Context) {
	Local()
	dep.Remote()
	same.Remote()
	same.Chain()
	other.Remote()
	other.Chain()
	use(ctx)
}
`,
	}
	for name, body := range files {
		writeFile(t, filepath.Join(dir, name), body)
	}
	return dir
}

func contextcheckModules(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	keepOutOfUserCache(t, root)
	writeFile(t, filepath.Join(root, "samerepo", "go.mod"), "module github.com/x/m/ext\n\ngo 1.22\n")
	writeFile(t, filepath.Join(root, "samerepo", "ext.go"), contextcheckDep)
	writeFile(t, filepath.Join(root, "other", "go.mod"), "module github.com/y/ext\n\ngo 1.22\n")
	writeFile(t, filepath.Join(root, "other", "ext.go"), contextcheckDep)
	return root
}

func lintContextcheck(t *testing.T, dir string, store cache.Store) []string {
	t.Helper()
	as, err := full.Select([]string{"contextcheck"})
	if err != nil {
		t.Fatal(err)
	}
	opts := typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 2, Version: "v1", Levers: typed.AllLevers(), Store: store, DepStore: store}
	res, err := typed.Run(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("errors: %v", res.Errors)
	}
	var out []string
	for _, f := range res.Findings {
		_, rest, _ := strings.Cut(f.Pos.String(), "a.go:")
		out = append(out, rest+": "+f.Message)
	}
	return out
}

func TestContextcheckReportsOnlyDependenciesUnderTheRepositoryRootOfALintedPackage(t *testing.T) {
	root := contextcheckModules(t)
	store := cache.NewMemory()
	if got := lintContextcheck(t, contextcheckProject(t, root, "github.com/y/ext/app"), store); len(got) != 4 {
		t.Fatalf("github.com/y/ext/app: got %d findings, want 4 (github.com/y/ext is under its root):\n%s", len(got), strings.Join(got, "\n"))
	}
	want := []string{
		"16:7: Function `Local` should pass the context parameter",
		"17:12: Function `Remote` should pass the context parameter",
		"18:13: Function `Remote` should pass the context parameter",
		"19:12: Function `Chain->Remote` should pass the context parameter",
	}
	dir := contextcheckProject(t, root, "github.com/x/m")
	for _, s := range []cache.Store{nil, store} {
		if got := lintContextcheck(t, dir, s); !slices.Equal(got, want) {
			t.Fatalf("shared store %v: got\n%s\nwant\n%s", s != nil, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}
