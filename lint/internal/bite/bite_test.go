//go:build bite

package bite_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var check = regexp.MustCompile(`(?m)^(func \([^)]*\) Check(?:Package)?\(f port\.File, report port\.Report\) \{)\n`)

var operators = map[string]string{
	"silence": "$1\n\treturn\n",
	"noise":   "$1\n\treport(f.AST.Pos(), \"bite check\")\n",
}

var checkStore = regexp.MustCompile(`(?m)^(func \([^)]*\) CheckStore\(t shallow\.Tree, report port\.Report\) bool \{)\n`)

var storeOperators = map[string]string{
	"silence": "$1\n\treturn true\n",
	"noise":   "$1\n\treport(t.Tok(t.Package()), \"bite check\")\n",
}

func TestEveryRuleGoldenTestBites(t *testing.T) {
	dirs, err := filepath.Glob("../../rules/*")
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no rules found: %v", err)
	}
	for _, dir := range dirs {
		name := filepath.Base(dir)
		source := filepath.Join(dir, name+".go")
		if _, err := os.Stat(source); err != nil {
			continue
		}
		raw, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		pattern, ops := check, operators
		if !check.Match(raw) {
			pattern, ops = checkStore, storeOperators
		}
		for op, replacement := range ops {
			t.Run(name+"/"+op, func(t *testing.T) {
				t.Parallel()
				mutateWith(t, pattern, "./rules/"+name, source, replacement)
			})
		}
	}
}

var typedRun = regexp.MustCompile(`(?m)^(func run\(pass \*analysis\.Pass\) \(any, error\) \{)\n`)

var typedOperators = map[string]string{
	"silence": "$1\n\treturn nil, nil\n",
	"noise":   "$1\n\tpass.Reportf(pass.Files[0].Package, \"bite check\")\n",
}

func TestEveryTypedAnalyzerTestBites(t *testing.T) {
	for _, name := range []string{"errstring", "noskipenv"} {
		for op, replacement := range typedOperators {
			t.Run(name+"/"+op, func(t *testing.T) {
				t.Parallel()
				mutateWith(t, typedRun, "./typed/"+name, filepath.Join("../../typed", name, name+".go"), replacement)
			})
		}
	}
}

func mutateWith(t *testing.T, check *regexp.Regexp, pkg, source, replacement string) {
	t.Helper()
	name := filepath.Base(pkg)
	raw, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if !check.Match(raw) {
		t.Fatalf("%s: no Check method to mutate; update the pattern in bite_test.go", source)
	}
	abs, err := filepath.Abs(source)
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	mutated := filepath.Join(tmp, "mutated.go")
	if err := os.WriteFile(mutated, check.ReplaceAll(raw, []byte(replacement)), 0o600); err != nil {
		t.Fatal(err)
	}
	overlay, err := json.Marshal(map[string]map[string]string{"Replace": {abs: mutated}})
	if err != nil {
		t.Fatal(err)
	}
	overlayFile := filepath.Join(tmp, "overlay.json")
	if err := os.WriteFile(overlayFile, overlay, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-overlay", overlayFile, pkg)
	cmd.Dir = "../.."
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the tests of %s still pass with its check altered: they do not bite", name)
	}
	if !strings.Contains(string(out), "FAIL") || strings.Contains(string(out), "build failed") {
		t.Fatalf("the altered %s did not fail its tests cleanly:\n%.800s", name, out)
	}
}
