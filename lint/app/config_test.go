package app_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.com/m\n\ngo 1.22\n"
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func lint(args ...string) (out, errOut string, err error) {
	var o, e bytes.Buffer
	if len(args) > 0 && args[0] != "cache" {
		args = append([]string{"-format", "text"}, args...)
	}
	err = app.Tool{Host: typedhost.Host{}}.Lint(args, &o, &e)
	return o.String(), e.String(), err
}

const missing = "package m\n\nfunc Missing() {}\n"

func TestConfigLevelsDecideTheExitCode(t *testing.T) {
	dir := fixture(t, map[string]string{"m.go": missing, ".vxlint.yml": "rules:\n  doc-comment: warn\n"})
	out, errOut, err := lint(dir)
	if err != nil {
		t.Fatalf("a warning must not fail the run: %v", err)
	}
	if !strings.Contains(out, "m.go:3:6: warning: exported Missing has no doc comment") || !strings.Contains(errOut, "findings=1 errors=0 warnings=1") {
		t.Fatalf("out=%q errOut=%q", out, errOut)
	}
	if err := os.WriteFile(filepath.Join(dir, ".vxlint.yml"), []byte("rules:\n  doc-comment: off\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, _, err = lint(dir); err != nil || out != "" {
		t.Fatalf("off must silence the rule: out=%q err=%v", out, err)
	}
}

func TestConfigIsFoundFromASubfolderAndCanBeIgnoredOrNamed(t *testing.T) {
	dir := fixture(t, map[string]string{"sub/m.go": missing, ".vxlint.yml": "rules: {doc-comment: off}\n", "other.yml": "rules: {doc-comment: warn}\n"})
	sub := filepath.Join(dir, "sub")
	if out, _, err := lint(sub); err != nil || out != "" {
		t.Fatalf("discovery: out=%q err=%v", out, err)
	}
	bad := fixture(t, map[string]string{"m.go": missing, ".vxlint.yml": "rules:\n  nope: off\n"})
	if _, _, err := lint(bad); err == nil || errors.Is(err, app.ErrFindings) {
		t.Fatalf("a bad file must fail: %v", err)
	}
	if _, _, err := lint("-no-config", "-rules", "none", bad); err != nil {
		t.Fatalf("-no-config: %v", err)
	}
	if out, _, err := lint("-config", filepath.Join(dir, "other.yml"), sub); err != nil || !strings.Contains(out, "warning:") {
		t.Fatalf("-config: out=%q err=%v", out, err)
	}
	if _, _, err := lint("-config", "x.yml", "-no-config", sub); err == nil || errors.Is(err, app.ErrFindings) {
		t.Fatalf("both flags: %v", err)
	}
}

func TestNoConfigRunsTheGolangciLintDefaultSetNotTheHouseRules(t *testing.T) {
	src := "package m\n\nimport \"os\"\n\nfunc Missing() { os.Remove(\"x\") }\n\nfunc init() {}\n"
	for name, args := range map[string][]string{"no file": nil, "-no-config": {"-no-config"}} {
		t.Run(name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"m.go": src, ".vxlint.yml": "rules:\n  nope: off\n"})
			if name == "no file" {
				os.Remove(filepath.Join(dir, ".vxlint.yml"))
			}
			out, _, err := lint(append(args, "-explain-config", dir)...)
			if !errors.Is(err, app.ErrFindings) || !strings.Contains(out, "Error return value of `os.Remove` is not checked") || strings.Contains(out, "doc-comment") || strings.Contains(out, "no-init") || strings.Contains(out, "gochecknoinits") {
				t.Fatalf("out=%q err=%v", out, err)
			}
		})
	}
}

func TestNoConfigIgnoresGolangciFileAndLocalOverlay(t *testing.T) {
	const src = "package m\n\nimport \"os\"\n\nfunc Delete() { os.Remove(\"x\") }\n"
	for name, config := range map[string]string{
		".golangci.yml":      "version: \"2\"\nlinters: {default: none}\n",
		"golangci.local.yml": "exclusions: [\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := fixture(t, map[string]string{"m.go": src, name: config})
			out, _, err := lint("-no-config", dir)
			if !errors.Is(err, app.ErrFindings) || !strings.Contains(out, "Error return value of `os.Remove` is not checked") {
				t.Fatalf("default errcheck was affected by %s: out=%q err=%v", name, out, err)
			}
		})
	}
}

func TestRulesFlagBeatsTheConfig(t *testing.T) {
	dir := fixture(t, map[string]string{"m.go": missing, ".vxlint.yml": "rules: {doc-comment: off}\n"})
	if _, _, err := lint("-rules", "doc-comment", dir); !errors.Is(err, app.ErrFindings) {
		t.Fatalf("a named rule runs although the file turns it off: %v", err)
	}
	if out, _, err := lint("-rules", "no-init", dir); err != nil || out != "" {
		t.Fatalf("only the named rules run: out=%q err=%v", out, err)
	}
}

func TestOverridesApplyInOrderAndExcludeSkipsFiles(t *testing.T) {
	cfg := "rules: {doc-comment: error}\noverrides:\n  - files: [gen/**]\n    rules: {doc-comment: off}\n  - files: [gen/keep.go]\n    rules: {doc-comment: warn}\nexclude: [skip/**]\n"
	dir := fixture(t, map[string]string{"m.go": missing, "gen/a.go": missing, "gen/keep.go": missing, "skip/s.go": missing, ".vxlint.yml": cfg})
	out, errOut, err := lint(dir)
	if !errors.Is(err, app.ErrFindings) {
		t.Fatalf("err = %v", err)
	}
	got := strings.Split(strings.TrimSpace(out), "\n")
	if len(got) != 2 || !strings.HasPrefix(got[0], filepath.Join(dir, "gen/keep.go")+":3:6: warning:") || !strings.HasPrefix(got[1], filepath.Join(dir, "m.go")+":3:6:") || strings.Contains(out, "skip") {
		t.Fatalf("out = %q", out)
	}
	if !strings.Contains(errOut, "files=3 ") {
		t.Fatalf("errOut = %q", errOut)
	}
}

func TestInvalidConfigIsAUsageErrorWithItsLine(t *testing.T) {
	dir := fixture(t, map[string]string{"m.go": missing, ".vxlint.yml": "rules:\n  nope: off\n"})
	_, _, err := lint(dir)
	if err == nil || errors.Is(err, app.ErrFindings) || !strings.Contains(err.Error(), ".vxlint.yml:2: unknown rule \"nope\"") {
		t.Fatalf("err = %v", err)
	}
}

func TestNolintSuppressesAndUnusedIsOptIn(t *testing.T) {
	src := "package m\n\n//nolint:revive\nfunc Missing() {}\n\n//nolint:no-init\nfunc Other() {}\n\n//nolint\nfunc Third() {}\n"
	dir := fixture(t, map[string]string{"m.go": src, ".vxlint.yml": "rules: {}\n"})
	out, _, err := lint(dir)
	if !errors.Is(err, app.ErrFindings) || !strings.Contains(out, "m.go:7:6: exported Other has no doc comment") || !strings.Contains(out, "exported Missing") || strings.Contains(out, "Third") {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".vxlint.yml"), []byte("rules: {nolint-unused: warn}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, _, _ = lint(dir)
	if !strings.Contains(out, "m.go:6:1: warning: directive `//nolint:no-init` is unused for linter \"no-init\"") {
		t.Fatalf("out = %q", out)
	}
}

func TestFormatsPrintTheSameFindings(t *testing.T) {
	dir := fixture(t, map[string]string{"m.go": missing, ".vxlint.yml": "rules: {}\n"})
	out, _, _ := lint("-format", "json", dir)
	var rows []map[string]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil || len(rows) != 1 || rows[0]["rule"] != "doc-comment" || rows[0]["severity"] != "error" || rows[0]["line"] != float64(3) {
		t.Fatalf("json out=%q err=%v", out, err)
	}
	if out, _, _ = lint("-format", "sarif", dir); !strings.Contains(out, `"version": "2.1.0"`) {
		t.Fatalf("sarif out=%q", out)
	}
	if out, _, _ = lint("-format", "github", dir); !strings.HasPrefix(out, "::error file=") || !strings.Contains(out, ",line=3,col=6,title=doc-comment::exported Missing has no doc comment") {
		t.Fatalf("github out=%q", out)
	}
	if _, _, err := lint("-format", "xml", dir); err == nil || errors.Is(err, app.ErrFindings) {
		t.Fatalf("unknown format: %v", err)
	}
}

func TestAFileThatFailsToParseIsATypecheckFinding(t *testing.T) {
	dir := fixture(t, map[string]string{"bad.go": "package m\nfunc (\n"})
	if out, _, err := lint(dir); !errors.Is(err, app.ErrFindings) || !strings.Contains(out, "bad.go:2:8") {
		t.Fatalf("err = %v, out = %q", err, out)
	}
}

func TestLegacyConfigNameStillWorksWithAWarning(t *testing.T) {
	dir := fixture(t, map[string]string{"m.go": missing, ".gvlint.yml": "rules:\n  doc-comment: warn\n"})
	_, errOut, err := lint(dir)
	if err != nil || !strings.Contains(errOut, ".gvlint.yml is deprecated; rename it to .vxlint.yml") {
		t.Fatalf("err=%v stderr=%q", err, errOut)
	}
}

func TestCategoriesExtendsAndOverrideOptionsReachTheFindings(t *testing.T) {
	const printer = "package m\n\nimport \"fmt\"\n\nfunc F() { fmt.Println() }\n"
	cfg := "extends: [base.yml]\ncategories: {restriction: error}\nrules: {doc-comment: off}\noverrides:\n  - files: [tools/**]\n    options: {forbid-call: {exclude-dirs: [tools]}}\n"
	dir := fixture(t, map[string]string{"base.yml": "categories: {restriction: off, style: warn}\n", "m.go": printer, "tools/t.go": strings.Replace(printer, "package m", "package tools", 1), "libs/l.go": strings.Replace(printer, "package m", "package libs", 1), ".vxlint.yml": cfg})
	out, _, err := lint(dir)
	if !errors.Is(err, app.ErrFindings) {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(out, filepath.Join(dir, "m.go")) || !strings.Contains(out, filepath.Join(dir, "libs/l.go")) || strings.Contains(out, "tools/t.go") {
		t.Fatalf("the override options did not reach forbid-call: %q", out)
	}
}

func TestRecommendedPresetTurnsRestrictionRulesOffAndStyleToWarn(t *testing.T) {
	dir := fixture(t, map[string]string{"m.go": "package m\n\nimport \"fmt\"\n\nfunc init() {}\n\nfunc Missing() { fmt.Println() }\n", ".vxlint.yml": "extends: [vxc:recommended]\n"})
	out, _, err := lint(dir)
	if err != nil || strings.Contains(out, "no-init") || strings.Contains(out, "fmt.Println") || !strings.Contains(out, "warning: exported Missing has no doc comment") {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

func TestMaxWarningsFailsOnlyAboveTheLimit(t *testing.T) {
	dir := fixture(t, map[string]string{"m.go": missing, ".vxlint.yml": "rules:\n  doc-comment: warn\n"})
	if _, _, err := lint("-max-warnings", "1", dir); err != nil {
		t.Fatalf("one warning at a limit of 1 must pass: %v", err)
	}
	_, errOut, err := lint("-max-warnings", "0", dir)
	if !errors.Is(err, app.ErrFindings) || !strings.Contains(errOut, "1 warnings, more than -max-warnings 0") {
		t.Fatalf("one warning at a limit of 0 must fail: %v %q", err, errOut)
	}
}

func TestGolangciExclusionRulesApplyToTypedAndNativeFindings(t *testing.T) {
	const body = "package m\n\nimport \"os\"\n\nfunc F%s() { os.Remove(\"x\") }\n\nfunc init() {}\n"
	head := "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck, gochecknoinits]\n  exclusions:\n    generated: strict\n    presets: []\n    rules:\n"
	cases := []struct {
		name, rules string
		want, gone  []string
	}{
		{"typed by path", "      - path: _test\\.go\n        linters: [errcheck]\n", []string{"a.go:5:21", "a_test.go:7:1"}, []string{"a_test.go:5:21"}},
		{"typed by path-except", "      - path-except: _test\\.go\n        linters: [errcheck]\n", []string{"a_test.go:5:22"}, []string{"a.go:5:21"}},
		{"typed by text", "      - text: not checked\n        linters: [errcheck]\n", []string{"a.go:7:1"}, []string{"a.go:5:21", "a_test.go:5:22"}},
		{"typed by source", "      - source: os\\.Remove\n        linters: [errcheck]\n", []string{"a.go:7:1"}, []string{"a.go:5:21"}},
		{"native by text", "      - text: init\n        linters: [gochecknoinits]\n", []string{"a.go:5:21"}, []string{"a.go:7:1", "a_test.go:7:1"}},
		{"native by source", "      - source: func init\n        linters: [gochecknoinits]\n", []string{"a.go:5:21"}, []string{"a.go:7:1"}},
		{"another linter named", "      - path: _test\\.go\n        linters: [govet]\n", []string{"a_test.go:5:22", "a_test.go:7:1"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := fixture(t, map[string]string{
				"a.go": strings.Replace(body, "%s", "", 1), "a_test.go": strings.Replace(body, "%s", "T", 1),
				".golangci.yml": head + c.rules,
			})
			out, errOut, err := lint("-delegate=false", dir)
			if err != nil && !errors.Is(err, app.ErrFindings) {
				t.Fatalf("%v: %s", err, errOut)
			}
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("missing %s in %q", w, out)
				}
			}
			for _, g := range c.gone {
				if strings.Contains(out, g) {
					t.Errorf("%s was not excluded: %q", g, out)
				}
			}
		})
	}
}

func TestGolangciExclusionRuleErrorsMatchTheirPeer(t *testing.T) {
	head := "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  exclusions:\n    rules:\n"
	for rule, want := range map[string]string{
		"      - path: a\n":             "at least 2 of (text, source, path[-except], linters) should be set",
		"      - linters: [errcheck]\n": "at least 2 of (text, source, path[-except], linters) should be set",
		"      - path: a\n        path-except: b\n        linters: [errcheck]\n": "path and path-except should not be set at the same time",
		"      - text: (\n        linters: [errcheck]\n":                         "invalid text regex",
		"      - source: (\n        linters: [errcheck]\n":                       "invalid source regex",
	} {
		dir := fixture(t, map[string]string{"a.go": "package m\n", ".golangci.yml": head + rule})
		_, _, err := lint("-delegate=false", dir)
		if err == nil || errors.Is(err, app.ErrFindings) || !strings.Contains(err.Error(), "error in exclude rule #0: "+want) {
			t.Errorf("%q: err = %v, want %q", rule, err, want)
		}
	}
}

func TestConfigOfUnknownTypeExits3AsGolangciLintDoes(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{"go.mod": "module m\n\ngo 1.24\n", "a.go": "package m\n", "c.txt": "version: \"2\"\n"})
	var errOut strings.Builder
	got := app.Tool{}.Main("vxlint", []string{"-config", filepath.Join(dir, "c.txt"), dir}, &strings.Builder{}, &errOut)
	if got != 3 || !strings.Contains(errOut.String(), `Unsupported Config Type "txt"`) {
		t.Fatalf("exit %d, stderr %q; golangci-lint 2.15.0 exits 3 with Unsupported Config Type \"txt\"", got, errOut.String())
	}
}
