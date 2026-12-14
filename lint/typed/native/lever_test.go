package native_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/typed"
)

var nativeDeps, hostedDeps, keptDeps = cache.NewMemory(), cache.NewMemory(), cache.NewMemory()

func findings(t *testing.T, dir string, loader typed.Loader, store cache.Store, change func(*typed.Options)) typed.Result {
	t.Helper()
	as, err := typed.Select(selectedPorted(t))
	if err != nil {
		t.Fatal(err)
	}
	opts := typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: loader, Store: store, DepStore: nativeDeps, Levers: typed.AllLevers()}
	if change != nil {
		change(&opts)
	}
	res, err := typed.Run(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func selectedPorted(tb testing.TB) []string {
	tb.Helper()
	return slices.DeleteFunc(typed.Ported(), func(n string) bool { return !selected(tb, n) })
}

func failedPackages(errs []error) int {
	pkgs := map[string]bool{}
	for _, err := range errs {
		if ae, ok := errors.AsType[*typed.AnalyzerError](err); ok {
			pkgs[ae.Package] = true
		} else {
			pkgs[err.Error()] = true
		}
	}
	return len(pkgs)
}

func analyzerFailures(t *testing.T, errs []error) []string {
	t.Helper()
	var failures []string
	for _, err := range errs {
		ae, ok := errors.AsType[*typed.AnalyzerError](err)
		if !ok {
			t.Fatalf("unexpected engine error: %v", err)
		}
		message := ae.Err.Error()
		if strings.HasPrefix(message, "panic: ") {
			message, _, _ = strings.Cut(message, "\n")
		}
		failures = append(failures, fmt.Sprintf("%s: %s: %s", ae.Package, ae.Analyzer, message))
	}
	slices.Sort(failures)
	return failures
}

func sameResult(t *testing.T, what string, got, want typed.Result) {
	t.Helper()
	sameFindings(t, what, got.Findings, want.Findings)
	if a, b := analyzerFailures(t, got.Errors), analyzerFailures(t, want.Errors); !slices.Equal(a, b) {
		t.Errorf("%s: analyzer failures %q, the native run has %q", what, a, b)
	}
}

func sameFindings(t *testing.T, what string, got, want []port.Finding) {
	t.Helper()
	bare := func(fs []port.Finding) []port.Finding {
		out := slices.Clone(fs)
		for i := range out {
			out[i].Seq = 0
		}
		slices.SortFunc(out, func(a, b port.Finding) int { return strings.Compare(fmt.Sprintf("%v", a), fmt.Sprintf("%v", b)) })
		return out
	}
	if !slices.Equal(bare(got), bare(want)) {
		t.Errorf("%s: %d findings, the native run has %d", what, len(got), len(want))
	}
}

func TestTheNativeLeverChangesNoFinding(t *testing.T) {
	t.Parallel()
	var total atomic.Int64
	for _, f := range fixtures(t) {
		if !selected(t, f.check) {
			continue
		}
		t.Run(filepath.Join(f.set, f.check, f.version), func(t *testing.T) {
			t.Parallel()
			dir, store := f.module(t), cache.NewMemory()
			native := findings(t, dir, loader(t, dir), store, nil)
			hosted := findings(t, dir, loader(t, dir), store, func(o *typed.Options) { o.Levers.Native, o.DepStore = false, hostedDeps })
			kept := findings(t, dir, loader(t, dir), store, func(o *typed.Options) { o.Hosted, o.DepStore = selectedPorted(t), keptDeps })
			again := findings(t, dir, loader(t, dir), store, nil)
			var wantErrors []string
			if f.check == "config" && selected(t, "godot") {
				wantErrors = append(wantErrors, "example.com/moved: godot: parse input file: read file: open moved/conf/elsewhere.go: no such file or directory")
			}
			if f.check == "config" && selected(t, "revive") {
				wantErrors = append(wantErrors, "example.com/moved: revive: error during linting: open moved/conf/elsewhere.go: no such file or directory")
			}
			for _, result := range []typed.Result{native, hosted, kept, again} {
				var got []string
				for _, err := range result.Errors {
					got = append(got, machineIndependent(err.Error(), dir))
				}
				slices.Sort(got)
				if !slices.Equal(got, wantErrors) {
					t.Errorf("analysis errors %q, want %q", got, wantErrors)
				}
			}
			sameResult(t, "every check hosted", hosted, native)
			sameResult(t, "each check kept hosted", kept, native)
			sameResult(t, "the native run from the cache", again, native)
			if hosted.Stats.Checked == 0 {
				t.Error("the hosted run replayed the entries of the native run")
			}
			if failed := failedPackages(again.Errors); again.Stats.Checked != failed {
				t.Errorf("the second native run checked %d packages again, %d failed", again.Stats.Checked, failed)
			}
			total.Add(int64(len(native.Findings)))
		})
	}
	t.Cleanup(func() {
		if total.Load() == 0 && !t.Failed() {
			t.Error("no finding was compared")
		}
	})
}

func deprecatedUses(t *testing.T, dir string, store cache.Store, names []string, change func(*typed.Options)) typed.Result {
	t.Helper()
	as, err := typed.Select(names)
	if err != nil {
		t.Fatal(err)
	}
	opts := typed.Options{Dir: dir, Patterns: []string{"./use/..."}, Analyzers: as, Loader: loader(t, dir), Store: store, Levers: typed.AllLevers()}
	if change != nil {
		change(&opts)
	}
	res, err := typed.Run(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("%d errors, first: %v", len(res.Errors), res.Errors[0])
	}
	res.Findings = slices.DeleteFunc(res.Findings, func(f port.Finding) bool { return f.Rule != "SA1019" })
	return res
}

func TestNativeFactsAnswerTheSameFromTheCacheAndForEveryLever(t *testing.T) {
	t.Parallel()
	if !selected(t, "SA1019") {
		t.Log("-oracle.rules leaves SA1019 out")
		return
	}
	f := fixture{set: "extra", check: "SA1019", version: "go1.21", dir: filepath.Join("testdata", "extra", "SA1019", "go1.21")}
	dir, store := f.module(t), cache.NewMemory()
	hosted := deprecatedUses(t, dir, nil, []string{"SA1019"}, func(o *typed.Options) { o.Levers.Native = false })
	if len(hosted.Findings) == 0 {
		t.Fatal("the hosted SA1019 reports nothing on the fixture")
	}
	cold := deprecatedUses(t, dir, store, []string{"SA1019"}, nil)
	warm := deprecatedUses(t, dir, store, []string{"SA1019", "copylocks"}, nil)
	unscoped := deprecatedUses(t, dir, nil, []string{"SA1019"}, func(o *typed.Options) { o.Levers.ScopedFacts = false })
	sameFindings(t, "native, cold cache", cold.Findings, hosted.Findings)
	sameFindings(t, "native, the facts of the dependencies read from the cache", warm.Findings, hosted.Findings)
	sameFindings(t, "native, facts of every analyzer", unscoped.Findings, hosted.Findings)
	if warm.Stats.Hits == 0 || warm.Stats.Checked == 0 {
		t.Fatalf("the second run must replay the dependencies and check the roots again: %d hits, %d checked", warm.Stats.Hits, warm.Stats.Checked)
	}
}

func TestTheOracleCatchesAWrongFact(t *testing.T) {
	t.Parallel()
	if !selected(t, "SA1019") {
		t.Log("-oracle.rules leaves SA1019 out")
		return
	}
	f := fixture{set: "extra", check: "SA1019", version: "go1.21", dir: filepath.Join("testdata", "extra", "SA1019", "go1.21")}
	p := slices.IndexFunc(ported(), func(p pair) bool { return p.want.Name == "SA1019" })
	right := ported()[p]
	wrong := right
	wrong.facts = func(pass *analysis.Pass) (hosted, native []string) {
		hosted, native = right.facts(pass)
		return hosted, native[min(1, len(native)):]
	}
	if v := f.compare(t, []pair{right})["SA1019"]; v.facts == 0 || len(v.diffs) != 0 {
		t.Fatalf("the right facts: %d compared, %d differences", v.facts, len(v.diffs))
	}
	v := f.compare(t, []pair{wrong})["SA1019"]
	if len(v.diffs) == 0 {
		t.Fatalf("a lost fact was not caught over %d facts", v.facts)
	}
	t.Logf("%d facts compared, %d differences, first: %.200s", v.facts, len(v.diffs), v.diffs[0])
}

func TestHostedCopylocksDoesNotReplayNativeFindings(t *testing.T) {
	dir := fixture{dir: filepath.Join("testdata", "upstream", "copylocks", "go1.21"), version: "go1.21"}.module(t)
	store := cache.NewMemory()
	as, err := typed.Select([]string{"copylocks"})
	if err != nil {
		t.Fatal(err)
	}
	run := func(hosted []string) typed.Result {
		res, err := typed.Run(t.Context(), typed.Options{
			Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: loader(t, dir),
			Store: store, Levers: typed.AllLevers(), Hosted: hosted,
		})
		if err != nil || len(res.Errors) > 0 || len(res.Findings) == 0 {
			t.Fatalf("copylocks: %v, errors %v, findings %v", err, res.Errors, res.Findings)
		}
		return res
	}
	native := run(nil)
	hosted := run([]string{"copylocks"})
	sameFindings(t, "hosted copylocks", hosted.Findings, native.Findings)
	if hosted.Stats.Checked == 0 {
		t.Fatal("the hosted pass reused the native result")
	}
	if warm := run(nil); warm.Stats.Checked != 0 {
		t.Fatal("the hosted pass displaced the native result")
	}
}
