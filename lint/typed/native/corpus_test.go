//go:build parity

package native_test

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/native"
)

var corpora = []string{"cobra", "etcd", "prometheus", "hugo", "kubernetes"}

var goroot = []struct{ name, dir string }{{"std", "src"}, {"cmd", filepath.Join("src", "cmd")}}

const shown = 20

const knownUnloaded = 2

var checksWithNoStaticcheckTestData = []string{
	"appends", "arangolint", "asmdecl", "assign", "atomic", "atomicalign", "bools", "buildtag",
	"cgocall", "clickhouselint", "containedctx", "copylocks", "deepequalerrors", "defers", "directive", "durationcheck",
	"errname", "errorsas", "fieldalignment", "forcetypeassert", "framepointer", "hostport", "httpmux", "httpresponse",
	"ifaceassert", "loopclosure", "lostcancel", "nilerr", "nilfunc", "nilness", "nilnesserr", "noctx",
	"noinlineerr", "reflectvaluecompare", "shift", "sigchanyzer", "slog", "sortslice", "sqlclosecheck", "stdmethods",
	"stdversion", "stringintconv", "structtag", "tests", "timeformat", "tparallel", "unmarshal", "unreachable",
	"unsafeptr", "unusedwrite", "waitgroup", "wastedassign",
}

func corpus(t *testing.T, dir string) {
	t.Run("default", func(t *testing.T) { corpusUnder(t, dir, "", only(ported())) })
	t.Run("dispatch", func(t *testing.T) { corpusUnder(t, dir, ".dispatch", only(dispatched())) })
	for _, v := range variants {
		t.Run(v.name, func(t *testing.T) {
			if pairs := only(v.pairs(t)); len(pairs) > 0 {
				corpusUnder(t, dir, "."+v.name, pairs)
			}
		})
	}
}

// only keeps the pairs named in VX_ORACLE_ONLY, a comma-separated list, or all of them when it is unset.
func only(pairs []pair) []pair {
	names := os.Getenv("VX_ORACLE_ONLY")
	if names == "" {
		return pairs
	}
	return slices.DeleteFunc(slices.Clone(pairs), func(p pair) bool { return !slices.Contains(strings.Split(names, ","), p.want.Name) })
}

func corpusUnder(t *testing.T, dir, label string, pairs []pair) {
	verdicts, res := compare(t, dir, typed.KitLoad{Environ: os.Environ()}, pairs)
	for _, name := range slices.Sorted(maps.Keys(verdicts)) {
		v := verdicts[name]
		for _, d := range v.diffs[:min(shown, len(v.diffs))] {
			t.Errorf("%s%s: %s", name, label, d)
		}
		t.Logf("%s%s: %d diagnostics compared, %d differences, %d facts", name, label, v.compared, len(v.diffs), v.facts)
	}
	t.Logf("%d packages, %d analysed for findings, %d findings", res.Stats.Packages, res.Stats.Roots, len(res.Findings))
}

func TestPortedChecksMatchTheHostedOnesOnCorpora(t *testing.T) {
	root := os.Getenv("VX_CORPUS")
	if root == "" {
		t.Fatal("set VX_CORPUS to the directory that holds the corpus checkouts: cobra, etcd, prometheus, hugo, kubernetes")
	}
	for _, name := range corpora {
		t.Run(name, func(t *testing.T) { corpus(t, filepath.Join(root, name)) })
	}
}

func TestPortedChecksMatchTheHostedOnesOnTheGoTree(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range goroot {
		t.Run(g.name, func(t *testing.T) { corpus(t, filepath.Join(strings.TrimSpace(string(out)), g.dir)) })
	}
}

const upstreamStaticcheck = "honnef.co/go/tools@v0.8.2"

func upstreamModule(t *testing.T) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "mod", "download", "-json", upstreamStaticcheck)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go mod download %s: %v", upstreamStaticcheck, err)
	}
	var m struct{ Dir string }
	if err := json.Unmarshal(out, &m); err != nil || m.Dir == "" {
		t.Fatalf("go mod download %s: no directory in %q: %v", upstreamStaticcheck, out, err)
	}
	return m.Dir
}

func TestPortedChecksMatchTheHostedOnesOnAllTheTestDataOfUpstream(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(upstreamModule(t), "*", "*", "testdata", "go*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no test data of upstream in the module cache (go mod download honnef.co/go/tools@v0.8.2): %v", err)
	}
	compared, own, unloaded := map[string]int{}, map[string]int{}, 0
	for _, d := range dirs {
		f := fixture{set: "module cache", check: filepath.Base(filepath.Dir(filepath.Dir(d))), version: filepath.Base(d), dir: d}
		verdicts, as := oracles(ported())
		dir := f.module(t)
		if _, err := analyse(t, dir, f.loader(t, dir), as); err != nil {
			unloaded++
			t.Logf("%s/%s not compared: %.200s", f.check, f.version, err.Error())
			continue
		}
		for name, v := range verdicts {
			for _, diff := range v.diffs {
				t.Errorf("%s/%s: %s: %s", f.check, f.version, name, diff)
			}
			compared[name] += v.compared
			if strings.EqualFold(name, f.check) {
				own[name] += v.compared
			}
		}
	}
	t.Logf("%d test data modules, %d not compared, diagnostics compared: %v", len(dirs), unloaded, compared)
	if unloaded > knownUnloaded {
		t.Errorf("%d test data modules not compared, %d expected (sa1019/go1.0 and sa5008/go1.0 import modules the cache lacks)", unloaded, knownUnloaded)
	}
	for _, a := range native.Checks {
		if !requiresOwnStaticcheckData(a.Name) {
			if own[a.Name] != 0 {
				t.Errorf("%s is listed as having no test data in the staticcheck module, compared %d on a directory of its name", a.Name, own[a.Name])
			}
			continue
		}
		if compared[a.Name] == 0 || own[a.Name] == 0 {
			t.Errorf("%s: %d diagnostics compared, %d on its own test data", a.Name, compared[a.Name], own[a.Name])
		}
	}
}

func requiresOwnStaticcheckData(name string) bool {
	return !slices.Contains(checksWithNoStaticcheckTestData, name)
}

func TestTheExemptionListsEveryCheckWithNoStaticcheckTestData(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(upstreamModule(t), "*", "*", "testdata", "go*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no test data of upstream in the module cache (go mod download honnef.co/go/tools): %v", err)
	}
	withData := map[string]struct{}{}
	for _, d := range dirs {
		withData[strings.ToLower(filepath.Base(filepath.Dir(filepath.Dir(d))))] = struct{}{}
	}
	var want []string
	for _, a := range native.Checks {
		if _, ok := withData[strings.ToLower(a.Name)]; !ok {
			want = append(want, a.Name)
		}
	}
	slices.Sort(want)
	got := slices.Clone(checksWithNoStaticcheckTestData)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("exemption %v, checks with no staticcheck test data %v", got, want)
	}
}
