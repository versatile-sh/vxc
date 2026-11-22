//go:build parity

package paritytest

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
	"github.com/versatile-sh/vxc/lint/migrate"
)

func TestMigratedConfigMatchesGolangciLint(t *testing.T) {
	dir := t.TempDir()
	err := filepath.WalkDir("testdata/migrate", func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel, _ := filepath.Rel("testdata/migrate", p)
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if rel == "golangci.yml" {
			rel = ".golangci.yml"
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o700); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, rel), b, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	var sink bytes.Buffer
	if err := migrate.Run([]string{"-write", dir}, &sink, &sink); err != nil {
		t.Fatalf("%v\n%s", err, sink.String())
	}
	cmd := exec.CommandContext(t.Context(), "golangci-lint", "run", "--allow-parallel-runners", "--max-issues-per-linter=0", "--max-same-issues=0",
		"--output.text.path", "stdout", "--output.text.print-issued-lines=false", "--output.text.colors=false", "--path-mode", "abs", "./...")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	exitCode(t, "golangci-lint", 1, cmd.Run())
	failOnErrors(t, "golangci-lint", stderr.Bytes())
	var theirs []string
	for _, l := range normalize(t, dir, stdout.Bytes()) {
		theirs = append(theirs, trimLinter(l))
	}
	var out, errOut bytes.Buffer
	if err := (app.Tool{Host: typedhost.Host{}}).Lint([]string{"-format", "text", dir}, &out, &errOut); err != nil && err != app.ErrFindings {
		t.Fatalf("%v\n%s", err, errOut.String())
	}
	ours := normalize(t, dir, out.Bytes())
	slices.Sort(theirs)
	if !slices.Equal(ours, theirs) {
		t.Fatalf("migrated config differs from golangci-lint\nonly ours: %v\nonly golangci-lint: %v", minus(ours, theirs), minus(theirs, ours))
	}
	if len(ours) == 0 {
		t.Fatal("the fixture produced no finding, so the comparison proves nothing")
	}
	t.Logf("round trip: vxlint=%d golangci-lint=%d, identical", len(ours), len(theirs))
}

var linterSuffix = regexp.MustCompile(` \((gochecknoinits|forbidigo|depguard)\)$`)

func trimLinter(line string) string { return linterSuffix.ReplaceAllString(line, "") }
