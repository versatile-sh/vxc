//go:build replay

package app_test

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/app"
)

type pkgTimes struct {
	Total float64            `json:"total"`
	Tests map[string]float64 `json:"tests"`
}

func baseline(t *testing.T, name string) map[string]pkgTimes {
	t.Helper()
	path := os.Getenv("VXTEST_REPLAY_TIMES_" + strings.ToUpper(name))
	if path == "" {
		t.Skipf("VXTEST_REPLAY_TIMES_%s=<per-test times json> not set", strings.ToUpper(name))
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]pkgTimes{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func weight(times map[string]pkgTimes, pkg, test string) float64 {
	pt := times[pkg]
	if w, ok := pt.Tests[test]; ok {
		return w
	}
	if len(pt.Tests) == 0 {
		return 0
	}
	return pt.Total / float64(len(pt.Tests))
}

func pct(xs []float64, p float64) float64 {
	s := slices.Clone(xs)
	sort.Float64s(s)
	if len(s) == 0 {
		return 0
	}
	return s[int(p*float64(len(s)-1))]
}

func TestReplayTestGranularityGain(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("VXTEST_REPLAY_HISTORY"))
	if n == 0 {
		t.Skip("VXTEST_REPLAY_HISTORY=<commits> not set")
	}
	for name, c := range corpora(t) {
		t.Run(name, func(t *testing.T) {
			dir := worktree(t, name)
			times := baseline(t, name)
			cmd := exec.CommandContext(t.Context(), "git", "rev-list", "--first-parent", "-n", strconv.Itoa(n), c.Head)
			cmd.Dir = dir
			raw, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			var rows []string
			var frac, speed, binFrac []float64
			for _, rev := range strings.Fields(string(raw)) {
				checkout(t, dir, rev)
				pats := patterns(t, dir)
				base := plan(t, dir, append([]string{"-since", rev + "^"}, pats...)...)
				g := plan(t, dir, append([]string{"-since", rev + "^", "-granularity", "test"}, pats...)...)
				pkgCost, testCost, tests, binsPkg, binsTest := 0.0, 0.0, 0, 0, 0
				for _, s := range base.Result.Selected {
					pkgCost += times[s.Package].Total
					binsPkg++
				}
				if base.Result.All {
					binsPkg = base.Result.Total
					for _, pt := range times {
						pkgCost += pt.Total
					}
				}
				why := ""
				switch gr := g.Granular; {
				case g.Result.All:
					testCost, binsTest, why = pkgCost, binsPkg, "every package"
				case gr == nil || gr.Skipped != "":
					testCost, binsTest, why = pkgCost, binsPkg, "not applied"
					if gr != nil {
						why = gr.Skipped
					}
				default:
					for _, s := range g.Result.Selected {
						switch ts := gr.Tests[s.Package]; {
						case gr.Whole[s.Package] != "":
							testCost += times[s.Package].Total
							binsTest++
						case len(ts) > 0:
							for _, tn := range ts {
								testCost += weight(times, s.Package, tn)
							}
							tests += len(ts)
							binsTest++
						}
					}
					decls := gr.Changed
					why = fmt.Sprintf("%d decls, %d whole", decls, len(selectedWhole(g)))
				}
				rows = append(rows, fmt.Sprintf("%s\t%d\t%d\t%.2f\t%.2f\t%d\t%d\t%d\t%s", rev[:12], len(base.Result.Selected), len(g.Result.Selected), pkgCost, testCost, tests, binsPkg, binsTest, why))
				if pkgCost > 0 {
					frac = append(frac, testCost/pkgCost)
					speed = append(speed, pkgCost/max(testCost, 0.05))
				}
				if binsPkg > 0 {
					binFrac = append(binFrac, float64(binsTest)/float64(binsPkg))
				}
			}
			checkout(t, dir, c.Head)
			if out := os.Getenv("VXTEST_REPLAY_OUT"); out != "" {
				head := "commit\tpkgs_package_mode\tpkgs_test_mode\tcost_package_s\tcost_test_s\ttests_run\tbinaries_package\tbinaries_test\tnote\n"
				if err := os.WriteFile(out+"."+name+".tsv", []byte(head+strings.Join(rows, "\n")+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			sum := 0.0
			for _, f := range frac {
				sum += f
			}
			t.Logf("%s: %d commits with selected tests; test-time fraction test/package mean %.3f p10 %.3f p50 %.3f p90 %.3f; speedup p10 %.1fx p50 %.1fx p90 %.1fx; binaries fraction p50 %.3f p90 %.3f",
				name, len(frac), sum/float64(max(len(frac), 1)), pct(frac, .1), pct(frac, .5), pct(frac, .9), pct(speed, .1), pct(speed, .5), pct(speed, .9), pct(binFrac, .5), pct(binFrac, .9))
		})
	}
}

func selectedWhole(p app.Plan) []string {
	var out []string
	for _, s := range p.Result.Selected {
		if p.Granular.Whole[s.Package] != "" {
			out = append(out, s.Package)
		}
	}
	return out
}

var functionFaults = map[string][][2]string{
	"etcd": {
		{"server/lease/lessor.go", "lessor.Grant"},
		{"server/storage/mvcc/kvstore_txn.go", "storeTxnCommon.rangeKeys"},
		{"server/storage/wal/wal.go", "WAL.Reopen"},
		{"client/v3/kv.go", "OpResponse.Put"},
		{"pkg/traceutil/trace.go", "writeFields"},
		{"server/etcdserver/api/membership/cluster.go", "RaftCluster.Member"},
		{"client/pkg/transport/listener.go", "wrapTLS"},
		{"server/storage/backend/batch_tx.go", "batchTx.Lock"},
		{"pkg/schedule/schedule.go", "fifo.Schedule"},
		{"pkg/schedule/schedule.go", "fifo.Pending"},
	},
}

func injectPanic(t *testing.T, file, fn string) {
	t.Helper()
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		name := fd.Name.Name
		if fd.Recv != nil {
			switch r := fd.Recv.List[0].Type.(type) {
			case *ast.StarExpr:
				name = r.X.(*ast.Ident).Name + "." + name
			case *ast.Ident:
				name = r.Name + "." + name
			}
		}
		if name != fn {
			continue
		}
		at := fset.Position(fd.Body.Lbrace).Offset + 1
		out := append(append(append([]byte{}, src[:at]...), []byte(" panic(\"vxtest-fault\");")...), src[at:]...)
		if err := os.WriteFile(file, out, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatalf("%s: no function %s", file, fn)
}

func failures(t *testing.T, dir string, pkgs []string) (tests map[string]bool, broken map[string]bool) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"test", "-short", "-count=1", "-vet=off", "-p", "3", "-json"}, pkgs...)...)
	cmd.Dir = dir
	raw, _ := cmd.Output()
	tests, broken = map[string]bool{}, map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		var e struct{ Action, Package, Test, ImportPath string }
		if json.Unmarshal([]byte(line), &e) != nil {
			continue
		}
		switch {
		case e.Action == "fail" && e.Test != "" && !strings.Contains(e.Test, "/"):
			tests[e.Package+"|"+e.Test] = true
		case e.Action == "fail" && e.Test == "":
			broken[e.Package] = true
		case e.Action == "build-fail":
			broken[e.ImportPath] = true
		}
	}
	return tests, broken
}

func TestReplayInjectedFunctionFaultsAreAllSelectedByTest(t *testing.T) {
	for name, faults := range functionFaults {
		t.Run(name, func(t *testing.T) {
			dir := worktree(t, name)
			pats := patterns(t, dir)
			for _, f := range faults {
				checkout(t, dir, corpora(t)[name].Head)
				injectPanic(t, filepath.Join(dir, f[0]), f[1])
				pk := plan(t, dir, append([]string{"-since", "HEAD"}, pats...)...)
				tl := plan(t, dir, append([]string{"-since", "HEAD", "-granularity", "test"}, pats...)...)
				var pkgs []string
				for _, s := range pk.Result.Selected {
					pkgs = append(pkgs, s.Package)
				}
				tests, broken := failures(t, dir, pkgs)
				run := 0
				if g := tl.Granular; g != nil {
					for _, ts := range g.Tests {
						run += len(ts)
					}
				}
				var miss []string
				ok := func(pkg string) bool {
					g := tl.Granular
					if tl.Result.All || g == nil || g.Skipped != "" || g.Whole[pkg] != "" {
						return true
					}
					return len(g.Tests[pkg]) > 0 || slices.Contains(g.Build, pkg)
				}
				for k := range tests {
					pkg, tn, _ := strings.Cut(k, "|")
					g := tl.Granular
					if tl.Result.All || g == nil || g.Skipped != "" || g.Whole[pkg] != "" || slices.Contains(g.Tests[pkg], tn) {
						continue
					}
					miss = append(miss, k)
				}
				for pkg := range broken {
					if !ok(pkg) {
						miss = append(miss, pkg)
					}
				}
				t.Logf("fault %s %s: package mode %d packages, failing %d tests and %d packages; test mode runs %d tests, missed %d %v", f[0], f[1], len(pkgs), len(tests), len(broken), run, len(miss), miss)
				if len(miss) > 0 {
					t.Errorf("fault %s %s: missed %v", f[0], f[1], miss)
				}
			}
			checkout(t, dir, corpora(t)[name].Head)
		})
	}
}
