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

var hostedPeerMarker = regexp.MustCompile(`(?m)^-- (.+) --\n`)

func hostedPeerSections(t *testing.T, path string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	src, out := string(raw), map[string]string{}
	idx := hostedPeerMarker.FindAllStringSubmatchIndex(src, -1)
	for i, m := range idx {
		end := len(src)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		out[src[m[2]:m[3]]] = src[m[1]:end]
	}
	return out
}

func hostedPeerRun(t *testing.T, linter, name string) (got, want string) {
	t.Helper()
	dir := filepath.Join("..", "testdata", "peer", linter)
	files, c := hostedPeerSections(t, filepath.Join(dir, "fixture.txtar")), hostedPeerSections(t, filepath.Join(dir, name+".txtar"))
	work := t.TempDir()
	for f, body := range files {
		full := filepath.Join(work, f)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(work, ".golangci.yml"), []byte(c[".golangci.yml"]), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	t.Chdir(work)
	app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-format", "text", "-delegate=false", "-no-cache", "."}, &out, &errOut)
	got = hostedcase.Normalise(out.String(), linter)
	return got, c["expected"]
}

func hostedPeerCases(t *testing.T, linter string) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "testdata", "peer", linter, "*.txtar"))
	if err != nil || len(paths) < 2 {
		t.Fatalf("%s: no peer cases: %v", linter, err)
	}
	var names []string
	for _, p := range paths {
		if n := strings.TrimSuffix(filepath.Base(p), ".txtar"); n != "fixture" {
			names = append(names, n)
		}
	}
	return names
}

func TestHostedPeerSettingsMatchGolangciLint(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the typed host on a module per case")
	}
	for _, linter := range []string{"godoclint", "iotamixing", "testpackage"} {
		for _, name := range hostedPeerCases(t, linter) {
			t.Run(linter+"/"+name, func(t *testing.T) {
				got, want := hostedPeerRun(t, linter, name)
				if got != want {
					t.Fatalf("differs from golangci-lint 2.15.0\ngolangci-lint:\n%svxlint:\n%s", want, got)
				}
			})
		}
	}
}

func TestEveryGodoclintSettingChangesTheFindings(t *testing.T) {
	hostedPeerKeyChanges(t, "godoclint", map[string]string{
		"default":                               "default-all",
		"enable":                                "enable-require-doc",
		"disable":                               "all-disable",
		"options.max-len.length":                "max-len-length",
		"options.require-doc.ignore-exported":   "require-doc-ignore-exported",
		"options.require-doc.ignore-unexported": "require-doc-ignore-unexported-false",
		"options.start-with-name.include-unexported": "start-with-name-include-unexported",
	})
}

func TestEveryIotamixingSettingChangesTheFindings(t *testing.T) {
	hostedPeerKeyChanges(t, "iotamixing", map[string]string{"report-individual": "report-individual-true"})
}

func TestEveryTestpackageSettingChangesTheFindings(t *testing.T) {
	hostedPeerKeyChanges(t, "testpackage", map[string]string{"skip-regexp": "skip-regexp", "allow-packages": "allow-packages"})
}

func hostedPeerKeyChanges(t *testing.T, linter string, keyCase map[string]string) {
	t.Helper()
	def := hostedPeerSections(t, filepath.Join("..", "testdata", "peer", linter, "default.txtar"))["expected"]
	for key, name := range keyCase {
		t.Run(key, func(t *testing.T) {
			if hostedPeerSections(t, filepath.Join("..", "testdata", "peer", linter, name+".txtar"))["expected"] == def {
				t.Fatalf("%s: golangci-lint prints the same findings with %s set, so the case proves nothing", linter, key)
			}
		})
	}
}
