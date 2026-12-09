package app_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
	"github.com/versatile-sh/vxc/lint/migrate"
)

// TestAMigratedConfigKeepsTheGeneratedModeOfGolangciLint migrates each testdata/generated/golangci-<mode>.yml to a
// .vxlint.yml, removes the golangci-lint config, and compares the run with golangci-lint 2.15.0's output recorded beside it.
func TestAMigratedConfigKeepsTheGeneratedModeOfGolangciLint(t *testing.T) {
	everything := func(string) bool { return true }
	for mode, keep := range map[string]func(string) bool{"unset": everything, "strict": everything, "lax": everything, "foo": everything, "disable": everything} {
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
			res, err := migrate.Migrate(dir, dir)
			if err != nil {
				t.Fatal(err)
			}
			vxlinttest.Write(t, dir, map[string]string{".vxlint.yml": res.Config})
			if err := os.Remove(filepath.Join(dir, ".golangci.yml")); err != nil {
				t.Fatal(err)
			}
			var out, errOut bytes.Buffer
			if err := (app.Tool{Host: typedhost.Host{}}).Lint([]string{"-format", "text", "-no-cache", dir}, &out, &errOut); vxlinttest.Failed(err) {
				t.Fatalf("%v: %s", err, errOut.String())
			}
			recorded, err := os.ReadFile(filepath.Join("testdata", "generated", "golangci-"+mode+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			got, want := slices.DeleteFunc(issueLines(out.String(), dir), func(l string) bool { return !keep(l) }), slices.DeleteFunc(issueLines(string(recorded), ""), func(l string) bool { return !keep(l) })
			if !slices.Equal(got, want) {
				t.Errorf("vxlint with the migrated config:\n%s\ngolangci-lint 2.15.0:\n%s\nconfig:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"), res.Config)
			}
		})
	}
}

func TestTheNewCodeKeysOfAConfigFilterTheRun(t *testing.T) {
	dir := module(t)
	vxlinttest.Write(t, dir, map[string]string{
		"change.patch": "--- a/m.go\n+++ b/m.go\n@@ -6,0 +7,1 @@\n+func Missing() {}\n",
		".vxlint.yml":  "new-from-patch: change.patch\n",
	})
	t.Chdir(dir)
	var out bytes.Buffer
	err := app.Lint([]string{"."}, &out, &bytes.Buffer{})
	if !errors.Is(err, app.ErrFindings) || !strings.Contains(out.String(), "m.go:7:6") || strings.Contains(out.String(), "use.go") {
		t.Fatalf("new-from-patch in the config: err=%v out=%q", err, out.String())
	}
	vxlinttest.Write(t, dir, map[string]string{"other.patch": "--- a/m.go\n+++ b/m.go\n@@ -1,0 +2,1 @@\n+package m\n"})
	out.Reset()
	if err := app.Lint([]string{"-new-from-patch", "other.patch", "."}, &out, &bytes.Buffer{}); err != nil || out.Len() > 0 {
		t.Fatalf("a -new flag must replace the config's filter: err=%v out=%q", err, out.String())
	}
	vxlinttest.Write(t, dir, map[string]string{".vxlint.yml": "new-from-patch: other.patch\nwhole-files: true\n"})
	out.Reset()
	if err := app.Lint([]string{"."}, &out, &bytes.Buffer{}); !errors.Is(err, app.ErrFindings) || !strings.Contains(out.String(), "m.go:7:6") {
		t.Fatalf("whole-files in the config: err=%v out=%q", err, out.String())
	}
}

func TestAMigratedV1DepguardWithoutSettingsDeniesWhatGolangciLintDenies(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/dg\n\ngo 1.24\n",
		"sub/s.go":      "// Package sub is sub.\npackage sub\n\n// X is x.\nconst X = 1\n",
		"a.go":          "// Package dg is dg.\npackage dg\n\nimport (\n\t\"fmt\"\n\n\t\"example.com/dg/sub\"\n)\n\n// F is f.\nfunc F() { fmt.Println(sub.X) }\n",
		".golangci.yml": "linters:\n  disable-all: true\n  enable: [depguard]\n",
	})
	res, err := migrate.Migrate(dir, dir)
	if err != nil {
		t.Fatal(err)
	}
	vxlinttest.Write(t, dir, map[string]string{".vxlint.yml": res.Config})
	if err := os.Remove(filepath.Join(dir, ".golangci.yml")); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	err = app.Lint([]string{"-format", "text", "-no-cache", dir}, &out, &errOut)
	want := "a.go:7:2: import 'example.com/dg/sub' is not allowed from list 'Main'"
	if !errors.Is(err, app.ErrFindings) || !strings.Contains(out.String(), want) || strings.Contains(out.String(), "\"fmt\"") {
		t.Fatalf("golangci-lint 2.15.0 on the migrated config prints %q; vxlint: err %v\n%s%s", want, err, out.String(), errOut.String())
	}
}
