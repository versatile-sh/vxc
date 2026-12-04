package migrate

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestV1DisableRenamedLinters(t *testing.T) {
	const input = "linters:\n  enable-all: true\n"
	plan := func(contents string) (string, []string) {
		t.Helper()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		res, ok, err := Golangci(dir, dir)
		if err != nil || !ok {
			t.Fatalf("Golangci: ok=%v err=%v", ok, err)
		}
		var cfg struct {
			Typed []string `yaml:"typed"`
		}
		if err := yaml.Unmarshal([]byte(res.Config), &cfg); err != nil {
			t.Fatal(err)
		}
		return res.Config, cfg.Typed
	}
	want, canonical := plan(input + "  disable: [err113, mnd]\n")
	for _, name := range []string{"err113", "mnd"} {
		if slices.Contains(canonical, name) {
			t.Fatalf("canonical disable still enables %s", name)
		}
	}
	got, legacy := plan(input + "  disable: [goerr113, gomnd]\n")
	for _, name := range []string{"err113", "mnd"} {
		if slices.Contains(legacy, name) {
			t.Errorf("legacy disable still enables %s", name)
		}
	}
	if got != want && !t.Failed() {
		t.Error("legacy and canonical disables select different lint configurations")
	}
}
