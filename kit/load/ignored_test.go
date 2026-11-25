package load

import (
	"os"
	"path/filepath"
	"slices"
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
	}
	for n, b := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := Config{GOROOT: t.TempDir(), GOOS: "linux", GOARCH: "amd64"}
	want := []string{"b_windows.go", "cg.go", "ignore.go"}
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
