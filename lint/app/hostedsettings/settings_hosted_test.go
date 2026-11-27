package hostedsettings_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/hostedcase"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

var sectionMarker = regexp.MustCompile(`(?m)^-- (.+) --\n`)

func sections(t *testing.T, path string) (names []string, body map[string]string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	body = map[string]string{}
	idx := sectionMarker.FindAllStringSubmatchIndex(src, -1)
	for i, m := range idx {
		end := len(src)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		names = append(names, src[m[2]:m[3]])
		body[src[m[2]:m[3]]] = src[m[1]:end]
	}
	return names, body
}

func lintFixture(t *testing.T, linter, settings string) string {
	t.Helper()
	names, files := sections(t, filepath.Join("..", "testdata", "identity", linter+".txtar"))
	dir := t.TempDir()
	for _, name := range names {
		if name == "expected" {
			continue
		}
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(files[name]), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [" + linter + "]\n"
	if strings.TrimSpace(settings) != "" {
		cfg += "  settings:\n    " + linter + ":\n"
		for _, l := range strings.Split(strings.TrimRight(settings, "\n"), "\n") {
			cfg += "      " + l + "\n"
		}
	}
	cfg += "  exclusions:\n    generated: disable\nissues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n  uniq-by-line: false\n"
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	t.Chdir(dir)
	app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-format", "text", "-delegate=false", "-no-cache", "."}, &out, &errOut)
	return hostedcase.Normalise(out.String(), linter)
}

func checkSettingsAgainstGoldens(t *testing.T, linter string) {
	t.Helper()
	if testing.Short() {
		t.Skip("runs the typed host on a module per case")
	}
	_, fixture := sections(t, filepath.Join("..", "testdata", "identity", linter+".txtar"))
	def := fixture["expected"]
	names, body := sections(t, filepath.Join("..", "testdata", "settings", linter+".txtar"))
	for _, name := range names {
		kase, ok := strings.CutSuffix(name, " settings")
		if !ok {
			continue
		}
		t.Run(kase, func(t *testing.T) {
			want := body[kase+" expected"]
			if same := strings.HasPrefix(kase, "same-"); same == (want != def) {
				t.Fatalf("golden of %s differs from the defaults = %v; only a same- case may equal them", kase, want != def)
			}
			if got := lintFixture(t, linter, body[name]); got != want {
				t.Errorf("%s differs from golangci-lint 2.15.0:\n--- got\n%s--- want\n%s", kase, got, want)
			}
		})
	}
}

func TestEveryLoggercheckSettingChangesTheFindings(t *testing.T) {
	checkSettingsAgainstGoldens(t, "loggercheck")
}

func TestEverySpancheckSettingChangesTheFindings(t *testing.T) {
	checkSettingsAgainstGoldens(t, "spancheck")
}

func TestEveryPromlinterSettingChangesTheFindings(t *testing.T) {
	checkSettingsAgainstGoldens(t, "promlinter")
}

func TestEveryGochecksumtypeSettingChangesTheFindings(t *testing.T) {
	checkSettingsAgainstGoldens(t, "gochecksumtype")
}
