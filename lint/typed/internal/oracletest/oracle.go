// Package oracletest is the oracle the native test packages share: it runs a ported check next to its hosted
// analyzer on the test data of lint/typed/native and reports every diagnostic and fact on which they differ.
package oracletest

import (
	"errors"
	"flag"
	"fmt"
	"go/build"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/tools/staticcheck/config"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/native"
)

var update = flag.Bool("update", false, "record what the hosted analyzers report on the test data")

var onlyRules = flag.String("oracle.rules", "", "run the rule-parametrized tests for these rules only, a comma-separated list of registry names")

var ruleFilter = sync.OnceValues(func() (map[string]bool, error) {
	if *onlyRules == "" {
		return nil, nil
	}
	out := map[string]bool{}
	for _, n := range strings.Split(*onlyRules, ",") {
		n = strings.TrimSpace(n)
		if _, ok := typed.Registry[n]; !ok {
			return nil, fmt.Errorf("-oracle.rules names %q, which is no registered analyzer", n)
		}
		out[n] = true
	}
	return out, nil
})

func filtering(tb testing.TB) bool {
	tb.Helper()
	m, err := ruleFilter()
	if err != nil {
		tb.Fatal(err)
	}
	return m != nil
}

// Selected reports whether -oracle.rules leaves the rule name in, which it does when the flag is unset.
func Selected(tb testing.TB, name string) bool {
	tb.Helper()
	m, err := ruleFilter()
	if err != nil {
		tb.Fatal(err)
	}
	return m == nil || m[name]
}

// SelectedPairs returns the pairs whose hosted analyzer -oracle.rules leaves in.
func SelectedPairs(tb testing.TB, pairs []Pair) []Pair {
	tb.Helper()
	return slices.DeleteFunc(slices.Clone(pairs), func(p Pair) bool { return !Selected(tb, p.Want.Name) })
}

// RunPinned parses the flags, exits with 2 on a bad -oracle.rules, and runs the tests with the user cache directory
// moved off the temporary one: staticcheck treats a file under it as Go build cache and reads no staticcheck.conf.
func RunPinned(m *testing.M) int {
	flag.Parse()
	if _, err := ruleFilter(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	cache, err := os.UserCacheDir()
	if err != nil || !strings.HasPrefix(os.TempDir(), cache) {
		return m.Run()
	}
	if os.Getenv("GOCACHE") == "" {
		if err := os.Setenv("GOCACHE", filepath.Join(cache, "go-build")); err != nil {
			panic(err)
		}
	}
	dir, err := os.MkdirTemp("", "vxc-cache-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	if err := os.Setenv("XDG_CACHE_HOME", dir); err != nil {
		panic(err)
	}
	return m.Run()
}

var moduleRoot = sync.OnceValues(func() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod above the working directory, so the test data of lint/typed/native is out of reach")
		}
		dir = parent
	}
})

// Testdata returns the path of elem under lint/typed/native/testdata, found from the go.mod of the lint module above
// the working directory, so a test package at any depth of the module reads the same files.
func Testdata(elem ...string) string {
	root, err := moduleRoot()
	if err != nil {
		panic(err)
	}
	return filepath.Join(append([]string{root, "typed", "native", "testdata"}, elem...)...)
}

var hosted = func() map[string]*analysis.Analyzer {
	m := map[string]*analysis.Analyzer{}
	for name, a := range typed.Registry {
		m[name] = a.Analyzer
	}
	return m
}()

// HostedAnalyzer returns the analyzer the oracle compares the port of the named check with, or nil.
func HostedAnalyzer(name string) *analysis.Analyzer {
	return hosted[name]
}

// Verdict is what the oracle saw for one check: the diagnostics and facts compared, the hosted diagnostics and the
// differences.
type Verdict struct {
	mu       sync.Mutex
	Compared int
	Facts    int
	Hosted   []string
	Diffs    []string
}

func (v *Verdict) count(facts int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.Facts += facts
}

func (v *Verdict) add(hosted, diffs []string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.Compared += len(hosted)
	v.Hosted = append(v.Hosted, hosted...)
	v.Diffs = append(v.Diffs, diffs...)
}

func oracle(p Pair, v *Verdict) typed.Analyzer {
	want, got := p.Want, p.Got
	requires := slices.Clone(want.Requires)
	for _, r := range got.Requires {
		if !slices.Contains(requires, r) {
			requires = append(requires, r)
		}
	}
	return typed.Analyzer{Linter: typed.Registry[want.Name].Linter, Analyzer: &analysis.Analyzer{
		Name:     want.Name,
		Doc:      "the diagnostics of the hosted " + want.Name + ", compared with those of its port",
		Requires: requires,
		Run: func(pass *analysis.Pass) (any, error) {
			theirs, err := Diagnose(pass, want)
			if err != nil {
				return nil, fmt.Errorf("hosted: %w", err)
			}
			ours, err := Diagnose(pass, got)
			if err != nil {
				return nil, fmt.Errorf("native: %w", err)
			}
			a, b := rendered(pass.Fset, theirs), rendered(pass.Fset, ours)
			var diffs []string
			for _, d := range minus(a, b) {
				diffs = append(diffs, pass.Pkg.Path()+": only hosted: "+d)
			}
			for _, d := range minus(b, a) {
				diffs = append(diffs, pass.Pkg.Path()+": only native: "+d)
			}
			if p.Facts != nil {
				theirs, ours := p.Facts(pass)
				for _, d := range minus(theirs, ours) {
					diffs = append(diffs, pass.Pkg.Path()+": fact only hosted: "+d)
				}
				for _, d := range minus(ours, theirs) {
					diffs = append(diffs, pass.Pkg.Path()+": fact only native: "+d)
				}
				v.count(len(theirs))
			}
			v.add(a, diffs)
			for _, d := range theirs {
				pass.Report(d)
			}
			return nil, nil
		},
	}}
}

// Diagnose runs the analyzer a on a copy of pass that hands it the results it requires and collects its diagnostics.
func Diagnose(pass *analysis.Pass, a *analysis.Analyzer) ([]analysis.Diagnostic, error) {
	shadow := *pass
	shadow.Analyzer = a
	shadow.ResultOf = map[*analysis.Analyzer]any{}
	for _, r := range a.Requires {
		shadow.ResultOf[r] = pass.ResultOf[r]
	}
	var out []analysis.Diagnostic
	shadow.Report = func(d analysis.Diagnostic) { out = append(out, d) }
	_, err := a.Run(&shadow)
	return out, err
}

var goCache = sync.OnceValue(func() string {
	out, err := exec.Command("go", "env", "GOCACHE").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out)) + string(filepath.Separator)
})

func rendered(fset *token.FileSet, ds []analysis.Diagnostic) []string {
	span := func(pos, end token.Pos) string {
		p := fset.PositionFor(pos, false)
		if c := goCache(); c != string(filepath.Separator) && strings.HasPrefix(p.Filename, c) {
			e := fset.PositionFor(end, true)
			return fmt.Sprintf("%s..%d:%d", fset.PositionFor(pos, true), e.Line, e.Column)
		}
		return fmt.Sprintf("%s..%d", p, fset.PositionFor(end, false).Offset)
	}
	out := make([]string, len(ds))
	for i, d := range ds {
		var b strings.Builder
		fmt.Fprintf(&b, "%s: %q category=%q url=%q", span(d.Pos, d.End), d.Message, d.Category, d.URL)
		for _, f := range d.SuggestedFixes {
			fmt.Fprintf(&b, " fix %q", f.Message)
			for _, e := range f.TextEdits {
				fmt.Fprintf(&b, " [%s -> %q]", span(e.Pos, e.End), e.NewText)
			}
		}
		for _, r := range d.Related {
			fmt.Fprintf(&b, " related %s %q", span(r.Pos, r.End), r.Message)
		}
		out[i] = b.String()
	}
	slices.Sort(out)
	return out
}

func minus(a, b []string) []string {
	var out []string
	for len(a) > 0 {
		switch {
		case len(b) == 0 || a[0] < b[0]:
			out, a = append(out, a[0]), a[1:]
		case a[0] == b[0]:
			a, b = a[1:], b[1:]
		default:
			b = b[1:]
		}
	}
	return out
}

// Analyse runs the analyzers on every package under dir and fails on a load error or a package that does not
// type-check.
func Analyse(t *testing.T, dir string, loader typed.Loader, as []typed.Analyzer) (typed.Result, error) {
	t.Helper()
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: loader, Levers: typed.AllLevers()})
	if err != nil {
		return res, err
	}
	if len(res.Errors) > 0 {
		return res, fmt.Errorf("%s: %d errors, first: %w", dir, len(res.Errors), res.Errors[0])
	}
	return res, typeErrors(dir, res)
}

func typeErrors(dir string, res typed.Result) error {
	for _, f := range res.Findings {
		if f.Rule == "typecheck" {
			return fmt.Errorf("%s does not type-check, so its package was not compared: %s", dir, f)
		}
	}
	return nil
}

// Run is Analyse that fails the test on its error.
func Run(t *testing.T, dir string, loader typed.Loader, as []typed.Analyzer) typed.Result {
	t.Helper()
	res, err := Analyse(t, dir, loader, as)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// Fixture is one module of the test data: its set (upstream, extra), check, Go version, directory and, for a
// fixture of a flag set, the flag set's name.
type Fixture struct{ Set, Check, Version, Dir, Flags string }

// Fixtures lists every fixture of the test data, those of the flag sets included, and fails when there is none.
func Fixtures(t *testing.T) []Fixture {
	t.Helper()
	dirs, err := filepath.Glob(Testdata("*", "*", "go*"))
	if err != nil {
		t.Fatal(err)
	}
	var out []Fixture
	for _, d := range dirs {
		if !goVersion.MatchString(filepath.Base(d)) {
			continue
		}
		check := filepath.Dir(d)
		out = append(out, Fixture{Set: filepath.Base(filepath.Dir(check)), Check: filepath.Base(check), Version: filepath.Base(d), Dir: d})
	}
	flagged, err := filepath.Glob(Testdata("*", "*", "*", "go*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range flagged {
		if !goVersion.MatchString(filepath.Base(d)) {
			continue
		}
		flags := filepath.Dir(d)
		check := filepath.Dir(flags)
		out = append(out, Fixture{Set: filepath.Base(filepath.Dir(check)), Check: filepath.Base(check), Version: filepath.Base(d), Dir: d, Flags: filepath.Base(flags)})
	}
	if len(out) == 0 {
		t.Fatalf("no fixture under %s", Testdata())
	}
	return out
}

var goVersion = regexp.MustCompile(`^go[0-9.]+(-[a-z0-9]+)?$`)

// Module copies the fixture into a temporary module with the go.mod of its Go version and returns its directory.
func (f Fixture) Module(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(f.Dir)); err != nil {
		t.Fatal(err)
	}
	unsimplified(t, dir)
	version, arch, _ := strings.Cut(strings.TrimPrefix(f.Version, "go"), "-")
	mod := "module example.com\n\ngo " + version + "\n"
	if extra, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "go.mod.extra"))); err == nil {
		mod += "\n" + string(extra)
		if err := os.Remove(filepath.Join(dir, "go.mod.extra")); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o600); err != nil {
		t.Fatal(err)
	}
	if arch != "" {
		if err := os.WriteFile(filepath.Join(dir, archFile), []byte(arch), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const archFile = "GOARCH"

func target(tb testing.TB, dir string) (goos, goarch string) {
	tb.Helper()
	goos, goarch, _ = strings.Cut(RecordedHost, "/")
	arch, err := os.ReadFile(filepath.Clean(filepath.Join(dir, archFile)))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return goos, goarch
	case err != nil:
		tb.Fatal(err)
	}
	return goos, string(arch)
}

const keptUnsimplified = ".unsimplified"

func unsimplified(t *testing.T, dir string) {
	t.Helper()
	var kept []string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".go"+keptUnsimplified) {
			kept = append(kept, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range kept {
		if err := os.Rename(path, strings.TrimSuffix(path, keptUnsimplified)); err != nil {
			t.Fatal(err)
		}
	}
}

var (
	diagNote = regexp.MustCompile("diag\\s*\\((re)?(`[^`]*`|\"(?:[^\"\\\\]|\\\\.)*\")\\)")
	diagCall = regexp.MustCompile(`diag\s*\(`)
	wantNote = regexp.MustCompile("//\\s*want(?:\\s+\\+([0-9]+))?((?:\\s+(?:`[^`]*`|\"(?:[^\"\\\\]|\\\\.)*\"))+)\\s*$")
	wantPart = regexp.MustCompile("`[^`]*`|\"(?:[^\"\\\\]|\\\\.)*\"")
)

var ignoredExpectations = map[string]bool{"buildtag": true, "directive": true}
var analysisWant = regexp.MustCompile("\"(?:[^\"\\\\]|\\\\.)*\"|`[^`]*`")

type expectation struct {
	text    string
	pattern *regexp.Regexp
	met     bool
}

func (e expectation) matches(message string) bool {
	if e.pattern != nil {
		return e.pattern.MatchString(message)
	}
	return strings.Contains(message, e.text)
}

type line struct {
	file string
	n    int
}

func expectations(t *testing.T, dir, check string) map[line][]expectation {
	t.Helper()
	out := map[line][]expectation{}
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH = target(t, dir)
	if env, ok := PlatformBound[strings.ToUpper(check)]; ok && env[0] == "GOARCH" {
		ctx.GOARCH = env[1]
	}
	var files []string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		if built, err := ctx.MatchFile(filepath.Dir(path), filepath.Base(path)); err != nil || !built && !ignoredExpectations[check] {
			return err
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		src, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			t.Fatal(err)
		}
		for i, text := range strings.Split(string(src), "\n") {
			if m := wantNote.FindStringSubmatch(text); m != nil {
				n := i + 1
				if m[1] != "" {
					offset, err := strconv.Atoi(m[1])
					if err != nil {
						t.Fatalf("%s:%d: %s: %v", path, i+1, m[1], err)
					}
					n += offset
				}
				for _, part := range wantPart.FindAllString(m[2], -1) {
					text, err := strconv.Unquote(part)
					if err != nil {
						t.Fatalf("%s:%d: %s: %v", path, i+1, part, err)
					}
					out[line{path, n}] = append(out[line{path, n}], expectation{text: text, pattern: regexp.MustCompile(text)})
				}
				continue
			}
			if _, wants, ok := strings.Cut(text, "// want "); ok && !strings.Contains(text, "//@") {
				for _, w := range analysisWant.FindAllString(wants, -1) {
					pat, err := strconv.Unquote(w)
					if err != nil {
						t.Fatalf("%s:%d: %s: %v", path, i+1, w, err)
					}
					out[line{path, i + 1}] = append(out[line{path, i + 1}], expectation{text: pat, pattern: regexp.MustCompile(pat)})
				}
				continue
			}
			_, notes, found := strings.Cut(text, "//@")
			if !found {
				continue
			}
			ms := diagNote.FindAllStringSubmatch(notes, -1)
			if len(ms) != len(diagCall.FindAllString(notes, -1)) {
				t.Fatalf("%s:%d: an expectation this test cannot read: %s", path, i+1, notes)
			}
			for _, m := range ms {
				text, err := strconv.Unquote(m[2])
				if err != nil {
					t.Fatalf("%s:%d: %s: %v", path, i+1, m[2], err)
				}
				e := expectation{text: text}
				if m[1] != "" {
					e.pattern = regexp.MustCompile(text)
				}
				out[line{path, i + 1}] = append(out[line{path, i + 1}], e)
			}
		}
	}
	return out
}

func annotated(t *testing.T, dir, check string, res typed.Result) {
	t.Helper()
	want := expectations(t, dir, check)
	for _, f := range res.Findings {
		if f.Rule != check || strings.HasPrefix(f.Message, check+"(related information): ") {
			continue
		}
		k := line{f.Pos.Filename, f.Pos.Line}
		i := slices.IndexFunc(want[k], func(e expectation) bool { return !e.met && e.matches(f.Message) })
		if i < 0 {
			t.Errorf("%s: the test data of upstream expects no such diagnostic", f)
			continue
		}
		want[k][i].met = true
	}
	for k, parts := range want {
		for _, p := range parts {
			if !p.met {
				t.Errorf("%s:%d: the test data of upstream expects a diagnostic matching %q", k.file, k.n, p.text)
			}
		}
	}
}

// Pair is a hosted analyzer and its port, with the facts both give a package when the check compares facts, and the
// staticcheck configuration of a settings variant.
type Pair struct {
	Want, Got   *analysis.Analyzer
	Facts       func(*analysis.Pass) (hosted, native []string)
	Staticcheck *config.Config
}

// Loader lists the packages of the module in dir for the GOOS and GOARCH it records, from its vendor directory if any.
func Loader(tb testing.TB, dir string) typed.Loader {
	tb.Helper()
	return goList(tb, dir)
}

func goList(tb testing.TB, dir string) typed.GoList {
	tb.Helper()
	goos, goarch := target(tb, dir)
	env := append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch)
	_, err := os.Stat(filepath.Join(dir, "vendor"))
	switch {
	case err == nil:
		env = append(env, "GOFLAGS=-mod=vendor")
	case !errors.Is(err, fs.ErrNotExist):
		tb.Fatal(err)
	}
	return typed.GoList{Environ: env}
}

// Ported pairs every native check and linter with the hosted analyzer of its name, under the default settings.
func Ported() []Pair {
	var out []Pair
	for _, a := range native.Checks {
		out = append(out, Pair{Want: hosted[a.Name], Got: a, Facts: facts[a.Name]})
	}
	for _, l := range native.Linters {
		out = append(out, Pair{Want: hosted[l.Analyzer.Name], Got: l.Analyzer, Facts: facts[l.Analyzer.Name]})
	}
	return out
}

// Variant is a named set of linter settings the oracle runs the configured analyzers under.
type Variant struct {
	Name     string
	Settings map[string]map[string]any
}

// Variants are the settings variants every fixture of a configured check runs under, besides the defaults.
var Variants = []Variant{
	{"check-exported", map[string]map[string]any{"unparam": {"check-exported": true}}},
	{"blank-asserts", map[string]map[string]any{"errcheck": {"check-blank": true, "check-type-assertions": true}}},
	{"blank-asserts-verbose", map[string]map[string]any{"errcheck": {"check-blank": true, "check-type-assertions": true, "verbose": true}}},
	{"no-default-exclusions", map[string]map[string]any{"errcheck": {"check-blank": true, "disable-default-exclusions": true}}},
	{"exclude-functions", map[string]map[string]any{"errcheck": {"check-blank": true, "exclude-functions": []any{"main.a", "(main.ErrorMakerInterface).MakeNilError", "custom_excludes.ErrorMakerInterface.MakeNilError", "(*os.File).Close", "os.Remove", "fmt.Fprintf(*bytes.Buffer)", "io.Copy(os.Stdout)"}}}},
	{"modernize-disable", map[string]map[string]any{"modernize": {"disable": []any{"any", "slicescontains", "nosuch"}}}},
	{"rowserrcheck-packages", map[string]map[string]any{"rowserrcheck": {"packages": []any{"example.com/rowserrcheckpkg/db", "github.com/jmoiron/sqlx"}}}},
	{"goconst-low", map[string]map[string]any{"goconst": {"min-len": 2, "min-occurrences": 2, "numbers": true, "min": 1, "max": 1000, "match-constant": true, "find-duplicates": true, "eval-const-expressions": true, "ignore-calls": false}}},
	{"cyclop-options", map[string]map[string]any{"cyclop": {"max-complexity": 3, "package-average": 5}}},
	{"protogetter-skip-any-generated", map[string]map[string]any{"protogetter": {"skip-any-generated": true}}},
	{"unqueryvet-options", map[string]map[string]any{"unqueryvet": {"check-n1": true, "check-sql-injection": true, "check-tx-leaks": true, "allowed-patterns": []any{`(?i)SELECT \* FROM audit\..*`}, "ignored-functions": []any{"Query"}}}},
	{"unqueryvet-no-sql-builders", map[string]map[string]any{"unqueryvet": {"check-sql-builders": false}}},
	{"unqueryvet-some-sql-builders", map[string]map[string]any{"unqueryvet": {"sql-builders": map[string]any{"squirrel": false, "gorm": false, "sqlx": false, "ent": false}}}},
	{"unqueryvet-other-sql-builders", map[string]map[string]any{"unqueryvet": {"sql-builders": map[string]any{"pgx": false, "bun": false, "sqlboiler": false, "jet": false}}}},
	{"unqueryvet-syntax", map[string]map[string]any{"unqueryvet": {"vxc-types-info": false, "check-sql-injection": true}}},
	{"maintidx-options", map[string]map[string]any{"maintidx": {"under": 100}}},
	{"varnamelen-options", map[string]map[string]any{"varnamelen": {"check-receiver": true, "check-return": true, "check-type-param": true, "ignore-names": []any{"err", "x"}, "ignore-decls": []any{"ok bool"}, "max-distance": 2, "min-name-length": 2, "ignore-type-assert-ok": true, "ignore-map-index-ok": true, "ignore-chan-recv-ok": true}}},
	{"testifylint-bool-compare", map[string]map[string]any{"testifylint": {"disable-all": true, "enable": []any{"bool-compare"}}}},
	{"unused-field-writes", map[string]map[string]any{"unused": {"field-writes-are-uses": false}}},
	{"unused-post-statements", map[string]map[string]any{"unused": {"post-statements-are-reads": true}}},
	{"unused-exported-fields", map[string]map[string]any{"unused": {"exported-fields-are-used": false}}},
	{"unused-parameters", map[string]map[string]any{"unused": {"parameters-are-used": false}}},
	{"unused-local-variables", map[string]map[string]any{"unused": {"local-variables-are-used": false}}},
	{"unused-generated", map[string]map[string]any{"unused": {"generated-is-used": false}}},
	{"unused-explicit-defaults", map[string]map[string]any{"unused": {"field-writes-are-uses": true, "post-statements-are-reads": false, "exported-fields-are-used": true, "parameters-are-used": true, "local-variables-are-used": true, "generated-is-used": true}}},
	{"unused-same-line", map[string]map[string]any{"unused": {"local-variables-are-used": false, "parameters-are-used": false}}},
	{"unused-all-flipped", map[string]map[string]any{"unused": {"field-writes-are-uses": false, "post-statements-are-reads": true, "exported-fields-are-used": false, "parameters-are-used": false, "local-variables-are-used": false, "generated-is-used": false}}},
}

// FlagsetVariants are the settings of the flag sets, each run only on the fixtures under the directory of its name.
var FlagsetVariants = []Variant{
	{"check-consumption", map[string]map[string]any{"bodyclose": {"check-consumption": true}}},
	{"always", map[string]map[string]any{"makezero": {"always": true}}},
	{"disableerrorchecks", map[string]map[string]any{"spancheck": {"checks": []any{"end", "record-error", "set-status"}, "ignore-check-signatures": []any{"telemetry.Record", "recordErr"}}}},
	{"enableall", map[string]map[string]any{"spancheck": {"checks": []any{"end", "record-error", "set-status"}, "extra-start-span-signatures": []any{"util.TestStartTrace:opentelemetry", "enableall.testStartTrace:opencensus"}}}},
	{"min-complexity-0", map[string]map[string]any{"gocognit": {"min-complexity": 0}}},
	{"min-complexity-3", map[string]map[string]any{"gocognit": {"min-complexity": 3}}},
	{"switch-mapliteral", map[string]map[string]any{"exhaustive": {"check": []any{"switch", "mapliteral"}}}},
	{"switch-mapliteral-enforce", map[string]map[string]any{"exhaustive": {"check": []any{"switch", "mapliteral"}, "explicit-exhaustive": true}}},
	{"switch-default", map[string]map[string]any{"exhaustive": {"check": []any{"switch"}, "default-signifies-exhaustive": true}}},
	{"switch-defrequire", map[string]map[string]any{"exhaustive": {"check": []any{"switch"}, "default-case-required": true}}},
	{"switch", map[string]map[string]any{"exhaustive": {"check": []any{"switch"}}}},
	{"switch-mapliteral-pattern", map[string]map[string]any{"exhaustive": {
		"check":            []any{"switch", "mapliteral"},
		"ignore-types":     []any{"t1", `^example.com/test/check/swtch/pattern\.P3$`, `^example.com/test/check/swtch/typ\.M1$`, `^example.com/test/check/swtch/pattern\.a2$`},
		"ignore-constants": []any{`^example.com/test/check/swtch/pattern\.x2+$`, `^example.com/test/check/swtch/pattern\.Y0$`, `^example.com/test/check/swtch/typnew\.Z3$`},
	}}},
	{"switch-mapliteral-includetype", map[string]map[string]any{"exhaustive": {
		"check":            []any{"switch", "mapliteral"},
		"only-types":       []any{"t1", `^example.com/test/check/swtch/pattern/includetype\.P3$`, `^example.com/test/check/swtch/typ\.M1$`, `^example.com/test/check/swtch/pattern/includetype\.a2$`},
		"ignore-constants": []any{`typ\.V0$`, `typ\.V4$`},
	}}},
	{"mapliteral-enforce", map[string]map[string]any{"exhaustive": {"check": []any{"mapliteral"}, "explicit-exhaustive": true}}},
	{"typeswitch", map[string]map[string]any{"exhaustive": {"check": []any{"typeswitch"}}}},
	{"typeswitch-default", map[string]map[string]any{"exhaustive": {"check": []any{"typeswitch"}, "default-signifies-exhaustive": true}}},
	{"typeswitch-pattern", map[string]map[string]any{"exhaustive": {
		"check":        []any{"typeswitch"},
		"ignore-types": []any{`^example.com/test/check/typeswitch/pattern\.i$`, `^example.com/test/check/typeswitch/pattern\.j$`, `^example.com/test/check/typeswitch/pattern\.a2$`},
	}}},
	{"typeswitch-gostd", map[string]map[string]any{"exhaustive": {"check": []any{"typeswitch"}}}},
	{"switch-typeswitch-doc", map[string]map[string]any{"exhaustive": {"check": []any{"switch", "typeswitch"}}}},
	{"multiline", map[string]map[string]any{"whitespace": {"multi-if": true, "multi-func": true}}},
	{"no_multiline", map[string]map[string]any{"whitespace": {"multi-if": false, "multi-func": false}}},
	{"funlen-lines", map[string]map[string]any{"funlen": {"lines": 1, "statements": 10}}},
	{"funlen-statements", map[string]map[string]any{"funlen": {"lines": 1, "statements": 1}}},
	{"funlen-inline", map[string]map[string]any{"funlen": {"lines": 1, "statements": 1}}},
	{"block-size-1", map[string]map[string]any{"nlreturn": {"block-size": 1}}},
	{"block-size-2", map[string]map[string]any{"nlreturn": {"block-size": 2}}},
	{"context-background", map[string]map[string]any{"usetesting": {"context-background": true}}},
	{"context-todo", map[string]map[string]any{"usetesting": {"context-todo": true}}},
	{"os-disabled-temp-dir", map[string]map[string]any{"usetesting": {"os-chdir": false, "os-mkdir-temp": false, "os-setenv": false, "os-create-temp": false, "os-temp-dir": true}}},
	{"t-begin", thelperOnly("test", "begin")},
	{"t-first", thelperOnly("test", "first")},
	{"t-name", thelperOnly("test", "name")},
	{"f-begin", thelperOnly("fuzz", "begin")},
	{"f-first", thelperOnly("fuzz", "first")},
	{"f-name", thelperOnly("fuzz", "name")},
	{"b-begin", thelperOnly("benchmark", "begin")},
	{"b-first", thelperOnly("benchmark", "first")},
	{"b-name", thelperOnly("benchmark", "name")},
	{"tb-begin", thelperOnly("tb", "begin")},
	{"tb-first", thelperOnly("tb", "first")},
	{"tb-name", thelperOnly("tb", "name")},
	{"exhaustruct-v5-test", exhaustructV5(map[string]any{"enforce-patterns": []any{`.*\.Test`}})},
	{"exhaustruct-v5-aliases", exhaustructV5(map[string]any{"enforce-patterns": []any{`.*\.(Base|Alias|Simple).*`}, "ignore-patterns": []any{`.*Excluded.*`}})},
	{"exhaustruct-v5-derived", exhaustructV5(map[string]any{"enforce-patterns": []any{`.*\.(Base|Derived|External|Simple).*`}, "ignore-patterns": []any{`.*Excluded.*`}})},
	{"exhaustruct-v5-embedded", exhaustructV5(map[string]any{"enforce-patterns": []any{`.*\.(Embedded|TestEmbedded|Simple).*`}})},
	{"exhaustruct-v5-generics", exhaustructV5(map[string]any{"enforce-patterns": []any{`.*\.testGenericStruct`}})},
	{"exhaustruct-v5-anonymous", exhaustructV5(map[string]any{"enforce-patterns": []any{`.*\.<anonymous>`}})},
	{"exhaustruct-v5-directives", exhaustructV5(map[string]any{"enforce-patterns": []any{`.*\.(Test|Embedded|Simple|WithOptionalDirective).*`}, "ignore-patterns": []any{`.*Excluded.*`}})},
	{"exhaustruct-v5-optional-pattern", exhaustructV5(map[string]any{"enforce-patterns": []any{`.*\.Test.*`}, "optional-patterns": []any{`.*\.TestOptionalByPattern`}, "explicit-mode": true})},
	{"exhaustruct-v5-explicit", exhaustructV5(map[string]any{"enforce-patterns": []any{`.*Enforced.*`}, "explicit-mode": true})},
	{"exhaustruct-v5-paren-tags", exhaustructV5(map[string]any{"ignore-patterns": []any{`.*\.ExcludedParen`}})},
	{"exhaustruct-v5-ignored-tags", exhaustructV5(map[string]any{"ignore-patterns": []any{`.*\.Excluded.*`, `.*\.<anonymous>`}})},
	{"exhaustruct-v5-allow-empty-returns", exhaustructV5(map[string]any{"allow-empty-returns": true})},
	{"exhaustruct-v5-allow-empty-declarations", exhaustructV5(map[string]any{"allow-empty-declarations": true})},
	{"exhaustruct-v5-allow-empty-blank-assignments", exhaustructV5(map[string]any{"allow-empty-blank-assignments": true})},
	{"exhaustruct-v5-allow-empty-patterns", exhaustructV5(map[string]any{"allow-empty-patterns": []any{".*Allowed.*", ".*Nested.*"}})},
}

func thelperOnly(group, check string) map[string]map[string]any {
	settings := map[string]any{}
	for _, g := range []string{"test", "fuzz", "benchmark", "tb"} {
		settings[g] = map[string]any{"begin": g == group && check == "begin", "first": g == group && check == "first", "name": g == group && check == "name"}
	}
	return map[string]map[string]any{"thelper": settings}
}

func exhaustructV5(s map[string]any) map[string]map[string]any {
	return map[string]map[string]any{"exhaustruct_v5": s}
}

// FlagsetChecks are the checks whose own upstream test data may live only under their flag sets.
var FlagsetChecks = map[string]bool{"exhaustive": true, "bodyclose": true, "nlreturn": true, "whitespace": true, "gocognit": true, "funlen": true, "exhaustruct_v5": true}

var annotatedFlagsets = map[string]bool{"bodyclose": true, "makezero": true, "spancheck": true, "exhaustruct_v5": true}

// FlagsetRuns returns the flag set of the name as the only run of its fixtures, and fails when it is not ported.
func FlagsetRuns(t *testing.T, name string) []Variant {
	t.Helper()
	for _, v := range FlagsetVariants {
		if v.Name == name {
			return []Variant{v}
		}
	}
	t.Fatalf("no flag set %q is ported to the oracle", name)
	return nil
}

var variantPairs = func() map[string][]Pair {
	out := map[string][]Pair{}
	for _, v := range append(slices.Clone(Variants), FlagsetVariants...) {
		as, err := typed.Select(slices.Sorted(maps.Keys(v.Settings)))
		if err == nil {
			as, err = typed.Configure(as, v.Settings)
		}
		if err != nil {
			panic(err)
		}
		for _, a := range as {
			if a.Native == nil {
				panic(fmt.Sprintf("the variant %s configures %s, which has no native analyzer", v.Name, a.Name))
			}
			out[v.Name] = append(out[v.Name], Pair{Want: a.Analyzer, Got: a.Native, Facts: facts[a.Name]})
		}
	}
	return out
}()

// Pairs returns the hosted and native analyzers the variant configures, built once when the package starts.
func (v Variant) Pairs(t *testing.T) []Pair {
	t.Helper()
	return variantPairs[v.Name]
}

// Oracles returns, for each pair, the analyzer that runs both sides and the verdict it fills, by check name.
func Oracles(pairs []Pair) (map[string]*Verdict, []typed.Analyzer) {
	verdicts := map[string]*Verdict{}
	var as []typed.Analyzer
	for _, p := range pairs {
		verdicts[p.Want.Name] = &Verdict{}
		as = append(as, oracle(p, verdicts[p.Want.Name]))
	}
	return verdicts, as
}

// Compare runs the oracles of the pairs on every package under dir and fails the test on a load or type error.
func Compare(t *testing.T, dir string, loader typed.Loader, pairs []Pair) (map[string]*Verdict, typed.Result) {
	t.Helper()
	verdicts, as := Oracles(pairs)
	if len(as) == 0 {
		return verdicts, typed.Result{}
	}
	var sc *config.Config
	for _, p := range pairs {
		if p.Staticcheck != nil {
			sc = p.Staticcheck
		}
	}
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: loader, Levers: typed.AllLevers(), Staticcheck: sc})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("%s: %d errors, first: %v", dir, len(res.Errors), res.Errors[0])
	}
	if err := typeErrors(dir, res); err != nil {
		t.Fatal(err)
	}
	return verdicts, res
}

var (
	anyTempModule = regexp.MustCompile(`(?:/[^/\s"]+)*/Test[^/\s"]*/\d{3}/`)
	anyGoBuild    = regexp.MustCompile(`(?:/[^/\s"]+)*/go-build/`)
	cgoFile       = regexp.MustCompile(`go-build/[0-9a-f]{2}/[0-9a-f]{64}-d\b`)
	cgoPrefix     = regexp.MustCompile(`_cgo_[0-9a-f]{12}_`)
)

var userDirs = sync.OnceValue(func() *strings.Replacer {
	type dir struct{ name, path string }
	var dirs []dir
	for _, d := range []struct {
		name string
		get  func() (string, error)
	}{
		{"$TMPDIR", func() (string, error) { return os.TempDir(), nil }},
		{"$CACHE", os.UserCacheDir},
		{"$CONFIG", os.UserConfigDir},
		{"$HOME", os.UserHomeDir},
	} {
		if p, err := d.get(); err == nil && p != "" {
			dirs = append(dirs, dir{d.name, p})
		}
	}
	slices.SortStableFunc(dirs, func(a, b dir) int { return len(b.path) - len(a.path) })
	var pairs []string
	for _, d := range dirs {
		pairs = append(pairs, "directory, for example "+d.path+`"`, "directory, for example "+d.name+`"`)
	}
	return strings.NewReplacer(pairs...)
})

// MachineIndependent strips from s the module directory, the build cache, temporary test directories and the user's
// directories, so a recorded line reads the same on every machine.
func MachineIndependent(s, dir string) string {
	return withoutCache(s, dir, goCache())
}

func withoutCache(s, dir, cache string) string {
	s = strings.ReplaceAll(s, dir+string(filepath.Separator), "")
	if cache != string(filepath.Separator) {
		s = strings.ReplaceAll(s, cache, "go-build/")
	}
	s = userDirs().Replace(anyGoBuild.ReplaceAllString(anyTempModule.ReplaceAllString(s, ""), "go-build/"))
	return cgoPrefix.ReplaceAllString(cgoFile.ReplaceAllString(s, "go-build/cgo-d"), "_cgo_X_")
}

// Compare runs the pairs on a module of the fixture and, on an upstream fixture, checks the expectations its files
// annotate.
func (f Fixture) Compare(t *testing.T, pairs []Pair) map[string]*Verdict {
	t.Helper()
	return f.CompareAs(t, pairs, f.Set == "upstream")
}

// CompareAs runs the pairs on a module of the fixture, checks its annotated expectations when annotate is set, and
// makes every line machine-independent.
func (f Fixture) CompareAs(t *testing.T, pairs []Pair, annotate bool) map[string]*Verdict {
	t.Helper()
	dir := f.Module(t)
	verdicts, res := Compare(t, dir, f.Loader(t, dir), pairs)
	if annotate && slices.ContainsFunc(pairs, func(p Pair) bool {
		return p.Want == hosted[f.Check] || f.Flags != "" && annotatedFlagsets[f.Check] && p.Want.Name == f.Check
	}) {
		annotated(t, dir, f.Check, res)
	}
	for _, v := range verdicts {
		for _, list := range [][]string{v.Hosted, v.Diffs} {
			for i := range list {
				list[i] = MachineIndependent(list[i], dir)
			}
		}
	}
	return verdicts
}

const noDiagnostics = ".no-diagnostics"

// Uncompared returns an error when the check of the fixture compared no diagnostic and its .no-diagnostics file does
// not say why.
func (f Fixture) Uncompared(verdicts map[string]*Verdict) error {
	v, ok := verdicts[f.Check]
	if !ok {
		if hosted[f.Check] == nil {
			return nil
		}
		return fmt.Errorf("%s: the oracle runs no pair for %s here", f.Dir, f.Check)
	}
	if v.Compared > 0 {
		return nil
	}
	b, err := os.ReadFile(filepath.Clean(filepath.Join(f.Dir, noDiagnostics)))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s: %s compared zero diagnostics; fix the fixture, or record why it has none in %s", f.Dir, f.Check, filepath.Join(f.Dir, noDiagnostics))
	}
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(b)) == "" {
		return fmt.Errorf("%s: %s is empty; it must say why the fixture compares no diagnostics", filepath.Join(f.Dir, noDiagnostics), noDiagnostics)
	}
	return nil
}

var unowned = map[string]bool{"config": true}

func (f Fixture) owner(t *testing.T) string {
	t.Helper()
	if unowned[f.Check] {
		return ""
	}
	if hosted[f.Check] == nil {
		t.Fatalf("the fixture %s is named after no registered analyzer, so no rule owns it", f.Dir)
	}
	return f.Check
}

// Selected reports whether -oracle.rules leaves the check of the fixture in; a fixture no rule owns always runs.
func (f Fixture) Selected(t *testing.T) bool {
	t.Helper()
	return unowned[f.Check] || Selected(t, f.Check)
}

// Recorded compares the hosted lines of the check that owns the fixture with its record of the label, or writes
// the record under -update.
func (f Fixture) Recorded(t *testing.T, label string, verdicts map[string]*Verdict) {
	t.Helper()
	f.record(t, label, verdicts, f.owner(t))
}

// RecordedAll is Recorded over the hosted lines of every check.
func (f Fixture) RecordedAll(t *testing.T, label string, verdicts map[string]*Verdict) {
	t.Helper()
	f.record(t, label, verdicts, "")
}

func ruleOf(line string) string {
	rule, _, _ := strings.Cut(line, " ")
	return rule
}

func recordLines(data []byte) []string {
	if s := strings.TrimSuffix(string(data), "\n"); s != "" {
		return strings.Split(s, "\n")
	}
	return nil
}

func (f Fixture) record(t *testing.T, label string, verdicts map[string]*Verdict, owner string) {
	t.Helper()
	kept := func(rule string) bool { return owner == "" || rule == owner }
	var lines []string
	for name, v := range verdicts {
		if !kept(name) || !Selected(t, name) {
			continue
		}
		for _, d := range v.Hosted {
			lines = append(lines, name+" "+d)
		}
	}
	slices.Sort(lines)
	path := Testdata("recorded", f.Set, f.Check, f.Version+label+".txt")
	want, err := os.ReadFile(filepath.Clean(path))
	if *update {
		if err == nil && filtering(t) {
			for _, l := range recordLines(want) {
				if kept(ruleOf(l)) && !Selected(t, ruleOf(l)) {
					lines = append(lines, l)
				}
			}
			slices.Sort(lines)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err != nil {
		t.Fatalf("no record of what the hosted analyzers report here; run the test with -update: %v", err)
	}
	if filtering(t) {
		want = []byte(strings.Join(slices.DeleteFunc(recordLines(want), func(l string) bool { return !Selected(t, ruleOf(l)) }), "\n") + "\n")
	}
	if got := strings.Join(lines, "\n") + "\n"; string(want) != got {
		recorded := recordLines(want)
		t.Errorf("the hosted analyzers no longer report what %s records (run with -update after reading the difference)\nonly recorded: %q\nonly reported: %q", path, minus(recorded, lines), minus(lines, recorded))
	}
}

// RecordedHost is the GOOS/GOARCH the records were made on and the default target of a fixture.
const RecordedHost = "linux/amd64"

// PlatformBound gives the checks whose fixtures load under another environment the variable and its value.
var PlatformBound = map[string][2]string{"SA1027": {"GOARCH", "386"}}

// Loader is the package Loader with the environment PlatformBound gives the check of the fixture.
func (f Fixture) Loader(tb testing.TB, dir string) typed.Loader {
	tb.Helper()
	g := goList(tb, dir)
	if env, ok := PlatformBound[strings.ToUpper(f.Check)]; ok {
		g.Environ = append(g.Environ, env[0]+"="+env[1])
	}
	return g
}
