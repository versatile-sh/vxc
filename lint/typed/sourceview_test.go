package typed_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/native/exhaustructv5"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func lintFresh(t *testing.T, dir string, store cache.Store, linter string) []string {
	t.Helper()
	as, err := typed.Select([]string{linter})
	if err != nil {
		t.Fatal(err)
	}
	if linter == "exhaustruct_v5" {
		if as[0].Analyzer, err = exhaustructv5.New(typedapi.ExhaustructV5Settings{}); err != nil {
			t.Fatal(err)
		}
	}
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Store: store, Workers: 2, Version: "v1", Levers: typed.AllLevers()})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("errors: %v", res.Errors)
	}
	var out []string
	for _, f := range res.Findings {
		out = append(out, f.Pos.String()+": "+f.Message)
	}
	return out
}

func TestAnEditOnlyTheSourceOfADependencyShowsRechecksItsImporters(t *testing.T) {
	const (
		fetch    = "func Fetch() (*http.Response, error) { return http.Get(\"https://example.org\") }\n"
		fetcher  = "import (\n\t\"net/http\"\n\n\t\"example.com/dep\"\n)\n\nvar _ *http.Response\n\nfunc F() { dep.Fetch() }\n"
		handled  = "//bodyclose:handled\n"
		sum      = "//sumtype:decl\ntype S interface{ seal() }\n\ntype A struct{}\n\nfunc (A) seal() {}\n\ntype B struct{}\n\nfunc (B) seal() {}\n"
		switcher = "import \"example.com/dep\"\n\nfunc F(s dep.S) {\n\tswitch s.(type) {\n\tcase dep.A:\n\t}\n}\n"
		finder   = "import \"example.com/dep\"\n\nfunc F() error { return dep.Find() }\n"
		find     = "func Find() error {\n\tfor range values {\n\t\treturn nil\n\t}\n\treturn nil\n}\n"
		tagged   = "type E struct {\n\tA int `json:\"a\"`\n}\n"
		embedder = "import \"example.com/dep\"\n\ntype U struct {\n\tB int `json:\"a\"`\n}\n\ntype T struct {\n\tdep.E\n\tU\n}\n"
		hidden   = "func hidden() {}\n\n"
	)
	with := func(mark string) string { return "import \"net/http\"\n\n" + mark + fetch }
	for _, tc := range []struct{ name, linter, main, before, after string }{
		{"a private function takes the directive", "bodyclose", fetcher, with(handled), with(handled + hidden)},
		{"the directive goes", "bodyclose", fetcher, with(handled), with("")},
		{"the directive comes", "bodyclose", fetcher, with(""), with(handled)},
		{"the sum type moves", "gochecksumtype", switcher, sum, hidden + sum},
		{"a private name turns the range into an iterator", "wrapcheck", finder, "var values []int\n\n" + find, "func values(yield func(int) bool) {}\n\n" + find},
		{"a field turns optional by a comment", "exhaustruct_v5", "import \"example.com/dep\"\n\nvar _ = dep.E{A: 1}\n", "type E struct {\n\tA int\n\t//\n\tB int\n}\n", "type E struct {\n\tA int\n\t//exhaustruct:optional\n\tB int\n}\n"},
		{"the repeated tag moves", "structtag", embedder, tagged, hidden + tagged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			keepOutOfUserCache(t, dir)
			writeFile(t, filepath.Join(dir, "m/go.mod"), "module example.com/m\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../dep\n")
			writeFile(t, filepath.Join(dir, "m/m.go"), "package m\n\n"+tc.main)
			writeFile(t, filepath.Join(dir, "dep/go.mod"), "module example.com/dep\n\ngo 1.24\n")
			dep, root := filepath.Join(dir, "dep/dep.go"), filepath.Join(dir, "m")
			writeFile(t, dep, "package dep\n\n"+tc.before)
			store := cache.NewMemory()
			before := lintFresh(t, root, store, tc.linter)
			writeFile(t, dep, "package dep\n\n"+tc.after)
			warm := lintFresh(t, root, store, tc.linter)
			cold := lintFresh(t, root, nil, tc.linter)
			if slices.Equal(before, cold) {
				t.Fatalf("the edit does not change the findings, so this case proves nothing: %v", cold)
			}
			if !slices.Equal(warm, cold) {
				t.Errorf("warm %v\ncold %v", warm, cold)
			}
		})
	}
}

func TestAPrivateFunctionInADependencyRechecksOnlyThatPackage(t *testing.T) {
	dir := fixture(t)
	store := cache.NewMemory()
	names := []string{"printf", "bodyclose", "wrapcheck", "gochecksumtype", "structtag"}
	lint(t, dir, store, nil, "v1", names...)
	edit(t, filepath.Join(dir, "r/r.go"), "type T struct", "func brandNew() {}\n\ntype T struct")
	if got := lint(t, dir, store, nil, "v1", names...).checked; !slices.Equal(got, []string{"example.com/m/r"}) {
		t.Fatalf("checked %v, want only example.com/m/r", got)
	}
}
