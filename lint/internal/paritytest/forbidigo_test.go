//go:build parity

package paritytest

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/rules/forbidcall"
)

var forbidigoLine = regexp.MustCompile(`^(.*) at (\S+\.go:\d+:\d+)$`)

func TestForbidCallMatchesForbidigoCLI(t *testing.T) {
	dir := corpusDir(t)
	rule, err := forbidcall.Rule{}.Configure(forbidcall.Options{ExcludeDirs: []string{}, ExcludeFiles: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "forbidigo", "-set_exit_status", "-tests=true", "-analyze_types",
		"{p: '^fmt\\.Print.*$', msg: write through an injected writer or logger}",
		"{p: '^context\\.(Background|TODO)$', msg: inherit the caller context}", "--", "./...")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	exit := exitCode(t, "forbidigo", 1, cmd.Run())
	var lines []string
	generated := map[string]bool{}
	dropped := 0
	for _, line := range strings.Split(stderr.String()+stdout.String(), "\n") {
		if line == "" {
			continue
		}
		m := forbidigoLine.FindStringSubmatch(line)
		if m == nil {
			t.Fatalf("forbidigo printed a line that is no finding: %s", line)
		}
		file, _, _ := strings.Cut(m[2], ":")
		gen, ok := generated[file]
		if !ok {
			gen = isGenerated(t, file)
			generated[file] = gen
		}
		if gen {
			dropped++
			continue
		}
		if l := m[2] + ": " + m[1]; !slices.Contains(lines, l) {
			lines = append(lines, l)
		}
	}
	t.Logf("forbidigo findings in generated files, removed before the comparison: %d", dropped)
	parity(t, dir, rule, "forbidigo", exit, normalize(t, dir, []byte(strings.Join(lines, "\n"))))
}

func isGenerated(t *testing.T, path string) bool {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Clean(path), nil, parser.ParseComments|parser.PackageClauseOnly)
	if err != nil {
		t.Fatal(err)
	}
	return ast.IsGenerated(f)
}
