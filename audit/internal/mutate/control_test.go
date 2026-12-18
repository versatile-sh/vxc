package mutate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/audit/internal/golist"
	"github.com/versatile-sh/vxc/audit/report"
)

func TestATimeoutCountsOnlyNextToAControlThatIsFast(t *testing.T) {
	const limit = 500 * time.Millisecond
	took := func(wall time.Duration) func(time.Duration) cmdResult {
		return func(limit time.Duration) cmdResult { return cmdResult{Wall: min(wall, limit), TimedOut: wall > limit} }
	}
	never := 1000 * time.Hour
	for name, c := range map[string]struct {
		mutant, control func(time.Duration) cmdResult
		maxTimeout      time.Duration
		status          report.Status
		reason          string
		mutants         int
		controls        int
	}{
		"an endless loop, a quiet machine":   {took(never), took(100 * time.Millisecond), 0, report.TimedOut, "", 2, 1},
		"a survivor, a slow machine":         {took(620 * time.Millisecond), took(610 * time.Millisecond), 0, report.Survived, "", 3, 1},
		"an endless loop, a slow machine":    {took(never), took(610 * time.Millisecond), 0, report.TimedOut, report.ReasonSlowMachine, 3, 1},
		"a slow machine, a user's own limit": {took(never), took(610 * time.Millisecond), limit, report.TimedOut, report.ReasonSlowMachine, 2, 1},
		"the control times out":              {took(never), took(never), 0, report.Unverified, report.ReasonControlFailed, 2, 2},
		"the control fails":                  {took(never), func(time.Duration) cmdResult { return cmdResult{Failed: true} }, 0, report.Unverified, report.ReasonControlFailed, 2, 2},
		"a memory cap":                       {func(time.Duration) cmdResult { return cmdResult{TimedOut: true, Capped: true} }, took(0), 0, report.TimedOut, "", 2, 0},
		"a kill":                             {func(time.Duration) cmdResult { return cmdResult{Failed: true} }, took(0), 0, report.Killed, "", 2, 0},
	} {
		p := &pkgRun{opts: Options{TimeoutFactor: 10}, mod: &modRun{opts: Options{MaxTimeout: c.maxTimeout}}, mutants: make([]report.Mutant, 1)}
		mutants, controls := 0, 0
		for range 2 {
			res := p.controlled(t.Context(), controlKey{0, "T"}, limit, func(d time.Duration) cmdResult { mutants++; return c.mutant(d) }, func(d time.Duration) cmdResult { controls++; return c.control(d) })
			p.mutants[0].Status = report.Survived
			if res.Failed {
				p.mutants[0].Status = report.Killed
			} else if res.TimedOut {
				p.mutants[0].Status = report.TimedOut
			}
		}
		p.settleControls()
		if m := p.mutants[0]; m.Status != c.status || m.Reason != c.reason || mutants != c.mutants || controls != c.controls {
			t.Errorf("%s: %s %q after %d runs and %d controls, want %s %q after %d and %d", name, m.Status, m.Reason, mutants, controls, c.status, c.reason, c.mutants, c.controls)
		}
	}
}

func lateModule(t *testing.T, slowed string) (string, []golist.Package) {
	t.Helper()
	t.Setenv("GOWORK", "off")
	root, slow := t.TempDir(), filepath.Join(t.TempDir(), "slow")
	for name, body := range map[string]string{
		"go.mod":       "module example.com/late\n\ngo 1.22\n",
		"late.go":      "package late\n\nfunc Add(x, y int) int { return x + y }\n\nfunc Sub(x, y int) int { return x - y }\n",
		"late_test.go": strings.ReplaceAll("package late\n\nimport (\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestMain(m *testing.M) {\n\tif v := os.Getenv(\"VXAUDIT_MUTANT\"); v != \"\" && v != \"0\" {\n\t\t_ = os.WriteFile(\"SLOW\", nil, 0o600)\n\t}\n\tif _, err := os.Stat(\"SLOW\"); err == nil {\n\t\t"+slowed+"\n\t}\n\ttime.Sleep(0)\n\tos.Exit(m.Run())\n}\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"sum\")\n\t}\n}\n\nfunc TestSub(t *testing.T) { Sub(5, 3) }\n", "SLOW", slow),
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	pkgs, err := golist.Load(t.Context(), root, []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	return root, pkgs
}

func TestAMachineThatTurnsSlowHidesNoSurvivor(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a fixture module")
	}
	for name, c := range map[string]struct {
		slowed   string
		add, sub report.Status
	}{
		"every process starts late":           {"time.Sleep(900 * time.Millisecond)", report.Killed, report.Survived},
		"the tests fail without a mutant too": {"if os.Getenv(\"VXAUDIT_MUTANT\") == \"0\" {\n\t\t\tos.Exit(1)\n\t\t}\n\t\ttime.Sleep(time.Minute)", report.Unverified, report.Unverified},
	} {
		root, pkgs := lateModule(t, c.slowed)
		res, err := Run(t.Context(), Options{Root: root, Jobs: 1, Selection: "cover", Operators: "arith"}, pkgs)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Mutants) == 0 {
			t.Fatalf("%s: no mutants", name)
		}
		for _, m := range res.Mutants {
			want := c.add
			if m.Function == "Sub" {
				want = c.sub
			}
			if m.Status != want {
				t.Errorf("%s: %s %s is %s (%s) by %v, want %s", name, m.Function, m.Operator, m.Status, m.Reason, m.Votes, want)
			}
		}
		if unjudged := c.add == report.Unverified; unjudged != (res.NoVerdict == len(res.Mutants)) {
			t.Errorf("%s: %d of %d without a verdict", name, res.NoVerdict, len(res.Mutants))
		}
	}
}

func withBinary(t *testing.T, plain, mutated string, status report.Status) (*modRun, *pkgRun) {
	t.Helper()
	dir := t.TempDir()
	binary := filepath.Join(dir, "late.test")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\nif [ \"$VXAUDIT_MUTANT\" = 0 ]; then\n"+plain+"\nelse\n"+mutated+"\nfi\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	opts := Options{Selection: "cover", TimeoutFactor: 10, MinTimeout: 300 * time.Millisecond}
	m := &modRun{opts: opts, procs: map[testID]time.Duration{}, walls: map[testID]time.Duration{}, byPath: map[string]*pkgRun{}}
	p := &pkgRun{opts: opts, mod: m, pkg: golist.Package{ImportPath: "p", Dir: dir}, mutBinary: binary, sites: []site{{ID: 1}}, infos: []testInfo{{Name: "TestA"}, {Name: "TestB"}}, tests: []report.TestResult{{Package: "p", Name: "TestA", Covers: 1}, {Package: "p", Name: "TestB", Covers: 1}}, hasTests: true, tester: true, killedBy: make([][]testID, 1), covering: make([][]testID, 1), mutants: []report.Mutant{{ID: 1, Package: "p", Status: status}}}
	m.pkgs, m.byPath["p"] = []*pkgRun{p}, p
	return m, p
}

func TestATimeoutOfTheKeptTestsProvesNothingOnASlowMachine(t *testing.T) {
	for name, c := range map[string]struct {
		plain, mutated string
		killed         bool
	}{
		"both are late":                    {"sleep 0.7", "sleep 0.7", false},
		"the tests fail without a mutant":  {"exit 1", "sleep 60", false},
		"an endless loop, a quiet machine": {"exit 0", "sleep 60", true},
		"a late kill":                      {"sleep 0.7", "sleep 0.7; exit 1", true},
	} {
		m, p := withBinary(t, c.plain, c.mutated, report.Killed)
		still, _, missing, err := m.verifyKept(t.Context(), []testID{{Pkg: "p", Name: "TestB"}}, []siteRef{{p: p}})
		if err != nil {
			t.Fatal(err)
		}
		if (still == 1) != c.killed || (len(missing) == 0) != c.killed {
			t.Errorf("%s: %d killed, %d missing, want killed %v", name, still, len(missing), c.killed)
		}
	}
}

func TestAPruneIsNotProvenWhileAMutantIsNotJudged(t *testing.T) {
	for status, proven := range map[report.Status]bool{report.Unverified: false, report.Survived: true} {
		m, _ := withBinary(t, "exit 0", "exit 0", status)
		if err := m.pruneSuite(t.Context()); err != nil {
			t.Fatal(err)
		}
		if m.prune.Proven != proven || proven != (len(m.prune.Removed) > 0) {
			t.Errorf("%s: proven %v, removed %v, %v", status, m.prune.Proven, m.prune.Removed, m.prune.UnprovenReasons)
		}
	}
}
