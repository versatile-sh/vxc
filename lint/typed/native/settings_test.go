package native_test

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	upstream "github.com/versatile-sh/vxc/tools/staticcheck/config"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/native"
	"github.com/versatile-sh/vxc/lint/typed/native/config"
)

func configured() []string {
	var out []string
	for _, a := range native.Checks {
		if slices.Contains(a.Requires, config.Analyzer) {
			out = append(out, a.Name)
		}
	}
	return out
}

func outsideTheCache(t *testing.T, dir string) {
	t.Helper()
	if cache, err := os.UserCacheDir(); err == nil && strings.HasPrefix(dir, cache) {
		t.Fatalf("%s is under the user cache directory %s, where staticcheck reads no staticcheck.conf: set TMPDIR elsewhere", dir, cache)
	}
}

func TestTheConfigLayoutsAreReadAsUpstreamReadsThem(t *testing.T) {
	t.Parallel()
	f := fixture{set: "extra", check: "config", version: "go1.21", dir: filepath.Join("testdata", "extra", "config", "go1.21")}
	dir := f.module(t)
	outsideTheCache(t, dir)
	var mu sync.Mutex
	seen := map[string]*config.Config{}
	probe := typed.Analyzer{Linter: "staticcheck", Analyzer: &analysis.Analyzer{
		Name:     "configprobe",
		Doc:      "compares the configuration both loaders give a package",
		Requires: []*analysis.Analyzer{config.Analyzer, upstream.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			ours, theirs := pass.ResultOf[config.Analyzer].(*config.Config), pass.ResultOf[upstream.Analyzer].(*upstream.Config)
			want := config.Config{Checks: theirs.Checks, Initialisms: theirs.Initialisms, DotImportWhitelist: theirs.DotImportWhitelist, HTTPStatusCodeWhitelist: theirs.HTTPStatusCodeWhitelist}
			if !reflect.DeepEqual(*ours, want) {
				t.Errorf("%s: %#v, upstream %#v", pass.Pkg.Path(), *ours, want)
			}
			mu.Lock()
			seen[strings.TrimPrefix(pass.Pkg.Path(), "example.com/")] = ours
			mu.Unlock()
			return nil, nil
		},
	}}
	run(t, dir, loader(t, dir), []typed.Analyzer{probe})
	def := config.Default()
	root := append(slices.Clone(def.Initialisms), "ROOT")
	want := map[string][]string{
		"root": root, "a": append(append([]string{"FOO"}, root...), "FOO"), "a/b": append(append([]string{"FOO"}, root...), "FOO"), "a/b/c": {},
		"d": root, "e": root, "f": root, "g": root, "h": append(slices.Clone(root), "TS"), "moved": {"MOVED"}, "moved/conf": {"MOVED"}, "lib": root,
	}
	for pkg, initialisms := range want {
		got, ok := seen[pkg]
		if !ok {
			t.Errorf("%s was not analysed", pkg)
			continue
		}
		if !slices.Equal(got.Initialisms, initialisms) {
			t.Errorf("%s: initialisms %q, want %q", pkg, got.Initialisms, initialisms)
		}
	}
	if got := seen["f"].HTTPStatusCodeWhitelist; !slices.Equal(got, []string{"404"}) {
		t.Errorf("f: http_status_code_whitelist %q", got)
	}
	if got := seen["a/b/c"].DotImportWhitelist; len(got) != 2*len(def.DotImportWhitelist)+2 {
		t.Errorf("a/b/c: dot_import_whitelist %q", got)
	}
}

var settingsVariants = []variant{
	{"initialisms", map[string]map[string]any{"staticcheck": {"initialisms": []any{"ID", "ROOT", "inherit"}}}},
	{"dot-import-whitelist", map[string]map[string]any{"staticcheck": {"dot-import-whitelist": []any{"fmt"}}}},
	{"http-status-code-whitelist", map[string]map[string]any{"staticcheck": {"http-status-code-whitelist": []any{"418", "201"}}}},
	{"empty", map[string]map[string]any{"staticcheck": {"initialisms": []any{}, "dot-import-whitelist": []any{}, "http-status-code-whitelist": []any{}}}},
	{"checks", map[string]map[string]any{"staticcheck": {"checks": []any{"-ST1003"}}}},
}

func TestStaticcheckSettingsReachTheHostedAndTheNativeChecksAlike(t *testing.T) {
	names := configured()
	if len(names) == 0 {
		t.Fatal("no native check reads the configuration")
	}
	names = slices.DeleteFunc(names, func(n string) bool { return !selected(t, n) })
	if len(names) == 0 {
		t.Log("-oracle.rules leaves out every check that reads the configuration")
		return
	}
	as, err := typed.Select(names)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := typed.Configure(as, nil); err != nil {
			t.Error(err)
		}
	})
	sets := map[string]bool{"config": true}
	for _, n := range names {
		sets[n] = true
	}
	for _, v := range settingsVariants {
		t.Run(v.name, func(t *testing.T) {
			out, err := typed.Configure(as, v.settings)
			if err != nil {
				t.Fatal(err)
			}
			sc, err := typed.StaticcheckFor(v.settings)
			if err != nil {
				t.Fatal(err)
			}
			var pairs []pair
			for _, a := range out {
				if slices.Contains(a.Native.Requires, config.Analyzer) {
					t.Fatalf("%s still reads staticcheck.conf under linters.settings", a.Name)
				}
				pairs = append(pairs, pair{want: a.Analyzer, got: a.Native, staticcheck: sc})
			}
			compared := 0
			for _, f := range fixtures(t) {
				if !sets[f.check] {
					continue
				}
				verdicts := f.compareAs(t, pairs, false)
				f.recordedAll(t, "."+v.name, verdicts)
				for name, vd := range verdicts {
					for _, d := range vd.diffs {
						t.Errorf("%s %s: %s", f.dir, name, d)
					}
					compared += vd.compared
				}
			}
			if compared == 0 {
				t.Fatal("nothing was compared")
			}
			t.Logf("%d diagnostics compared", compared)
		})
	}
}

var govetSettingsVariants = []variant{
	{"warn-funcs", map[string]map[string]any{"printf": {"funcs": []any{"Warn", "Warnf"}}}},
	{"println", map[string]map[string]any{"findcall": {"name": "println"}}},
	{"whitelist-off", map[string]map[string]any{"composites": {"whitelist": false}}},
	{"strict", map[string]map[string]any{"shadow": {"strict": true}}},
	{"funcs", map[string]map[string]any{"unusedresult": {"funcs": []any{"example.com/typeparams/userdefs.MustUse", "errors.New", "fmt.Errorf", "fmt.Sprintf", "fmt.Sprint"}}}},
	{"stringmethods", map[string]map[string]any{"unusedresult": {"stringmethods": []any{"Error"}}}},
	{"subtest", map[string]map[string]any{"testinggoroutine": {"subtest": true}}},
}

func TestGovetSettingsReachTheHostedAndTheNativePassesAlike(t *testing.T) {
	for _, v := range govetSettingsVariants {
		t.Run(v.name, func(t *testing.T) {
			names := slices.Sorted(maps.Keys(v.settings))
			if !slices.ContainsFunc(names, func(n string) bool { return selected(t, n) }) {
				t.Logf("-oracle.rules leaves out %v", names)
				return
			}
			as, err := typed.Select(names)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if _, err := typed.Configure(as, nil); err != nil {
					t.Error(err)
				}
			})
			out, err := typed.Configure(as, v.settings)
			if err != nil {
				t.Fatal(err)
			}
			var pairs []pair
			for _, a := range out {
				if a.Native == nil || a.Native == a.Analyzer {
					t.Fatalf("%s has no native pass of its own", a.Name)
				}
				pairs = append(pairs, pair{want: a.Analyzer, got: a.Native})
			}
			compared, changed := 0, false
			for _, f := range fixtures(t) {
				if !slices.Contains(names, f.check) || f.flags != "" {
					continue
				}
				verdicts := f.compareAs(t, pairs, false)
				f.recordedAll(t, "."+v.name, verdicts)
				for name, vd := range verdicts {
					for _, d := range vd.diffs {
						t.Errorf("%s %s: %s", f.dir, name, d)
					}
					compared += vd.compared
					changed = changed || !slices.Equal(slices.Sorted(slices.Values(vd.hosted)), defaultRecord(t, f, name))
				}
			}
			if compared == 0 {
				t.Fatal("nothing was compared")
			}
			if !changed {
				t.Error("the setting changed nothing the hosted pass reports on its test data")
			}
			t.Logf("%d diagnostics compared", compared)
		})
	}
}

func defaultRecord(t *testing.T, f fixture, name string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "recorded", f.set, f.check, f.version+".txt"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		if rest, ok := strings.CutPrefix(l, name+" "); ok {
			out = append(out, rest)
		}
	}
	return out
}
