//go:build replay

package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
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

type corpus struct {
	Head   string `json:"head"`
	Faults []struct {
		Package string   `json:"package"`
		File    string   `json:"file"`
		Failing []string `json:"failing"`
	} `json:"faults"`
	Commits []struct {
		Commit      string   `json:"commit"`
		Size        string   `json:"size"`
		RefSelected int      `json:"reference_selected"`
		FullFail    []string `json:"full_fail"`
	} `json:"commits"`
	Exec *struct {
		File string `json:"file"`
		In   string `json:"faulty_failing_tests_only_in"`
	} `json:"exec"`
}

var docsIgnore = []string{"-ignore", "*.md", "-ignore", "Documentation/**", "-ignore", "docs/**", "-ignore", ".github/**", "-ignore", "web/ui/**", "-ignore", "CHANGELOG/**"}

func corpora(t *testing.T) map[string]corpus {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "replay.json"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]corpus{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func worktree(t *testing.T, name string) string {
	t.Helper()
	dir := os.Getenv("VXTEST_REPLAY_" + strings.ToUpper(name))
	if dir == "" {
		t.Skipf("VXTEST_REPLAY_%s=<work tree of the %s clone> not set", strings.ToUpper(name), name)
	}
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOFLAGS", "-e")
	return dir
}

func checkout(t *testing.T, dir, rev string) {
	t.Helper()
	for _, args := range [][]string{{"checkout", "-q", "-f", "--detach", rev}, {"clean", "-qfdx"}} {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

func patterns(t *testing.T, dir string) []string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "work", "edit", "-json")
	cmd.Dir = dir
	raw, err := cmd.Output()
	if err != nil {
		return []string{"./..."}
	}
	var w struct{ Use []struct{ DiskPath string } }
	if err := json.Unmarshal(raw, &w); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, u := range w.Use {
		out = append(out, "./"+strings.TrimPrefix(filepath.ToSlash(filepath.Clean(u.DiskPath)), "./")+"/...")
	}
	for i, p := range out {
		if p == "././..." || p == "./..." {
			out[i] = "./..."
		}
	}
	return out
}

func plan(t *testing.T, dir string, args ...string) app.Plan {
	t.Helper()
	var out, errOut bytes.Buffer
	if code := app.Test(t.Context(), dir, append([]string{"-dry-run", "-format", "json"}, args...), &out, &errOut); code != 0 {
		t.Fatalf("vxtest %v: exit %d\n%s", args, code, errOut.String())
	}
	var p app.Plan
	if err := json.Unmarshal(out.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.Warning != "" {
		t.Fatalf("vxtest %v fell back: %s", args, p.Warning)
	}
	return p
}

func selected(p app.Plan) map[string]bool {
	out := map[string]bool{}
	for _, s := range p.Result.Selected {
		out[s.Package] = true
	}
	return out
}

func missed(p app.Plan, failing []string) []string {
	sel := selected(p)
	var out []string
	for _, f := range failing {
		if !p.Result.All && !sel[f] {
			out = append(out, f)
		}
	}
	return out
}

func appendTo(t *testing.T, file, text string) {
	t.Helper()
	f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReplayInjectedFaultsAreAllSelected(t *testing.T) {
	for name, c := range corpora(t) {
		t.Run(name, func(t *testing.T) {
			dir := worktree(t, name)
			pats := patterns(t, dir)
			for _, f := range c.Faults {
				checkout(t, dir, c.Head)
				appendTo(t, filepath.Join(dir, f.File), "\nfunc init() { panic(\"vxtest-fault\") }\n")
				p := plan(t, dir, append([]string{"-since", "HEAD"}, pats...)...)
				m := missed(p, f.Failing)
				t.Logf("fault %s: failing %d, selected %d of %d, missed %d", f.Package, len(f.Failing), len(p.Result.Selected), p.Result.Total, len(m))
				if len(m) > 0 {
					t.Errorf("fault in %s: missed %v", f.File, m)
				}
			}
			if c.Exec != nil {
				checkout(t, dir, c.Head)
				appendTo(t, filepath.Join(dir, c.Exec.File), "\nvar _ = 0\n")
				p := plan(t, dir, append([]string{"-since", "HEAD"}, pats...)...)
				t.Logf("binary change %s: selected %d of %d, %s selected: %v", c.Exec.File, len(p.Result.Selected), p.Result.Total, c.Exec.In, selected(p)[c.Exec.In])
				if !selected(p)[c.Exec.In] {
					t.Errorf("a change to %s does not select %s, whose tests run that binary", c.Exec.File, c.Exec.In)
				}
			}
			checkout(t, dir, c.Head)
		})
	}
}

func TestReplayCommitsMissNoFailureTheChangeCaused(t *testing.T) {
	for name, c := range corpora(t) {
		t.Run(name, func(t *testing.T) {
			dir := worktree(t, name)
			always := map[string]int{}
			for _, cm := range c.Commits {
				for _, f := range cm.FullFail {
					always[f]++
				}
			}
			t.Logf("%-12s %-6s %8s %8s %8s %6s %s", "commit", "size", "default", "docs-ign", "ref", "fails", "missed with docs ignored (baseline failures: they fail on every replayed commit)")
			for _, cm := range c.Commits {
				checkout(t, dir, cm.Commit)
				pats := patterns(t, dir)
				p := plan(t, dir, append([]string{"-since", cm.Commit + "^"}, pats...)...)
				d := plan(t, dir, append(append([]string{"-since", cm.Commit + "^"}, docsIgnore...), pats...)...)
				m := missed(d, cm.FullFail)
				t.Logf("%-12s %-6s %4d/%-3d %4d/%-3d %8d %6d %v", cm.Commit[:12], cm.Size, len(p.Result.Selected), p.Result.Total, len(d.Result.Selected), d.Result.Total, cm.RefSelected, len(cm.FullFail), m)
				for _, f := range append(missed(p, cm.FullFail), m...) {
					if always[f] != len(c.Commits) {
						t.Errorf("%s missed %s, which does not fail on every replayed commit", cm.Commit[:12], f)
					}
				}
			}
			checkout(t, dir, c.Head)
		})
	}
}

func TestReplayHistorySelectedFraction(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("VXTEST_REPLAY_HISTORY"))
	if n == 0 {
		t.Skip("VXTEST_REPLAY_HISTORY=<commits> not set")
	}
	records := os.Getenv("VXTEST_REPLAY_RECORDS")
	for name, c := range corpora(t) {
		t.Run(name, func(t *testing.T) {
			dir := worktree(t, name)
			cmd := exec.CommandContext(t.Context(), "git", "rev-list", "--first-parent", "-n", strconv.Itoa(n), c.Head)
			cmd.Dir = dir
			raw, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			revs := strings.Fields(string(raw))
			var cached []string
			if records != "" {
				slices.Reverse(revs)
				cached = []string{"-cache", filepath.Join(records, name)}
				checkout(t, dir, revs[0]+"^")
				runAll(t, dir, cached, patterns(t, dir))
			}
			var def, docs []float64
			allDef, allDocs := 0, 0
			for _, rev := range revs {
				checkout(t, dir, rev)
				pats := patterns(t, dir)
				args := append(append([]string{"-since", rev + "^"}, cached...), pats...)
				if records != "" {
					args = append(args, "--", "-short")
				}
				p := plan(t, dir, args...)
				d := plan(t, dir, append(slices.Clone(docsIgnore), args...)...)
				def = append(def, float64(len(p.Result.Selected))/float64(p.Result.Total))
				docs = append(docs, float64(len(d.Result.Selected))/float64(d.Result.Total))
				if p.Result.All {
					allDef++
				}
				if d.Result.All {
					allDocs++
				}
				if records != "" {
					runAll(t, dir, cached, pats)
				}
			}
			checkout(t, dir, c.Head)
			t.Logf("%s, %d first-parent commits, records of the parent %v: default %s, every package on %d; docs ignored %s, every package on %d", name, len(def), records != "", stats(def), allDef, stats(docs), allDocs)
		})
	}
}

func runAll(t *testing.T, dir string, cached, pats []string) {
	t.Helper()
	var errOut bytes.Buffer
	args := append(append(append([]string{"-all"}, cached...), pats...), "--", "-short")
	if code := app.Test(t.Context(), dir, args, io.Discard, &errOut); code > 1 {
		t.Fatalf("vxtest %v: exit %d\n%s", args, code, errOut.String())
	}
}

func stats(xs []float64) string {
	s := slices.Clone(xs)
	sort.Float64s(s)
	sum := 0.0
	for _, x := range s {
		sum += x
	}
	return fmt.Sprintf("mean %.3f median %.3f p90 %.3f", sum/float64(len(s)), s[len(s)/2], s[len(s)*9/10])
}
