package optionparity

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/bench/conformance"
)

func TestEveryPointIsCoveredOrAllowlisted(t *testing.T) {
	inv, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cov, err := ReadCoverage("coverage.json")
	if err != nil {
		t.Fatal(err)
	}
	allow, err := ReadList("allowlist.txt")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, e := range allow {
		id := e.Linter + " " + e.Key
		if listed[id] {
			t.Errorf("allowlist.txt lists %s twice", id)
		}
		listed[id] = true
	}
	known := map[string]bool{}
	for _, l := range inv.Linters {
		for _, p := range l.Points {
			id := l.Name + " " + p.ID
			known[id] = true
			st, covered := cov[l.Name][p.ID]
			switch {
			case covered && listed[id]:
				t.Errorf("%s is covered by %s: delete its line from allowlist.txt", id, st.Scenario)
			case !covered && !listed[id]:
				t.Errorf("%s is neither covered nor allowlisted: add a fixture or a probe value and run the recorder (go test ./conformance/optionparity -run Record -record -linters %s)", id, l.Name)
			}
			if covered {
				if _, err := os.Stat(filepath.Join("scenarios", filepath.FromSlash(st.Scenario)+".txtar")); err != nil {
					t.Errorf("%s: %v", id, err)
				}
			}
		}
	}
	for _, e := range allow {
		if !known[e.Linter+" "+e.Key] {
			t.Errorf("allowlist.txt lists %s %s, which is not in inventory.json", e.Linter, e.Key)
		}
	}
	for linter, points := range cov {
		for id := range points {
			if !known[linter+" "+id] {
				t.Errorf("coverage.json lists %s %s, which is not in inventory.json", linter, id)
			}
		}
	}
}

func TestLiveRecordingsDifferWithoutTheirKey(t *testing.T) {
	cov, err := ReadCoverage("coverage.json")
	if err != nil {
		t.Fatal(err)
	}
	for linter, points := range cov {
		for id, st := range points {
			a, err := txtar.ParseFile(filepath.Join("scenarios", filepath.FromSlash(st.Scenario)+".txtar"))
			if err != nil {
				t.Errorf("%s %s: %v", linter, id, err)
				continue
			}
			want, _, err1 := decode(RecordedFile, a.Files)
			omitted, found, err2 := decode(BaseFile, a.Files)
			if err := errors.Join(err1, err2); err != nil || !found {
				t.Errorf("%s %s: %s has no %s member or a malformed one: %v", linter, id, st.Scenario, BaseFile, err)
				continue
			}
			if st.Status == Live && Same(want, omitted) {
				t.Errorf("%s %s: %s prints what golangci-lint prints with the key omitted, so vxlint ignoring the key passes it", linter, id, st.Scenario)
			}
		}
	}
}

func TestRecordingsMatchVxlint(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs vxlint and vxfmt on every recording")
	}
	inv, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	scenarios, err := conformance.Load("scenarios")
	if err != nil {
		t.Fatal(err)
	}
	failing, err := ReadList("known.txt")
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{}
	for _, e := range failing {
		expected[e.Linter+"/"+e.Key] = e.Reason
	}
	g := gate{vxlint: build(t, "./lint/cmd/vxlint"), vxfmt: build(t, "./fmt/cmd/vxfmt"), shim: shim(t), env: os.Environ()}
	results := make([]string, len(scenarios))
	crashes := make([]string, len(scenarios))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, s := range scenarios {
		linter, _, _ := strings.Cut(s.Name, "/")
		l, ok := inv.Find(linter)
		if !ok {
			results[i] = linter + " is not in inventory.json"
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			results[i], crashes[i] = g.replay(t, l, s)
		}()
	}
	wg.Wait()
	for i, s := range scenarios {
		reason, known := expected[s.Name]
		delete(expected, s.Name)
		switch {
		case crashes[i] != "":
			t.Errorf("%s: vxlint crashed, which known.txt never waives (%s)\n%s", s.Name, s.Summary, crashes[i])
		case results[i] != "" && !known:
			t.Errorf("%s: vxlint differs from golangci-lint (%s)\n%s", s.Name, s.Summary, results[i])
		case results[i] == "" && known:
			t.Errorf("%s now matches golangci-lint: delete its line from known.txt (%s)", s.Name, reason)
		}
	}
	for name := range expected {
		t.Errorf("known.txt lists %s, which is not a recording", name)
	}
}

type gate struct {
	vxlint, vxfmt, shim string
	env                 []string
}

func (g gate) replay(t *testing.T, l Linter, s *conformance.Scenario) (string, string) {
	t.Helper()
	var out, crashed []string
	for _, side := range []struct{ result, config string }{{RecordedFile, ""}, {BaseFile, BaseConfig}} {
		want, found, err := decode(side.result, s.Files)
		switch {
		case err != nil:
			return err.Error(), ""
		case !found:
			return "no " + side.result + " member", ""
		}
		got, delegated, err := g.run(t, l, s, side.config, want.Class() != conformance.Errored)
		if c := Crash(got); c != "" {
			crashed = append(crashed, side.result+": "+c)
		}
		var fe *fmtExitError
		if errors.As(err, &fe) {
			if c := Crash(fe.r); c != "" {
				crashed = append(crashed, side.result+": vxfmt: "+c)
			}
		}
		if err != nil {
			return side.result + ": " + err.Error(), strings.Join(crashed, "\n")
		}
		if delegated != "" {
			out = append(out, side.result+": vxlint started golangci-lint, so it did not run natively:\n"+delegated)
		}
		if !Same(want, got) {
			out = append(out, side.result+": "+Diff(want, got))
		}
	}
	return strings.Join(out, "\n"), strings.Join(crashed, "\n")
}

func (g gate) run(t *testing.T, l Linter, s *conformance.Scenario, config string, format bool) (Result, string, error) {
	t.Helper()
	dir := t.TempDir()
	if err := Materialise(dir, s.Files); err != nil {
		return Result{}, "", err
	}
	if config != "" {
		i := slices.IndexFunc(s.Files, func(f txtar.File) bool { return f.Name == config })
		if i < 0 {
			return Result{}, "", fmt.Errorf("no %s member", config)
		}
		if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), s.Files[i].Data, 0o600); err != nil {
			return Result{}, "", err
		}
	}
	log := filepath.Join(t.TempDir(), "golangci-lint.log")
	env := append(conformance.Env(g.env, s), "XDG_CACHE_HOME="+t.TempDir(), "PATH="+filepath.Dir(g.shim)+string(os.PathListSeparator)+os.Getenv("PATH"), "VXC_GATE_GOLANGCI_LOG="+log)
	o, err := runBin(dir, env, g.vxlint, append(slices.Clone(s.Args), ".")...)
	if err != nil {
		return o, "", err
	}
	if l.Section == "formatters" && format {
		for _, f := range Formatted(s.Files) {
			r, err := runBin(dir, env, g.vxfmt, "-no-cache", f.Name)
			if err != nil {
				return o, "", err
			}
			if r.Exit != 0 {
				return o, "", &fmtExitError{file: f.Name, r: r}
			}
			if r.Stdout != string(f.Data) {
				if o.Fmt == nil {
					o.Fmt = map[string]string{}
				}
				o.Fmt[f.Name] = r.Stdout
			}
		}
	}
	started, err := os.ReadFile(log)
	if err != nil && !os.IsNotExist(err) {
		return o, "", err
	}
	return o, string(started), nil
}

type fmtExitError struct {
	file string
	r    Result
}

func (e *fmtExitError) Error() string {
	return fmt.Sprintf("vxfmt exited %d on %s: %s", e.r.Exit, e.file, e.r.Stderr)
}

func runBin(dir string, env []string, bin string, args ...string) (Result, error) {
	cmd := exec.CommandContext(context.Background(), bin, args...)
	cmd.Dir, cmd.Env = dir, env
	return capture(cmd)
}

func build(t *testing.T, pkg string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), filepath.Base(pkg))
	cmd := exec.Command("go", "build", "-o", bin, pkg)
	cmd.Dir = filepath.Join("..", "..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v: %s", pkg, err, out)
	}
	return bin
}

func shim(t *testing.T) string {
	t.Helper()
	real, err := exec.LookPath("golangci-lint")
	if err != nil {
		real = "/nonexistent/golangci-lint"
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "golangci-lint")
	script := "#!/bin/sh\nprintf 'golangci-lint %s\\n' \"$*\" >> \"$VXC_GATE_GOLANGCI_LOG\"\nexec " + strconv.Quote(real) + " \"$@\"\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}
