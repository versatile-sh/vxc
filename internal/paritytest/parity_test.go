//go:build parity

package paritytest

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile-lint/core/doccomment"
	"github.com/versatile-sh/go-versatile-lint/port"
	"github.com/versatile-sh/go-versatile-lint/service"
	"github.com/versatile-sh/go-versatile-lint/source"
)

func TestDoccommentMatchesVlint(t *testing.T) {
	dir := os.Getenv("GVL_PARITY_DIR")
	if dir == "" {
		t.Fatal("set GVL_PARITY_DIR to a Go module checkout; the parity tag runs only against a real corpus")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("vlint", "-doccomment", "./...")
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	if _, ok := err.(*exec.ExitError); err != nil && !ok {
		t.Fatalf("vlint: %v", err)
	}
	theirs := normalize(t, dir, raw)
	files, err := source.Files(dir)
	if err != nil {
		t.Fatal(err)
	}
	res := service.Lint(files, service.Options{Rules: []port.SyntaxRule{doccomment.Rule{}}, Load: source.Load})
	var ours []string
	for _, f := range res.Findings {
		ours = append(ours, relLine(t, dir, f.String()))
	}
	slices.Sort(ours)
	if len(theirs) == 0 {
		t.Fatalf("vlint reported nothing; output:\n%s", raw)
	}
	if !slices.Equal(ours, theirs) {
		t.Fatalf("parity broken: ours=%d vlint=%d\nonly ours: %v\nonly vlint: %v", len(ours), len(theirs), minus(ours, theirs), minus(theirs, ours))
	}
	t.Logf("parity: %d findings, identical", len(ours))
}

func normalize(t *testing.T, dir string, raw []byte) []string {
	var out []string
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		line := sc.Text()
		if !strings.Contains(line, ".go:") {
			continue
		}
		out = append(out, relLine(t, dir, line))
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
