package app_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func readThroughReports(t *testing.T, name string, args ...string) string {
	t.Helper()
	cfg, err := os.ReadFile(filepath.Join("testdata", "readthrough", name+".yml"))
	if err != nil {
		t.Fatal(err)
	}
	wd := ""
	for line := range strings.SplitSeq(string(cfg), "\n") {
		if v, ok := strings.CutPrefix(line, "# run from: "); ok {
			wd = v
		}
	}
	return reportsOf(t, filepath.Join("testdata", "readthrough", "src"), cfg, wd, args...)
}

func reportsOf(t *testing.T, src string, cfg []byte, wd string, args ...string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o750); err != nil {
		t.Fatal(err)
	}
	if cfg != nil {
		if err := os.WriteFile(filepath.Join(root, ".golangci.yml"), cfg, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(filepath.Join(root, wd))
	var out, errOut strings.Builder
	status := app.Tool{Host: typedhost.Host{}}.Main("vxlint", append(append([]string{"-no-cache"}, args...), "."), &out, &errOut)
	var b strings.Builder
	fmt.Fprintf(&b, "-- exit --\n%d\n-- stdout --\n%s", status, out.String())
	var reports []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Base(filepath.Dir(path)) == "reports" {
			rel, _ := filepath.Rel(root, path)
			reports = append(reports, filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(reports)
	for _, r := range reports {
		data, err := os.ReadFile(filepath.Join(root, r))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "-- %s --\n%s\n", r, data)
	}
	if status != 1 {
		t.Logf("stderr: %s", errOut.String())
	}
	return strings.ReplaceAll(b.String(), root, "<ROOT>")
}

var rootFingerprint = regexp.MustCompile(`"fingerprint":"[0-9A-F]+"`)

func compareReports(t *testing.T, prefix string) {
	t.Helper()
	cases, err := filepath.Glob(filepath.Join("testdata", "readthrough", prefix+"*.yml"))
	if err != nil || len(cases) == 0 {
		t.Fatalf("no %s cases: %v", prefix, err)
	}
	for _, c := range cases {
		name := strings.TrimSuffix(filepath.Base(c), ".yml")
		t.Run(name, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", "readthrough", name+".peer"))
			if err != nil {
				t.Fatal(err)
			}
			got, wantText := readThroughReports(t, name), string(want)
			if strings.Contains(name, "-abs-") {
				got, wantText = rootFingerprint.ReplaceAllString(got, "<FINGERPRINT>"), rootFingerprint.ReplaceAllString(wantText, "<FINGERPRINT>")
			}
			if got != wantText {
				t.Errorf("stdout and reports differ from golangci-lint 2.15.0's\ngot:\n%s\nwant:\n%s", got, wantText)
			}
		})
	}
}

func TestReadThroughRelativePathModesMatchGolangciLint(t *testing.T) {
	compareReports(t, "paths-")
}

func TestReadThroughSeverityMatchesGolangciLint(t *testing.T) {
	compareReports(t, "severity-")
}

func TestReadThroughExplicitFormatStillWritesConfiguredReports(t *testing.T) {
	for _, name := range []string{"paths-wd-prefix-svc-pkg", "severity-path"} {
		t.Run(name, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", "readthrough", name+".peer"))
			if err != nil {
				t.Fatal(err)
			}
			got := readThroughReports(t, name, "-format", "github")
			gotStdout, gotReports := splitStdout(got)
			_, wantReports := splitStdout(string(want))
			if gotReports != wantReports {
				t.Errorf("-format github: reports differ from golangci-lint 2.15.0's\ngot:\n%s\nwant:\n%s", gotReports, wantReports)
			}
			if !strings.Contains(gotStdout, " file=") || strings.Contains(gotStdout, "(gochecknoinits)") {
				t.Errorf("-format github: stdout is not the annotations alone:\n%s", gotStdout)
			}
		})
	}
}

func splitStdout(peer string) (stdout, reports string) {
	lines := strings.SplitAfter(peer, "\n")
	for i, l := range lines {
		if i > 2 && strings.HasPrefix(l, "-- ") && strings.HasSuffix(l, " --\n") {
			return strings.Join(lines[:i], ""), strings.Join(lines[i:], "")
		}
	}
	return peer, ""
}
