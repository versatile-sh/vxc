package hostedgoldens_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

const nolintSpecRoot = "../../rules/nolintdirective/testdata/spec"

var nolintGoldenLine = regexp.MustCompile(`^(\S+\.go):(\d+):(\d+): (.+) \(([a-z0-9]+)\)$`)

var nolintDivergences = map[string]string{
	"syntax-error": "#586: a package that does not compile ends the run with the typecheck finding only, in golangci-lint's wording",
	"type-error":   "#586: a package that does not compile ends the run with the typecheck finding only, in golangci-lint's wording",
}

func nolintMaterialise(t *testing.T, caseDir string) string {
	t.Helper()
	out := t.TempDir()
	err := filepath.WalkDir(caseDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(caseDir, p)
		if err != nil || strings.HasSuffix(rel, ".golden") {
			return err
		}
		data, err := os.ReadFile(filepath.Clean(p))
		if err != nil {
			return err
		}
		target := filepath.Join(out, strings.TrimSuffix(rel, ".txt"))
		if !strings.HasSuffix(rel, ".go.txt") {
			target = filepath.Join(out, rel)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func nolintGoldenFindings(golden string) []string {
	var out []string
	for line := range strings.SplitSeq(golden, "\n") {
		if m := nolintGoldenLine.FindStringSubmatch(line); m != nil {
			out = append(out, fmt.Sprintf("%s:%s:%s: %s (%s)", m[1], m[2], m[3], strings.TrimSpace(m[4]), m[5]))
		}
	}
	slices.Sort(out)
	return out
}

func nolintRun(t *testing.T, tree, exe string) (findings []string, exit int, stderr string) {
	t.Helper()
	t.Chdir(tree)
	var out, errOut bytes.Buffer
	exit = app.Tool{}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-workers", "2", "-typed-executable", exe, "-format", "json", "."}, &out, &errOut)
	var found []struct {
		File    string `json:"file"`
		Line    int    `json:"line"`
		Col     int    `json:"col"`
		Rule    string `json:"rule"`
		Message string `json:"message"`
	}
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("vxlint json: %v\n%s", err, out.String())
		}
	}
	for _, f := range found {
		linter := strings.TrimPrefix(f.Rule, "nolint-unused")
		if linter == "" {
			linter = "nolintlint"
		}
		findings = append(findings, fmt.Sprintf("%s:%d:%d: %s (%s)", filepath.ToSlash(f.File), f.Line, f.Col, strings.TrimSpace(f.Message), linter))
	}
	slices.Sort(findings)
	return findings, exit, errOut.String()
}

func TestNolintDirectiveGoldens(t *testing.T) {
	entries, err := os.ReadDir(nolintSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(nolintSpecRoot)
	if err != nil {
		t.Fatal(err)
	}
	exe := nolintTypedExe(t)
	cases, matched := 0, 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		cases++
		t.Run(name, func(t *testing.T) {
			golden, err := os.ReadFile(filepath.Join(abs, name, "stdout.golden"))
			if err != nil {
				t.Fatal(err)
			}
			exitText, err := os.ReadFile(filepath.Join(abs, name, "exit.golden"))
			if err != nil {
				t.Fatal(err)
			}
			wantExit, err := strconv.Atoi(strings.TrimSpace(string(exitText)))
			if err != nil {
				t.Fatal(err)
			}
			got, exit, stderr := nolintRun(t, nolintMaterialise(t, filepath.Join(abs, name)), exe)
			want := nolintGoldenFindings(string(golden))
			same := exit == wantExit && slices.Equal(got, want)
			why, listed := nolintDivergences[name]
			switch {
			case same && listed:
				t.Fatalf("listed as a divergence (%s) but now matches: drop it from the list", why)
			case same:
				matched++
			case listed:
				t.Logf("divergence: %s", why)
			default:
				t.Fatalf("exit %d, want %d\n--- got\n%s\n--- want\n%s\n--- stderr\n%s", exit, wantExit, strings.Join(got, "\n"), strings.Join(want, "\n"), stderr)
			}
		})
	}
	if cases < 60 {
		t.Fatalf("%d spec cases, want at least 60", cases)
	}
	t.Logf("%d of %d cases match, %d listed divergences", matched, cases, len(nolintDivergences))
}

func nolintTypedExe(t *testing.T) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "vxlint-typed")
	if b, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, "github.com/versatile-sh/vxc/lint/cmd/vxlint-typed").CombinedOutput(); err != nil {
		t.Fatalf("build vxlint-typed: %v: %s", err, b)
	}
	return exe
}
