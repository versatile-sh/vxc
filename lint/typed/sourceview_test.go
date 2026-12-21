package typed_test

import (
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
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

type dependencyEdit struct {
	name, linter, main, before, after string
	mainFile, movedTo                 string
}

func TestAnEditThatMovesOrRenamesADependencyRechecksItsImporters(t *testing.T) {
	const (
		sum    = "//sumtype:decl\ntype S interface{ seal() }\n\ntype A struct{}\n\nfunc (A) seal() {}\n\ntype B struct{}\n\nfunc (B) seal() {}\n"
		tagged = "type E struct {\n\tA int `json:\"a\"`\n}\n\ntype U struct {\n\tB int `json:\"a\"`\n}\n"
		opt    = "type E struct {\n\tA int\n\t%s\n\tB int\n}\n"
		use    = "import \"example.com/m/dep\"\n\n"
		both   = use + "type T struct {\n\tdep.E\n\tdep.U\n}\n"
		hidden = "func hidden() {}\n\n"
	)
	mark := func(m string) string { return strings.Replace(opt, "%s", m, 1) }
	for _, tc := range []dependencyEdit{
		{name: "the sum type changes file", linter: "gochecksumtype", main: use + "func F(s dep.S) {\n\tswitch s.(type) {\n\tcase dep.A:\n\t}\n}\n", before: sum, after: sum, movedTo: "moved.go"},
		{name: "the constants trade places", linter: "exhaustive", main: use + "func F(c dep.C) {\n\tswitch c {\n\tcase dep.X:\n\t}\n}\n", before: "type C int\n\nconst (\n\tX C = 1\n\tY C = 2\n\tZ C = 3\n)\n", after: "type C int\n\nconst (\n\tX C = 1\n\tZ C = 3\n\tY C = 2\n)\n"},
		{name: "both repeated tags are imported", linter: "structtag", main: both, before: tagged, after: hidden + tagged},
		{name: "the importer has the same file name", linter: "structtag", main: both, before: tagged, after: hidden + tagged, mainFile: "dep.go"},
		{name: "a carriage return splits the directive", linter: "exhaustruct_v5", main: use + "var _ = dep.E{A: 1}\n", before: mark("//exhaus\rtruct:optional"), after: mark("// text")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			keepOutOfUserCache(t, dir)
			writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.24\n")
			writeFile(t, filepath.Join(dir, cmp.Or(tc.mainFile, "m.go")), "package m\n\n"+tc.main)
			dep := filepath.Join(dir, "dep/dep.go")
			writeFile(t, dep, "package dep\n\n"+tc.before)
			warmEqualsCold(t, dir, tc.linter, func() {
				if tc.movedTo != "" {
					if err := os.Rename(dep, filepath.Join(dir, "dep", tc.movedTo)); err != nil {
						t.Fatal(err)
					}
					return
				}
				writeFile(t, dep, "package dep\n\n"+tc.after)
			})
		})
	}
}

func TestARenamedFileRechecksTheTestThatInlinesItsDeclarations(t *testing.T) {
	dir := t.TempDir()
	keepOutOfUserCache(t, dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.24\n")
	writeFile(t, filepath.Join(dir, "m.go"), "package m\n\ntype T struct{}\n\n//go:fix inline\ntype Old = T\n\n//go:fix inline\nconst C = D\n\nconst D = 1\n\n//go:fix inline\nfunc F() int { return D }\n")
	writeFile(t, filepath.Join(dir, "m_test.go"), "package m_test\n\nimport \"example.com/m\"\n\nvar (\n\t_ m.Old\n\t_ = m.C\n\t_ = m.F()\n)\n")
	warmEqualsCold(t, dir, "inline", func() {
		if err := os.Rename(filepath.Join(dir, "m.go"), filepath.Join(dir, "renamed.go")); err != nil {
			t.Fatal(err)
		}
	})
}

func warmEqualsCold(t *testing.T, dir, linter string, edit func()) {
	t.Helper()
	store := cache.NewMemory()
	before := lintFresh(t, dir, store, linter)
	edit()
	warm, cold := lintFresh(t, dir, store, linter), lintFresh(t, dir, nil, linter)
	if slices.Equal(before, cold) {
		t.Fatalf("the edit does not change the findings, so this case proves nothing: %v", cold)
	}
	if !slices.Equal(warm, cold) {
		t.Errorf("warm %v\ncold %v", warm, cold)
	}
}

const handledFetch = "package dep\n\nimport \"net/http\"\n\n//bodyclose:handled\nfunc Fetch() (*http.Response, error) { return http.Get(\"https://example.org\") }\n"

func leakModule(t *testing.T) (root, dep string) {
	t.Helper()
	dir := t.TempDir()
	keepOutOfUserCache(t, dir)
	root, dep = filepath.Join(dir, "m"), filepath.Join(dir, "dep/dep.go")
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/m\n\ngo 1.24\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../dep\n")
	writeFile(t, filepath.Join(root, "m.go"), "package m\n\nimport (\n\t\"net/http\"\n\n\t\"example.com/dep\"\n)\n\nvar _ *http.Response\n\nfunc F() { dep.Fetch() }\n")
	writeFile(t, filepath.Join(dir, "dep/go.mod"), "module example.com/dep\n\ngo 1.24\n")
	writeFile(t, dep, handledFetch)
	return root, dep
}

func TestAnotherLinterDoesNotHideAnEditFromTheOneThatReadsTheSource(t *testing.T) {
	root, dep := leakModule(t)
	store := cache.NewMemory()
	lintFresh(t, root, store, "noctx")
	lintFresh(t, root, store, "bodyclose")
	writeFile(t, dep, strings.Replace(handledFetch, "func Fetch", "func hidden() {}\n\nfunc Fetch", 1))
	lintFresh(t, root, store, "noctx")
	if got := lintFresh(t, root, store, "bodyclose"); len(got) != 1 {
		t.Fatalf("findings %v, want the leak", got)
	}
}

func TestAnOverlayThatMovesADirectiveRechecksTheImporters(t *testing.T) {
	root, dep := leakModule(t)
	over := filepath.Join(t.TempDir(), "over.txt")
	bare := strings.Replace(handledFetch, "//bodyclose:handled", "// text", 1)
	writeFile(t, over, bare)
	raw, err := json.Marshal(map[string]map[string]string{"Replace": {dep: over}})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, over+".json", string(raw))
	t.Setenv("GOFLAGS", "-overlay="+over+".json")
	warmEqualsCold(t, root, "bodyclose", func() {
		writeFile(t, over, strings.Replace(bare, "func Fetch", "func hidden() {}\n\nfunc Fetch", 1))
	})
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
