package app_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/fmt/app"
)

const (
	pastThePinnedStandard = "package p\n\nimport (\n\t\"fmt\"\n\t\"simd/archsimd\"\n)\n"
	splitByGolangciLint   = "package p\n\nimport (\n\t\"fmt\"\n\n\t\"simd/archsimd\"\n)\n"
)

func TestGciStandardSectionIsGolangciLintsTableUnderAGolangciConfig(t *testing.T) {
	for _, sections := range []string{"", "\n  settings:\n    gci:\n      sections: [standard]"} {
		tr := newTree(t, map[string]string{"p.go": pastThePinnedStandard, ".golangci.yml": "version: \"2\"\nformatters:\n  enable: [gci]" + sections + "\n"})
		if out, _, err := tr.run("", "p.go"); err != nil || out != splitByGolangciLint {
			t.Errorf("sections %q: golangci-lint fmt moves simd/archsimd out of standard: %v\ngot:\n%s", sections, err, out)
		}
		found, err := app.Check(tr.dir, filepath.Join(tr.dir, ".golangci.yml"), "gci", "strict")
		if err != nil {
			t.Fatal(err)
		}
		if len(found) != 1 || found[0].Pos.Line != 4 {
			t.Errorf("sections %q: golangci-lint run reports p.go:4, got %v", sections, found)
		}
	}
}

func TestGciStandardSectionStaysTheToolchainsUnderAVxfmtConfig(t *testing.T) {
	tr := newTree(t, map[string]string{"p.go": pastThePinnedStandard, ".vxfmt.yml": "enable: [gci]\n"})
	if out, _, err := tr.run("", "p.go"); err != nil || out != pastThePinnedStandard {
		t.Errorf("a toolchain package left the standard section: %v\ngot:\n%s", err, out)
	}
}

const defaultGroups = "package p\n\nimport (\n\t\"fmt\"\n\t\"os\"\n\n\t\"github.com/x/y\"\n)\n"

func TestCheckDecodesGciSectionsOfAVersion1ConfigAsGolangciLintMigrateThenRun(t *testing.T) {
	for sections, want := range map[string]int{"[default]": 1, "default": 1, "[default, null]": 0, "[standard, default]": 0} {
		tr := newTree(t, map[string]string{"p.go": defaultGroups, ".golangci.yml": "linters:\n  enable: [gci]\nlinters-settings:\n  gci:\n    sections: " + sections + "\n"})
		found, err := app.Check(tr.dir, filepath.Join(tr.dir, ".golangci.yml"), "gci", "strict")
		if err != nil {
			t.Fatal(err)
		}
		if len(found) != want || want == 1 && found[0].Pos.Line != 3 {
			t.Errorf("sections %s: golangci-lint migrate then run reports %d at p.go:3, got %v", sections, want, found)
		}
	}
}

func TestGciSectionsErrorNamesTheTextGolangciLintDecodes(t *testing.T) {
	for sections, text := range map[string]string{"[true]": "invalid params: 1", "[default, 2]": "invalid params: 2", "7": "invalid params: 7"} {
		tr := newTree(t, map[string]string{"p.go": defaultGroups, ".golangci.yml": "version: \"2\"\nformatters:\n  enable: [gci]\n  settings:\n    gci:\n      sections: " + sections + "\n"})
		msg := "failed to create meta-formatter: gci: creating formatter: " + text
		if _, stderr, err := tr.run("", "p.go"); !errors.Is(err, app.ErrFatal) || stderr != "Error: "+msg+"\nThe command is terminated due to an error: "+msg+"\n" {
			t.Errorf("sections %s: golangci-lint fmt exits 3 with %q, got %v %q", sections, msg, err, stderr)
		}
	}
}

func TestGciEnabledByTheFlagTakesGolangciLintsStandardTable(t *testing.T) {
	tr := newTree(t, map[string]string{"p.go": pastThePinnedStandard, ".golangci.yml": "version: \"2\"\nformatters:\n  enable: [gofmt]\n"})
	if out, _, err := tr.run("", "-enable", "gci", "p.go"); err != nil || out != splitByGolangciLint {
		t.Errorf("-enable gci under a golangci-lint config: golangci-lint's table moves simd/archsimd out of standard: %v\ngot:\n%s", err, out)
	}
}
