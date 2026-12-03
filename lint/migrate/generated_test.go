package migrate

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTheGeneratedModeIsGolangciLintsAndMigrateWritesIt(t *testing.T) {
	for _, c := range []struct {
		config, mode, written string
	}{
		{"version: \"2\"\n", "strict", "strict"},
		{"version: \"2\"\nlinters:\n  exclusions:\n    generated: lax\n", "lax", "lax"},
		{"version: \"2\"\nlinters:\n  exclusions:\n    generated: disable\n", "disable", "disable"},
		{"version: \"2\"\nlinters:\n  exclusions:\n    generated: other\n", "other", "lax"},
		{"linters:\n  disable-all: true\n", "lax", "lax"},
		{"linters:\n  disable-all: true\nissues:\n  exclude-generated: strict\n", "strict", "strict"},
		{"linters:\n  disable-all: true\nissues:\n  exclude-generated: disable\n", "disable", "disable"},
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
		if len(migrated.Uncovered()) > 0 {
			t.Errorf("%q: vxlint migrate uncovered %v", c.config, migrated.Uncovered())
		}
		p := plan{}
		d := &doc{data: []byte(c.config)}
		m, _ := decode(".golangci.yml", []byte(c.config))
		p.generatedMode(d, m, ".golangci.yml")
		if p.generated != c.written {
			t.Errorf("%q: vxlint migrate writes generated: %q, want %q, as golangci-lint migrate converts it", c.config, p.generated, c.written)
		}
	}
}
