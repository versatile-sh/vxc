package app_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

func TestACustomPluginLinterStopsTheRunWithAClearMessage(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits, customlint]\n  settings:\n    custom:\n      customlint:\n        type: module\n",
		"a.go":          "package m\n",
	})
	t.Setenv("PATH", t.TempDir())
	var out, errOut bytes.Buffer
	err := app.Lint([]string{"-no-cache", dir}, &out, &errOut)
	if err == nil || errors.Is(err, app.ErrFindings) {
		t.Fatalf("want a configuration error, got %v", err)
	}
	for _, want := range []string{"customlint", "custom plugin", "cannot load plugins"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message %q lacks %q", err, want)
		}
	}
}

func TestACustomPluginLinterRunsThroughGolangciLintThatLoadsIt(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [customlint]\n  settings:\n    custom:\n      customlint:\n        type: module\n",
		"a.go":          "package m\n",
	})
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \"$1\" in\n--version) echo 'golangci-lint has version 2.15.0 built with go1.27 from x'; exit 0;;\nesac\n" +
		"echo '{\"Issues\":[{\"FromLinter\":\"customlint\",\"Text\":\"plugin finding\",\"Pos\":{\"Filename\":\"a.go\",\"Line\":1,\"Column\":1}}]}'\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	var out, errOut bytes.Buffer
	err := app.Lint([]string{"-no-cache", dir}, &out, &errOut)
	if !errors.Is(err, app.ErrFindings) {
		t.Fatalf("want findings, got %v: %s", err, errOut.String())
	}
	if !strings.Contains(out.String(), "plugin finding") {
		t.Fatalf("plugin finding not passed through: %q", out.String())
	}
}

func TestADelegatedV1ConfigCarriesNeitherRenamedNorRemovedLinters(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		".golangci.yml": "linters:\n  disable-all: true\n  enable:\n    - exportloopref\n    - gomnd\n    - gofumpt\n    - wrapcheck\nlinters-settings:\n  wrapcheck:\n    ignoreSigRegexps: ['(']\n",
		"a.go":          "package m\n",
	})
	bin := t.TempDir()
	script := `#!/bin/sh
all() { c=; while IFS= read -r l; do c="$c $l"; done < "$1"; }
case "$1" in
--version) echo 'golangci-lint has version 2.15.0 built with go1.27 from x'; exit 0;;
linters) echo '{"Enabled":[],"Disabled":[{"name":"wrapcheck"},{"name":"mnd"}]}'; exit 0;;
formatters) echo '{"Enabled":null,"Disabled":[{"name":"gofumpt"}]}'; exit 0;;
migrate)
  all "$3"
  case "$c" in
  *wrapcheck*) printf 'version: "2"\nlinters:\n  default: none\n  enable: [wrapcheck]\n  settings:\n    wrapcheck:\n      ignore-sig-regexps: ["("]\nformatters:\n  enable: [gofumpt]\n' > "$3";;
  *gomnd*) printf 'version: "2"\nlinters:\n  default: none\n  enable: [mnd]\n' > "$3";;
  *) printf 'version: "2"\nlinters:\n  default: none\n' > "$3";;
  esac
  exit 0;;
esac
all "$3"
case "$c" in *exportloopref*|*gomnd*) echo "Error: unknown linters" >&2; exit 3;; esac
case "$c" in *mnd*) echo "Error: mnd delegated" >&2; exit 3;; esac
case "$c" in *wrapcheck*) ;; *) echo "Error: wrapcheck lost" >&2; exit 3;; esac
case "$c" in *formatters*gofumpt*) ;; *) echo "Error: gofumpt lost" >&2; exit 3;; esac
echo '{"Issues":[{"FromLinter":"wrapcheck","Text":"delegated finding","Pos":{"Filename":"a.go","Line":1,"Column":1}}]}'
exit 1
`
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	var out, errOut bytes.Buffer
	err := app.Lint([]string{"-no-cache", "-typed-engine", "off", dir}, &out, &errOut)
	if !errors.Is(err, app.ErrFindings) {
		t.Fatalf("want findings, got %v: %s", err, errOut.String())
	}
	if !strings.Contains(out.String(), "delegated finding") {
		t.Fatalf("delegated finding lost: %q", out.String())
	}
}

func TestADelegatedV1ConfigNamingOnlyRemovedLintersRunsNothingDelegated(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		".golangci.yml": "linters:\n  enable:\n    - exportloopref\n",
		"a.go":          "package m\n",
	})
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \"$1\" in\n--version) echo 'golangci-lint has version 2.15.0 built with go1.27 from x'; exit 0;;\n" +
		"migrate) printf 'version: \"2\"\\nlinters:\\n  default: none\\n' > \"$3\"; exit 0;;\n" +
		"linters) echo '{\"Enabled\":[],\"Disabled\":[{\"name\":\"bodyclose\"}]}'; exit 0;;\nformatters) echo '{\"Enabled\":null,\"Disabled\":[]}'; exit 0;;\nesac\n" +
		"echo 'level=error msg=\"Running error: no linters enabled\"' >&2; exit 3\n"
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	var out, errOut bytes.Buffer
	if err := app.Lint([]string{"-no-cache", "-typed-engine", "off", dir}, &out, &errOut); err != nil {
		t.Fatalf("want a clean run, got %v: %s", err, errOut.String())
	}
}

func TestADelegatedIssueWithALineRangePrintsEveryLineOfIt(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [customlint]\n  settings:\n    custom:\n      customlint:\n        type: module\n",
		"a.go":          "package m\n\nfunc F() {\n}\n",
	})
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \"$1\" in\n--version) echo 'golangci-lint has version 2.15.0 built with go1.27 from x'; exit 0;;\nesac\n" +
		"echo '{\"Issues\":[{\"FromLinter\":\"customlint\",\"Text\":\"spans\",\"Pos\":{\"Filename\":\"a.go\",\"Line\":3,\"Column\":1},\"LineRange\":{\"From\":3,\"To\":4}}]}'\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	if err := app.Lint([]string{"-no-cache", "."}, &out, &errOut); !errors.Is(err, app.ErrFindings) {
		t.Fatalf("want findings, got %v: %s", err, errOut.String())
	}
	if want := "a.go:3:1: spans (customlint)\nfunc F() {\n}\n"; !strings.HasPrefix(out.String(), want) {
		t.Fatalf("got %q, want it to start with %q", out.String(), want)
	}
}
