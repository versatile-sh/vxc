package migrate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSearchGolangciWalksUpAndPrefersGolangciLintOrder(t *testing.T) {
	top := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	mod := filepath.Join(top, "a", "mod")
	if err := os.MkdirAll(mod, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{".golangci.yml", ".golangci.yaml", ".golangci.toml"} {
		if err := os.WriteFile(filepath.Join(top, n), []byte("version: \"2\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := searchGolangci(mod, mod), filepath.Join(top, ".golangci.toml"); got != want {
		t.Fatalf("found %q, want %q", got, want)
	}
}

func TestIsGolangciReadsTheContentOfAnUnnamedYAML(t *testing.T) {
	dir := t.TempDir()
	for name, want := range map[string]bool{"cfg.yml": true, "own.yml": false} {
		body := "rules: {}\n"
		if want {
			body = "version: \"2\"\n"
		}
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := IsGolangci(p); got != want {
			t.Errorf("IsGolangci(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestUnsupportedTypeNamesTheExtensionGolangciLintRefuses(t *testing.T) {
	for path, want := range map[string]string{"c.txt": "txt", "c.conf": "conf", "c.yml": "", "c.toml": "", "c.json": "", "c": ""} {
		if got := UnsupportedType(path); got != want {
			t.Errorf("UnsupportedType(%s) = %q, want %q", path, got, want)
		}
	}
	if IsGolangci("c.txt") {
		t.Error("IsGolangci(c.txt) = true")
	}
}
