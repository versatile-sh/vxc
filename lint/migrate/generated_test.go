package migrate

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTheGeneratedModeIsGolangciLintsAndOnlyReadThroughAppliesIt(t *testing.T) {
	for _, c := range []struct {
		config, mode string
	}{
		{"version: \"2\"\n", "strict"},
		{"version: \"2\"\nlinters:\n  exclusions:\n    generated: lax\n", "lax"},
		{"version: \"2\"\nlinters:\n  exclusions:\n    generated: disable\n", "disable"},
		{"linters:\n  disable-all: true\n", ""},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(c.config), 0o600); err != nil {
			t.Fatal(err)
		}
		res, ok, err := Golangci(dir, dir)
		if err != nil || !ok {
			t.Fatalf("%q: ok=%v err=%v", c.config, ok, err)
		}
		if res.Generated != c.mode || slices.Contains(res.Uncovered(), "exclusions.generated") {
			t.Errorf("%q: mode %q uncovered %v, want %q", c.config, res.Generated, res.Uncovered(), c.mode)
		}
		migrated, err := migrate(dir, dir, false)
		if err != nil {
			t.Fatal(err)
		}
		set := c.mode == "lax" || c.mode == "disable"
		if slices.Contains(migrated.Uncovered(), "exclusions.generated") != set {
			t.Errorf("%q: vxlint migrate uncovered %v", c.config, migrated.Uncovered())
		}
	}
}
