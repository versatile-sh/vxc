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

var presetLinter = regexp.MustCompile(` \([a-z]+\)$`)

func presetLines(text, dir string) []string {
	var out []string
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimPrefix(strings.TrimPrefix(line, dir), string(filepath.Separator))
		if strings.Contains(line, ".go:") {
			out = append(out, presetLinter.ReplaceAllString(line, ""))
		}
	}
	slices.Sort(out)
	return out
}

// TestExclusionPresetsMatchGolangciLint runs vxlint on testdata/presets read through each golangci-<preset>.yml and
// compares it with golangci-lint 2.15.0's output recorded beside it (run --output.text.print-issued-lines=false ./...).
func TestExclusionPresetsMatchGolangciLint(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "presets", "src", "a.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, preset := range []string{"none", "std", "legacy", "comments", "all"} {
		t.Run(preset, func(t *testing.T) {
			cfg, err := os.ReadFile(filepath.Join("testdata", "presets", "golangci-"+preset+".yml"))
			if err != nil {
				t.Fatal(err)
			}
			recorded, err := os.ReadFile(filepath.Join("testdata", "presets", "golangci-"+preset+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			vxlinttest.Write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n", "a.go": string(src), ".golangci.yml": string(cfg)})
			var out, errOut bytes.Buffer
			if err := (app.Tool{Host: typedhost.Host{}}).Lint([]string{"-format", "text", "-no-cache", "-delegate=false", dir}, &out, &errOut); vxlinttest.Failed(err) {
				t.Fatalf("%v: %s", err, errOut.String())
			}
			if got, want := presetLines(out.String(), dir), presetLines(string(recorded), ""); !slices.Equal(got, want) {
				t.Errorf("vxlint:\n%s\ngolangci-lint 2.15.0:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

func TestAnUnknownExclusionPresetIsAConfigError(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n", "a.go": "package m\n", ".golangci.yml": "version: \"2\"\nlinters:\n  exclusions:\n    presets: [nope]\n"})
	_, errOut, err := lintIn(dir, "-no-cache", "-delegate=false")
	if !vxlinttest.Failed(err) || !strings.Contains(errOut+err.Error(), "invalid preset: nope") {
		t.Fatalf("err %v, stderr %q, want the config error golangci-lint gives", err, errOut)
	}
}
