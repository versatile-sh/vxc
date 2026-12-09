package app_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

const nolintSource = "package m\n\nfunc init() {} //nolint:gochecknoinits\n\nfunc a() {} //nolint\n\nfunc b() {} //nolint:gochecknoinits // why\n\nfunc c() {} //nolint:gosec\n\nfunc d() {} //nolint:all,gochecknoinits\n"

func TestNolintlintOptionsReadThrough(t *testing.T) {
	head := "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits, nolintlint]\n  settings:\n    nolintlint:\n"
	cases := []struct {
		name, settings string
		want, absent   []string
	}{
		{"no options judges nothing but unused", "      allow-unused: false\n", nil, []string{"should provide explanation", "should mention specific"}},
		{"require-specific", "      allow-unused: true\n      require-specific: true\n",
			[]string{"m.go:5:13: directive `//nolint` should mention specific linter such as `//nolint:my-linter`", "m.go:11:13: directive `//nolint:all,gochecknoinits` should mention specific linter"},
			[]string{"should provide explanation", "is unused"}},
		{"require-explanation", "      allow-unused: true\n      require-explanation: true\n",
			[]string{"m.go:3:16: directive `//nolint:gochecknoinits` should provide explanation such as `//nolint:gochecknoinits // this is why`", "m.go:5:13: directive `//nolint` should provide explanation such as `//nolint // this is why`"},
			[]string{"m.go:7:", "should mention specific"}},
		{"allow-no-explanation", "      allow-unused: true\n      require-explanation: true\n      allow-no-explanation: [gochecknoinits]\n",
			[]string{"m.go:5:13: directive `//nolint` should provide explanation", "m.go:9:13: directive `//nolint:gosec` should provide explanation"},
			[]string{"m.go:3:", "m.go:7:", "m.go:11:13: directive `//nolint:all,gochecknoinits` should mention"}},
		{"allow-no-explanation as one string", "      allow-unused: true\n      require-explanation: true\n      allow-no-explanation: gochecknoinits\n",
			[]string{"m.go:5:13:"}, []string{"m.go:3:"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := module(t)
			vxlinttest.Write(t, dir, map[string]string{".golangci.yml": head + c.settings, "m.go": nolintSource})
			out, errOut, err := lintIn(dir, "-delegate=false")
			if vxlinttest.Failed(err) {
				t.Fatalf("%v: %s", err, errOut)
			}
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("stdout lacks %q:\n%s", w, out)
				}
			}
			for _, a := range c.absent {
				if strings.Contains(out, a) {
					t.Errorf("stdout has %q:\n%s", a, out)
				}
			}
		})
	}
}

const typedHead = "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck, gochecknoinits, nolintlint]\n  settings:\n    nolintlint:\n      require-specific: true\n      require-explanation: true\nissues:\n  uniq-by-line: false\n  max-same-issues: 0\n"

const typedSource = "package m\n\nimport \"os\"\n\nfunc init() { os.Remove(\"x\") } //nolint:errcheck,gochecknoinits\n\nfunc a() {} //nolint\n"

func TestNolintlintStyleOncePerFinding(t *testing.T) {
	dir := module(t)
	vxlinttest.Write(t, dir, map[string]string{".golangci.yml": typedHead, "m.go": typedSource, "use.go": "package m\n"})
	exe := filepath.Join(t.TempDir(), "vxlint-typed")
	if b, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, "github.com/versatile-sh/vxc/lint/cmd/vxlint-typed").CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, b)
	}
	out, errOut, err := lintIn(dir, "-delegate=false", "-uniq-by-line=false", "-typed-executable", exe)
	if vxlinttest.Failed(err) {
		t.Fatalf("%v: %s", err, errOut)
	}
	if n := strings.Count(out, "directive `"); n != 4 {
		t.Errorf("style findings = %d, want 4 (one each):\n%s", n, out)
	}
}

func TestNolintlintStyleWithOnlyTypedLinters(t *testing.T) {
	dir := module(t)
	cfg := strings.Replace(typedHead, "[errcheck, gochecknoinits, nolintlint]", "[errcheck, nolintlint]", 1)
	src := "package m\n\nimport \"os\"\n\nfunc a() { os.Remove(\"x\") } //nolint:errcheck\n\nfunc b() {} //nolint\n\nfunc c() {} //nolint:all\n"
	vxlinttest.Write(t, dir, map[string]string{".golangci.yml": cfg, "m.go": src, "use.go": "package m\n"})
	exe := filepath.Join(t.TempDir(), "vxlint-typed")
	if b, err := exec.Command("go", "build", "-buildvcs=false", "-o", exe, "github.com/versatile-sh/vxc/lint/cmd/vxlint-typed").CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, b)
	}
	out, errOut, err := lintIn(dir, "-delegate=false", "-uniq-by-line=false", "-typed-executable", exe)
	if vxlinttest.Failed(err) {
		t.Fatalf("%v: %s", err, errOut)
	}
	if n := strings.Count(out, "directive `"); n != 7 {
		t.Errorf("style findings = %d, want 7 (one each):\n%s", n, out)
	}
}

func TestNolintlintStyleSkipsGeneratedFiles(t *testing.T) {
	for _, mode := range []string{"lax", "strict"} {
		t.Run(mode, func(t *testing.T) {
			dir := module(t)
			cfg := nolintlintStyleConfig + "  exclusions:\n    generated: " + mode + "\n"
			vxlinttest.Write(t, dir, map[string]string{".golangci.yml": cfg, "m.go": "// Code generated by tool. DO NOT EDIT.\n\npackage m\n\nfunc a() {} //nolint\n"})
			out, errOut, err := lintIn(dir, "-delegate=false")
			if vxlinttest.Failed(err) {
				t.Fatalf("%v: %s", err, errOut)
			}
			if strings.Contains(out, "should") {
				t.Errorf("generated file reported:\n%s", out)
			}
		})
	}
}

const nolintlintStyleConfig = "version: \"2\"\nlinters:\n  default: none\n  enable: [nolintlint]\n  settings:\n    nolintlint:\n      require-specific: true\n      require-explanation: true\n"
