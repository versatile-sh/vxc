package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

var linterSuffix = regexp.MustCompile(` \([a-z]+\)$`)

func issueLines(text, dir string) []string {
	var out []string
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimPrefix(strings.TrimPrefix(line, dir), string(filepath.Separator))
		if strings.Contains(line, ".go:") {
			out = append(out, linterSuffix.ReplaceAllString(line, ""))
		}
	}
	slices.Sort(out)
	return out
}

// TestGeneratedModesMatchGolangciLint runs vxlint on testdata/generated read through each golangci-<mode>.yml and
// compares it with golangci-lint 2.15.0's output recorded beside it (run --output.text.print-issued-lines=false ./...).
func TestGeneratedModesMatchGolangciLint(t *testing.T) {
	everything := func(string) bool { return true }
	notNolintlint := func(line string) bool { return !strings.Contains(line, "nolint") }
	for mode, keep := range map[string]func(string) bool{"unset": everything, "unset-default-issues": everything, "strict": everything, "lax": everything, "foo": everything, "disable": notNolintlint} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n"}
			srcs, _ := filepath.Glob(filepath.Join("testdata", "generated", "src", "*.go"))
			for _, p := range append(srcs, filepath.Join("testdata", "generated", "golangci-"+mode+".yml")) {
				b, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				name := filepath.Base(p)
				if strings.HasSuffix(name, ".yml") {
					name = ".golangci.yml"
				}
				files[name] = string(b)
			}
			vxlinttest.Write(t, dir, files)
			var out, errOut bytes.Buffer
			if err := (app.Tool{Host: typedhost.Host{}}).Lint([]string{"-format", "text", "-no-cache", "-delegate=false", dir}, &out, &errOut); vxlinttest.Failed(err) {
				t.Fatalf("%v: %s", err, errOut.String())
			}
			recorded, err := os.ReadFile(filepath.Join("testdata", "generated", "golangci-"+mode+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			got, want := slices.DeleteFunc(issueLines(out.String(), dir), func(l string) bool { return !keep(l) }), slices.DeleteFunc(issueLines(string(recorded), ""), func(l string) bool { return !keep(l) })
			if !slices.Equal(got, want) {
				t.Errorf("vxlint:\n%s\ngolangci-lint 2.15.0:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

// TestARunWithFindingsOnlyInGeneratedFilesPasses pins golangci-lint 2.15.0's "0 issues", exit 0, on those files alone.
func TestARunWithFindingsOnlyInGeneratedFilesPasses(t *testing.T) {
	for mode, names := range map[string][]string{"unset": {"g.go", "n.go"}, "lax": {"g.go", "l.go", "n.go"}} {
		dir := t.TempDir()
		files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n"}
		for _, n := range append(names, "golangci-"+mode+".yml") {
			b, err := os.ReadFile(filepath.Join("testdata", "generated", "src", n))
			if strings.HasSuffix(n, ".yml") {
				b, err = os.ReadFile(filepath.Join("testdata", "generated", n))
				n = ".golangci.yml"
			}
			if err != nil {
				t.Fatal(err)
			}
			files[n] = string(b)
		}
		vxlinttest.Write(t, dir, files)
		var out, errOut bytes.Buffer
		if err := (app.Tool{Host: typedhost.Host{}}).Lint([]string{"-format", "text", "-no-cache", "-delegate=false", dir}, &out, &errOut); err != nil || out.Len() > 0 {
			t.Errorf("%s: err %v, output %q, want exit 0 and no finding", mode, err, out.String())
		}
	}
}
