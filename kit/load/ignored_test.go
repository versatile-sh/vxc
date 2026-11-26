package load

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestIgnoredFiles(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"a.go":         "package m\n",
		"a_test.go":    "package m\n",
		"b_windows.go": "package m\n",
		"ignore.go":    "//go:build ignore\n\npackage m\n",
		"cg.go":        "//go:build linux\n\npackage m\n\nimport \"C\"\n",
		"s_windows.s":  "",
		"_skip.go":     "package m\n",
		"doc.go":       "package documentation\n",
		"old.go":       "// +build ignore\n\npackage m\n",
		"cg_test.go":   "package m\n\nimport \"C\"\n",
	}
	for n, b := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := Config{GOROOT: t.TempDir(), GOOS: "linux", GOARCH: "amd64"}
	want := []string{"b_windows.go", "cg.go", "doc.go", "ignore.go", "old.go"}
	for i, w := range want {
		want[i] = filepath.Join(dir, w)
	}
	if got := IgnoredFiles(cfg, dir); !slices.Equal(got, want) {
		t.Fatalf("cgo off: %q, want %q (the excluded s_windows.s is not listed)", got, want)
	}
	cfg.CgoEnabled = true
	if got := IgnoredFiles(cfg, dir); slices.Contains(got, filepath.Join(dir, "cg.go")) {
		t.Fatalf("cgo on still ignores cg.go: %q", got)
	}
}

func referenceIgnored(cfg Config, dir string) []string {
	ctx := buildContext(cfg)
	bp, _ := ctx.ImportDir(dir, 0)
	out := make([]string, 0, len(bp.IgnoredGoFiles))
	for _, f := range bp.IgnoredGoFiles {
		out = append(out, filepath.Join(dir, f))
	}
	slices.Sort(out)
	return out
}

func TestIgnoredFilesMatchesGoBuild(t *testing.T) {
	root := t.TempDir()
	src, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	roots := []string{src}
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	goroot := strings.TrimSpace(string(out))
	for _, sub := range []string{"os", "net", "syscall", "runtime", "crypto", "internal", "vendor"} {
		roots = append(roots, filepath.Join(goroot, "src", sub))
	}
	for _, cgo := range []bool{false, true} {
		for _, dir := range roots {
			if _, err := os.Stat(dir); err != nil {
				continue
			}
			checkIgnored(t, Config{GOROOT: root, GOOS: "linux", GOARCH: "amd64", CgoEnabled: cgo}, dir)
		}
	}
}

func checkIgnored(t *testing.T, cfg Config, src string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if got, want := IgnoredFiles(cfg, p), referenceIgnored(cfg, p); !slices.Equal(got, want) {
			t.Errorf("%s cgo=%v: %q, go/build %q", p, cfg.CgoEnabled, got, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestIgnoredFilesAllocationBudget(t *testing.T) {
	dir := t.TempDir()
	for i := range 40 {
		body := "package m\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nvar _ = fmt.Sprint\nvar _ = os.Args\n"
		if i%4 == 0 {
			body = "//go:build ignore\n\n" + body
		}
		if err := os.WriteFile(filepath.Join(dir, "f"+strconv.Itoa(i)+".go"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := Config{GOROOT: t.TempDir(), GOOS: "linux", GOARCH: "amd64"}
	got := testing.AllocsPerRun(20, func() { IgnoredFiles(cfg, dir) })
	t.Logf("allocs per call: %v", got)
	if got > 320 {
		t.Fatalf("IgnoredFiles allocates %v per call, budget 320", got)
	}
}
