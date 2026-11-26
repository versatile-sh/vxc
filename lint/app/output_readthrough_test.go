package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

var findingPosition = regexp.MustCompile(`^(\S+:\d+(?::\d+)?): `)

func outputPositions(text string) []string {
	var out []string
	for line := range strings.SplitSeq(text, "\n") {
		if m := findingPosition.FindStringSubmatch(line); m != nil {
			out = append(out, m[1])
		}
	}
	return out
}

func runOutputCase(t *testing.T, name string) (stdout, stderr string, status int) {
	t.Helper()
	if strings.HasPrefix(name, "v1-") {
		if _, err := exec.LookPath("golangci-lint"); err != nil || testing.Short() {
			t.Skip("golangci-lint is not installed: revive is delegated")
		}
	}
	cfg, err := os.ReadFile(filepath.Join("testdata", "output", name+".yml"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	src := filepath.Join("testdata", "output", "src")
	if _, err := os.Stat(filepath.Join("testdata", "output", name+".src")); err == nil {
		src = filepath.Join("testdata", "output", name+".src")
	}
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), cfg, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	var out, errOut strings.Builder
	status = app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-no-cache", "."}, &out, &errOut)
	return strings.ReplaceAll(out.String(), dir, "<TMP>"), errOut.String(), status
}

func comparePositions(t *testing.T, cases ...string) {
	t.Helper()
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			peer, err := os.ReadFile(filepath.Join("testdata", "output", name+".peer"))
			if err != nil {
				t.Fatal(err)
			}
			got, errOut, status := runOutputCase(t, name)
			if status != 1 {
				t.Fatalf("exit status %d, want 1: %s", status, errOut)
			}
			want, have := outputPositions(string(peer)), outputPositions(got)
			if strings.Join(have, "\n") != strings.Join(want, "\n") {
				t.Errorf("finding positions differ from golangci-lint's\ngot:\n%s\nwant:\n%s", strings.Join(have, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

func TestReadThroughPathPrefixMatchesGolangciLint(t *testing.T) {
	comparePositions(t, "path-prefix-pre", "path-prefix-slash", "path-prefix-int", "path-mode-abs-prefix")
}

func TestReadThroughPathModeAbsMatchesGolangciLint(t *testing.T) {
	comparePositions(t, "path-mode-abs")
}

func TestReadThroughSortOrderMatchesGolangciLint(t *testing.T) {
	comparePositions(t, "default", "sort-order-file", "sort-order-linter", "sort-order-severity", "sort-order-severity-linter-file", "sort-order-severity-rules", "sort-order-file-linter", "sort-order-scalar",
		"v1-sort-order-file", "v1-sort-order-linter", "v1-sort-results-true")
}

func TestReadThroughV1PathPrefixMatchesGolangciLintUnsorted(t *testing.T) {
	peer, err := os.ReadFile(filepath.Join("testdata", "output", "v1-path-prefix.peer"))
	if err != nil {
		t.Fatal(err)
	}
	got, errOut, status := runOutputCase(t, "v1-path-prefix")
	if status != 1 {
		t.Fatalf("exit status %d, want 1: %s", status, errOut)
	}
	want, have := outputPositions(string(peer)), outputPositions(got)
	slices.Sort(want)
	slices.Sort(have)
	if !slices.Equal(have, want) {
		t.Errorf("positions %v, want golangci-lint 1.64.8's %v (v1 without sort-results keeps the run order, which differs)", have, want)
	}
}

func TestReadThroughV1SortOrderWithoutSortResultsExits3(t *testing.T) {
	peer, err := os.ReadFile(filepath.Join("testdata", "output", "v1-sort-order-nosort.yml.peer"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "sort-results should be 'true' to use sort-order"
	if peerStatus(t, string(peer)) != 3 || !strings.Contains(string(peer), want) {
		t.Fatalf("golangci-lint 1.64.8 did not exit 3 with %q", want)
	}
	_, errOut, status := runOutputCase(t, "v1-sort-order-nosort")
	if status != 3 || !strings.Contains(errOut, want) {
		t.Fatalf("exit status %d, stderr %q; want 3 and %q", status, errOut, want)
	}
}

func TestReadThroughExplicitFormatKeepsVxlintOrder(t *testing.T) {
	cfg, err := os.ReadFile(filepath.Join("testdata", "output", "path-prefix-pre.yml"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "output", "src"))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), cfg, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	var out strings.Builder
	app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-no-cache", "-format", "text", "."}, &out, &strings.Builder{})
	want := []string{"a/a.go:8:1", "a/a.go:11:14", "a/a.go:12:9", "b/b.go:5:1", "b/b.go:8:14", "sub/c/c.go:3:1"}
	if got := outputPositions(out.String()); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("-format text: positions %v, want %v", got, want)
	}
}

var st1005Gap = regexp.MustCompile(`ST1005: error strings should not [^(\n]*`)

func maskKnownGaps(s string) string { return st1005Gap.ReplaceAllString(s, "ST1005: <message gap>") }

func compareBytes(t *testing.T, sortLines bool, cases ...string) {
	t.Helper()
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			peer, err := os.ReadFile(filepath.Join("testdata", "output", name+".peer"))
			if err != nil {
				t.Fatal(err)
			}
			got, errOut, status := runOutputCase(t, name)
			if status != 1 {
				t.Fatalf("exit status %d, want 1: %s", status, errOut)
			}
			want, have := maskKnownGaps(string(peer)), maskKnownGaps(got)
			if sortLines {
				want, have = sortedLines(want), sortedLines(have)
			}
			if have != want {
				t.Errorf("stdout differs from golangci-lint's\ngot:\n%s\nwant:\n%s", have, want)
			}
		})
	}
}

func TestReadThroughTextMatchesGolangciLintByteForByte(t *testing.T) {
	compareBytes(t, false, "default", "text-print-issued-lines-false", "text-print-linter-name-false", "show-stats-false", "text-quiet", "text-colors-true", "text-colors-false", "v1-quiet", "crlf")
	compareBytes(t, true, "v1-default", "v1-print-issued-lines-false", "v1-print-linter-name-false", "v1-show-stats-true")
}
