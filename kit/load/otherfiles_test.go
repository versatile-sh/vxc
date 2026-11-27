package load

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestOtherFilesMatchesGoList(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":          "module example.com/m\n\ngo 1.22\n",
		"a.go":            "package m\n",
		"a_amd64.s":       "TEXT ·f(SB),0,$0\n",
		"b_arm64.s":       "",
		"c.s":             "//go:build ignore\n",
		"d.s":             "//go:build linux\n",
		"e.S":             "",
		"f.h":             "",
		"g.syso":          "",
		"cg/cg.go":        "package cg\n\nimport \"C\"\n",
		"cg/x.c":          "",
		"cg/y.S":          "",
		"cg/z.h":          "",
		"cg/w_windows.c":  "",
		"plain/plain.go":  "package plain\n",
		"plain/README.md": "",
	}
	for n, b := range files {
		p := filepath.Join(dir, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{GOROOT: strings.TrimSpace(string(out)), GOOS: "linux", GOARCH: "amd64", CgoEnabled: true}
	for _, sub := range []string{".", "cg", "plain"} {
		pkg := filepath.Join(dir, sub)
		cmd := exec.Command("go", "list", "-json=Dir,CFiles,CXXFiles,MFiles,HFiles,FFiles,SFiles,SwigFiles,SwigCXXFiles,SysoFiles", ".")
		cmd.Dir, cmd.Env = pkg, append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=1", "GOFLAGS=")
		raw, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		var lp struct{ CFiles, CXXFiles, MFiles, HFiles, FFiles, SFiles, SwigFiles, SwigCXXFiles, SysoFiles []string }
		if err := json.Unmarshal(raw, &lp); err != nil {
			t.Fatal(err)
		}
		var want []string
		for _, fs := range [][]string{lp.CFiles, lp.CXXFiles, lp.MFiles, lp.HFiles, lp.FFiles, lp.SFiles, lp.SwigFiles, lp.SwigCXXFiles, lp.SysoFiles} {
			for _, f := range fs {
				want = append(want, filepath.Join(pkg, f))
			}
		}
		if got := OtherFiles(cfg, pkg); !slices.Equal(got, want) {
			t.Errorf("%s: %q, go list %q", sub, got, want)
		}
	}
	if got := OtherFiles(cfg, filepath.Join(dir, ".")); len(got) != 4 {
		t.Errorf("the root package keeps a_amd64.s, d.s, f.h and g.syso: %q", got)
	}
}
