package hostedsettings_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/hostedcase"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func complexityDefault(t *testing.T, linter string) (files map[string]string, expected string) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "testdata", "identity", linter+".txtar"))
	if err != nil {
		t.Fatal(err)
	}
	files, expected, _ = hostedcase.SplitCase(string(src))
	return files, expected
}

func complexityRun(t *testing.T, linter string, files map[string]string, settings string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	block := ""
	if settings != "" {
		block = "  settings:\n    " + linter + ":\n"
		for _, l := range strings.Split(strings.TrimRight(settings, "\n"), "\n") {
			block += "      " + l + "\n"
		}
	}
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [" + linter + "]\n" + block + "  exclusions:\n    generated: disable\nissues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n  uniq-by-line: false\n"
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	t.Chdir(dir)
	code := app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-format", "text", "-delegate=false", "-no-cache", "."}, &out, &errOut)
	if code != 0 && code != 1 {
		t.Fatalf("vxlint exit %d:\n%s", code, errOut.String())
	}
	return hostedcase.Normalise(out.String(), linter)
}

func complexitySettings(t *testing.T, linter string, keys ...string) {
	t.Helper()
	files, def := complexityDefault(t, linter)
	dir := filepath.Join("..", "testdata", "complexity", linter)
	ymls, err := filepath.Glob(filepath.Join(dir, "*.yml"))
	if err != nil || len(ymls) == 0 {
		t.Fatalf("no %s settings cases: %v", linter, err)
	}
	golden := map[string]string{}
	for _, y := range ymls {
		name := strings.TrimSuffix(filepath.Base(y), ".yml")
		peer, err := os.ReadFile(filepath.Join(dir, name+".peer"))
		if err != nil {
			t.Fatal(err)
		}
		golden[name] = string(peer)
	}
	t.Run("every key changes the findings", func(t *testing.T) {
		for _, k := range keys {
			changes := false
			for name, peer := range golden {
				if (name == k || strings.HasPrefix(name, k+"-")) && peer != def {
					changes = true
				}
			}
			if !changes {
				t.Errorf("no %s case for key %s has a golden different from the default", linter, k)
			}
		}
	})
	for _, y := range ymls {
		name := strings.TrimSuffix(filepath.Base(y), ".yml")
		t.Run(name, func(t *testing.T) {
			if testing.Short() {
				t.Skip("runs the typed host on a module per case")
			}
			settings, err := os.ReadFile(y)
			if err != nil {
				t.Fatal(err)
			}
			if got := complexityRun(t, linter, files, string(settings)); got != golden[name] {
				t.Fatalf("%s %s differs from golangci-lint (-golangci-lint +vxlint):\n%s", linter, name, hostedcase.DiffLines(golden[name], got))
			}
		})
	}
}

func TestEveryCyclopSettingChangesTheFindings(t *testing.T) {
	complexitySettings(t, "cyclop", "max-complexity", "package-average")
}

func TestEveryFunlenSettingChangesTheFindings(t *testing.T) {
	complexitySettings(t, "funlen", "lines", "statements", "ignore-comments")
}

func TestEveryGocognitSettingChangesTheFindings(t *testing.T) {
	complexitySettings(t, "gocognit", "min-complexity")
}

func TestEveryInterfacebloatSettingChangesTheFindings(t *testing.T) {
	complexitySettings(t, "interfacebloat", "max")
}

func TestEveryMaintidxSettingChangesTheFindings(t *testing.T) {
	complexitySettings(t, "maintidx", "under")
}

func TestEveryNestifSettingChangesTheFindings(t *testing.T) {
	complexitySettings(t, "nestif", "min-complexity")
}
