package hostedgoldens_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

var txtarMarker = regexp.MustCompile(`(?m)^-- (.+) --\n`)

var findingLine = regexp.MustCompile(`^\S+:\d+:\d+: `)

func readTxtar(t *testing.T, name string) (names []string, bodies map[string]string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "gomod", name))
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	bodies = map[string]string{}
	idx := txtarMarker.FindAllStringSubmatchIndex(src, -1)
	for i, m := range idx {
		end := len(src)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		n := src[m[2]:m[3]]
		names = append(names, n)
		bodies[n] = src[m[1]:end]
	}
	return names, bodies
}

func writeModule(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func lintModule(t *testing.T, dir, cacheDir, linter, settings string) string {
	t.Helper()
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [" + linter + "]\n"
	if settings != "" {
		cfg += "  settings:\n    " + linter + ":\n      " + strings.TrimSuffix(settings, "\n") + "\n"
	}
	cfg += "  exclusions:\n    generated: disable\nissues:\n  max-issues-per-linter: 0\n  max-same-issues: 0\n  uniq-by-line: false\n"
	writeModule(t, dir, map[string]string{".golangci.yml": cfg})
	var out, errOut bytes.Buffer
	t.Chdir(dir)
	if err := (app.Tool{Host: typedhost.Host{}}).Lint([]string{"-delegate=false", "-cache-dir", cacheDir, "."}, &out, &errOut); err != nil && !strings.Contains(err.Error(), "findings") {
		t.Fatalf("vxlint: %v\n%s", err, errOut.String())
	}
	var lines []string
	for l := range strings.SplitSeq(out.String(), "\n") {
		if findingLine.MatchString(l) {
			lines = append(lines, l+"\n")
		}
	}
	slices.Sort(lines)
	return strings.Join(lines, "")
}

func checkGoldens(t *testing.T, linter, fixture string) {
	t.Helper()
	if testing.Short() {
		t.Skip("runs the typed host on a module per settings case")
	}
	_, files := readTxtar(t, fixture+".txtar")
	names, golden := readTxtar(t, linter+".golden")
	cache := t.TempDir()
	for _, name := range names {
		if strings.HasSuffix(name, ".expected") {
			continue
		}
		t.Run(name, func(t *testing.T) {
			want := golden[name+".expected"]
			if name != "default" && !strings.HasPrefix(name, "bad-") && want == golden["default.expected"] {
				t.Fatalf("case %s has the default findings, so it proves nothing", name)
			}
			dir := t.TempDir()
			writeModule(t, dir, files)
			if got := lintModule(t, dir, cache, linter, golden[name]); got != want {
				t.Errorf("settings %q: got\n%swant (golangci-lint 2.15.0)\n%s", golden[name], got, want)
			}
		})
	}
}

func TestEveryGomoddirectivesSettingChangesTheFindings(t *testing.T) {
	checkGoldens(t, "gomoddirectives", "gomoddirectives")
}

func TestEveryGomodguardSettingChangesTheFindings(t *testing.T) {
	checkGoldens(t, "gomodguard", "gomodguard")
}

func TestEveryGomodguardV2SettingChangesTheFindings(t *testing.T) {
	checkGoldens(t, "gomodguard_v2", "gomodguard")
}

func TestGoModEditReachesCachedFindings(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the typed host twice on one module")
	}
	_, files := readTxtar(t, "gomoddirectives.txtar")
	dir, cache := t.TempDir(), t.TempDir()
	writeModule(t, dir, files)
	before := lintModule(t, dir, cache, "gomoddirectives", "")
	mod := filepath.Join(dir, "go.mod")
	src, err := os.ReadFile(mod)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mod, bytes.Replace(src, []byte("retract v1.0.0\n"), []byte("retract v1.0.0 // broken\n"), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	after := lintModule(t, dir, cache, "gomoddirectives", "")
	const retract = "go.mod:15:1: a comment is mandatory to explain why the version has been retracted (gomoddirectives)\n"
	if !strings.Contains(before, retract) || strings.Contains(after, retract) {
		t.Fatalf("an edit of go.mod did not reach the cached findings:\nbefore:\n%safter:\n%s", before, after)
	}
}
