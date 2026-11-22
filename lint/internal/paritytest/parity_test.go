//go:build parity

package paritytest

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/service"
)

func TestSyntaxRulesMatchVlint(t *testing.T) {
	for _, r := range rules.Default() {
		if _, ported := golangciLinter[r.Name()]; ported {
			continue
		}
		t.Run(r.Name(), func(t *testing.T) {
			dir := corpusDir(t)
			cmd := exec.CommandContext(t.Context(), "vlint", vlintFlag(r.Name()), "./...")
			cmd.Dir = dir
			raw, err := cmd.CombinedOutput()
			parity(t, dir, r, "vlint", exitCode(t, "vlint", 3, err), normalize(t, dir, raw))
		})
	}
}

func corpusDir(t *testing.T) string {
	dir := os.Getenv("VX_PARITY_DIR")
	if dir == "" {
		t.Fatal("set VX_PARITY_DIR to a Go module checkout; the parity tag runs only against a real corpus")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// exitCode returns the reference tool's exit status and fails the test when it did not run to a verdict: 0 is clean, findings is the code the tool uses for findings (vlint 3, golangci-lint 1).
func exitCode(t *testing.T, tool string, findings int, err error) int {
	t.Helper()
	if err == nil {
		return 0
	}
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() != findings {
		t.Fatalf("%s did not finish: %v", tool, err)
	}
	return findings
}

var (
	findingLine = regexp.MustCompile(`^\S+\.go:\d+:\d+: `)
	errorLine   = regexp.MustCompile(`(?i)level=error|could not import|typecheck|type-check|load(ing)? (error|package)|: error:|^error|panic|failed to`)
)

// failOnErrors fails the test on a line that is no finding but reports an error of the reference tool itself.
func failOnErrors(t *testing.T, tool string, raw []byte) {
	t.Helper()
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		if line := sc.Text(); !findingLine.MatchString(line) && errorLine.MatchString(line) {
			t.Fatalf("%s reported an error instead of a verdict: %s", tool, line)
		}
	}
}

func parity(t *testing.T, dir string, rule port.SyntaxRule, tool string, exit int, theirs []string) {
	files, err := golang.Files(dir)
	if err != nil {
		t.Fatal(err)
	}
	mod, err := golang.ModulePath(dir)
	if err != nil {
		t.Fatal(err)
	}
	res := service.Lint(files, service.Options{Rules: []port.SyntaxRule{rule}, Load: golang.Load, Module: golang.Module{Root: dir, Path: mod}})
	if len(res.Errors) > 0 {
		t.Fatalf("vxlint failed to load %d files, first: %v", len(res.Errors), res.Errors[0])
	}
	var ours []string
	for _, f := range res.Findings {
		ours = append(ours, relLine(t, dir, f.String()))
	}
	slices.Sort(ours)
	if len(theirs) == 0 && len(ours) == 0 {
		if exit != 0 {
			t.Fatalf("%s exited %d without a finding vxlint could compare", tool, exit)
		}
		t.Logf("%s: zero on this corpus: vxlint=0 %s=0 (%s exited 0, no error lines)", rule.Name(), tool, tool)
		return
	}
	if !slices.Equal(ours, theirs) {
		t.Fatalf("parity broken: ours=%d %s=%d\nonly ours: %v\nonly %s: %v", len(ours), tool, len(theirs), minus(ours, theirs), tool, minus(theirs, ours))
	}
	t.Logf("%s parity: vxlint=%d %s=%d, identical", rule.Name(), len(ours), tool, len(theirs))
}

func normalize(t *testing.T, dir string, raw []byte) []string {
	failOnErrors(t, "vlint", raw)
	var out []string
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		line := sc.Text()
		if !strings.Contains(line, ".go:") {
			continue
		}
		out = append(out, relLine(t, dir, strings.TrimRight(line, " \t")))
	}
	slices.Sort(out)
	return out
}

func relLine(t *testing.T, dir, line string) string {
	file, rest, _ := strings.Cut(line, ":")
	if filepath.IsAbs(file) {
		r, err := filepath.Rel(dir, file)
		if err != nil {
			t.Fatal(err)
		}
		file = r
	}
	return filepath.Clean(file) + ":" + rest
}

func minus(a, b []string) []string {
	var out []string
	for _, x := range a {
		if _, found := slices.BinarySearch(b, x); !found {
			out = append(out, x)
		}
		if len(out) == 10 {
			break
		}
	}
	return out
}
