package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var recordLoadErrors = flag.Bool("record", false, "run golangci-lint 2.15.0 from PATH on every load-error config, golangci-lint migrate first on a version 1 one, and rewrite testdata/loaderrors.json")

const unformatted = "package m\n\nvar a=[][]int{[]int{1}}\n\nfunc F(b bool) bool { return b == true }\n"

const severitySource = "package m\n\nvar unusedVar = 1\n\nfunc F(b bool) bool { return b == true }\n"

const loadErrorsGolden = "testdata/loaderrors.json"

type loadErrorCase struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Config string `json:"config"`
	Go     string `json:"go,omitempty"`
	Exit   int    `json:"exit"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

var loadErrorCases = []loadErrorCase{
	{Name: "disabled-linters", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  settings:\n    dupl:\n      threshold: nope\n    gosec:\n      concurrency: [1]\n"},
	{Name: "enabled-linter", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl:\n      threshold: nope\n"},
	{Name: "delegated-linter", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [wrapcheck]\n  settings:\n    wrapcheck:\n      report-internal-errors: sometimes\n"},
	{Name: "linters-and-formatters", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl:\n      threshold: nope\nformatters:\n  enable: [gofmt]\n  settings:\n    gofmt:\n      rewrite-rules: [x]\n    golines:\n      max-len: wide\n"},
	{Name: "dotted-root-key", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\nlinters.settings.dupl.threshold: nope\n"},
	{Name: "dotted-settings-key", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl.threshold: nope\n"},
	{Name: "dotted-key-over-nested", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl:\n      threshold: 5\nlinters.settings.dupl.threshold: nope\n"},
	{Name: "nested-under-dotted-key", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl:\n      threshold: nope\nlinters.settings.dupl.threshold: 5\n"},
	{Name: "upper-case-keys", File: ".golangci.yml", Config: "VERSION: \"2\"\nLINTERS:\n  DEFAULT: none\n  ENABLE: [errcheck]\n  SETTINGS:\n    DUPL:\n      THRESHOLD: nope\n"},
	{Name: "upper-case-twin-wins", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl:\n      threshold: 5\n    DUPL:\n      threshold: nope\n"},
	{Name: "lower-case-twin-loses", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl:\n      threshold: nope\n    DUPL:\n      threshold: 5\n"},
	{Name: "nested-list-item", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    errcheck:\n      exclude-functions: [[a]]\n    exhaustive:\n      check: [{a: b}]\n"},
	{Name: "settings-not-a-mapping", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings: 5\n"},
	{Name: "linter-not-a-mapping", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl: 5\n    lll: [a]\n"},
	{Name: "linters-not-a-mapping", File: ".golangci.yml", Config: "version: \"2\"\nlinters: 7\n"},
	{Name: "formatters-not-a-mapping", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\nformatters: 5\n"},
	{Name: "formatter-settings-not-a-mapping", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\nformatters:\n  settings: x\n"},
	{Name: "forbidigo-string-pattern", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [forbidigo]\n  settings:\n    forbidigo:\n      forbid:\n        - pattern: a\n        - ^x$\n"},
	{Name: "depguard-deny-strings", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [depguard]\n  settings:\n    depguard:\n      rules:\n        r: {deny: [x]}\n"},
	{Name: "depguard-rules-list", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [depguard]\n  settings:\n    depguard:\n      rules: [a]\n"},
	{Name: "depguard-rule-string", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [depguard]\n  settings:\n    depguard:\n      rules:\n        r: text\n"},
	{Name: "grouper-word-for-bool", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [grouper]\n  settings:\n    grouper:\n      var-require-single-var: yes\n"},
	{Name: "dogsled-word-for-int", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [dogsled]\n  settings:\n    dogsled:\n      max-blank-identifiers: abc\n"},
	{Name: "nonamedreturns-word-for-bool", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [nonamedreturns]\n  settings:\n    nonamedreturns:\n      report-error-in-defer: yes\n"},
	{Name: "wsl_v5-word-for-int", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [wsl_v5]\n  settings:\n    wsl_v5:\n      branch-max-lines: \"x\"\n"},
	{Name: "tagliatelle-rules-list", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [tagliatelle]\n  settings:\n    tagliatelle:\n      case:\n        rules: [json]\n"},
	{Name: "exhaustruct_v5-word-for-bool", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [exhaustruct_v5]\n  settings:\n    exhaustruct_v5:\n      explicit-mode: 'yes'\n"},
	{Name: "exhaustruct_v5-mapping-for-list", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [exhaustruct_v5]\n  settings:\n    exhaustruct_v5:\n      ignore-patterns: {a: b}\n"},
	{Name: "toml", File: ".golangci.toml", Config: "version = \"2\"\n\n[linters]\ndefault = \"none\"\nenable = [\"errcheck\"]\n\n[linters.settings.dupl]\nthreshold = \"nope\"\n\n[linters.settings.lll]\nline-length = 2020-01-02\n"},
	{Name: "json", File: ".golangci.json", Config: "{\"version\": \"2\", \"linters\": {\"default\": \"none\", \"enable\": [\"errcheck\"], \"settings\": {\"dupl\": {\"threshold\": \"nope\"}, \"godot\": {\"period\": [true]}}}}\n"},
	{Name: "v1-values", File: ".golangci.yml", Config: "linters:\n  disable-all: true\n  enable: [errcheck]\nlinters-settings:\n  dupl:\n    threshold: nope\n  lll:\n    line-length: [1]\n  gofmt:\n    simplify: maybe\n"},
	{Name: "v1-settings-not-a-mapping", File: ".golangci.yml", Config: "linters:\n  disable-all: true\n  enable: [errcheck]\nlinters-settings: 5\n"},
	{Name: "v1-linter-not-a-mapping", File: ".golangci.yml", Config: "linters:\n  disable-all: true\n  enable: [errcheck]\nlinters-settings:\n  dupl: 5\n"},
	{Name: "v1-stylecheck-merged-into-staticcheck", File: ".golangci.yml", Config: "linters:\n  disable-all: true\n  enable: [errcheck]\nlinters-settings:\n  stylecheck:\n    checks: [ST1000, {a: b}]\n    initialisms: 7\n"},
	{Name: "v1-upper-case-keys", File: ".golangci.yml", Config: "LINTERS:\n  DISABLE-ALL: true\n  ENABLE: [errcheck]\nLINTERS-SETTINGS:\n  DUPL:\n    THRESHOLD: nope\n"},
	{Name: "v1-toml", File: ".golangci.toml", Config: "[linters]\ndisable-all = true\nenable = [\"errcheck\"]\n\n[linters-settings.dupl]\nthreshold = \"nope\"\n"},
	{Name: "v1-forbidigo-string-patterns-load", File: ".golangci.yml", Config: "linters:\n  disable-all: true\n  enable: [errcheck]\nlinters-settings:\n  forbidigo:\n    forbid:\n      - ^x$\n      - p: a\n        msg: b\n"},
	{Name: "v1-tagliatelle-override-rules-list", File: ".golangci.yml", Config: "linters:\n  disable-all: true\n  enable: [errcheck]\nlinters-settings:\n  tagliatelle:\n    case:\n      overrides:\n        - pkg: a\n          rules: [json]\n"},
	{Name: "json-numeric-version", File: ".golangci.json", Config: "{\"version\":2,\"linters\":{\"default\":\"none\",\"enable\":[\"errcheck\"],\"settings\":{\"dupl\":{\"threshold\":\"nope\",\"threshold\":5}}}}\n"},
	{Name: "json-upper-case-version", File: ".golangci.json", Config: "{\"VERSION\":\"2\",\"linters\":{\"default\":\"none\",\"enable\":[\"errcheck\"],\"settings\":{\"dupl\":{\"threshold\":\"nope\",\"threshold\":5}}}}\n"},
	{Name: "version-twin-in-another-case-wins", File: ".golangci.yml", Config: "version: \"1\"\nVersion: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl:\n      threshold: nope\n"},
	{Name: "whole-document", File: ".golangci.yml", Config: "version: \"2\"\nrun:\n  tests: nope\n  timeout: {}\n  concurrency: x\nissues:\n  max-same-issues: q\noutput:\n  sort-order: 5\nlinters:\n  default: none\n  enable: [errcheck]\n  exclusions:\n    rules: [{linters: 3, path: [1]}]\n  settings:\n    dupl:\n      threshold: nope\n"},
	{Name: "flag-bound-empty-mapping", File: ".golangci.yml", Config: "version: \"2\"\nrun:\n  tests: {}\n  build-tags: {}\nlinters:\n  default: none\n  enable: [errcheck]\n"},
	{Name: "gci-nested-sections-with-gofmt", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\nformatters:\n  enable: [gofmt]\n  settings:\n    gci:\n      sections: [[nested]]\n"},
	{Name: "v1-whole-document", File: ".golangci.yml", Config: "run:\n  tests: nope\nissues:\n  max-same-issues: q\nlinters:\n  disable-all: true\n  enable: [errcheck]\nlinters-settings:\n  gofmt:\n    simplify: nope\n"},
	{Name: "v1-whole-document-without-settings", File: ".golangci.yml", Config: "run:\n  tests: nope\nlinters:\n  disable-all: true\n  enable: [errcheck]\n"},
	{Name: "v1-rewritten-settings-load", File: ".golangci.yml", Config: "linters:\n  disable-all: true\n  enable: [errcheck]\nlinters-settings:\n  stylecheck:\n    checks: [ST1003]\n    initialisms: [ACL]\n  gosimple:\n    checks: [\"*\"]\n  staticcheck:\n    checks: [SA1000]\n  misspell:\n    ignore-words: [someword]\n  goconst:\n    ignore-tests: true\n  tagliatelle:\n    case:\n      overrides:\n        - pkg: a\n          rules: {json: snake}\n  gocritic:\n    settings:\n      ruleguard:\n        rules: \"${configDir}/r.go\"\n        debug: emptyStringTest\n"},
	{Name: "version-twins-with-a-refused-setting", File: ".golangci.yml", Config: "Version: \"1\"\nVERSION: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  settings:\n    dupl:\n      threshold: nope\n"},
	{Name: "formatters-enable-comma-list", File: ".golangci.yml", Go: unformatted, Config: "version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable: \"gofmt,goimports\"\n"},
	{Name: "formatters-enable-comma-list-toml", File: ".golangci.toml", Go: unformatted, Config: "version = \"2\"\n[linters]\ndefault = \"none\"\n[formatters]\nenable = \"gofmt,goimports\"\n"},
	{Name: "formatters-enable-comma-list-json", File: ".golangci.json", Go: unformatted, Config: "{\"version\": \"2\", \"linters\": {\"default\": \"none\"}, \"formatters\": {\"enable\": \"gofmt,goimports\"}}\n"},
	{Name: "formatters-enable-space-after-comma", File: ".golangci.yml", Go: unformatted, Config: "version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable: \"gofmt, goimports\"\n"},
	{Name: "formatters-enable-number", File: ".golangci.yml", Go: unformatted, Config: "version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable: 9\n"},
	{Name: "v2-empty-root-mappings", File: ".golangci.yml", Config: "version: \"2\"\nrun: {}\noutput: {}\nlinters: {}\nformatters: {}\nissues: {}\n"},
	{Name: "toml-local-date-time-in-a-message", File: ".golangci.toml", Config: "version = \"2\"\n[linters]\ndefault = \"none\"\nenable = [\"errcheck\"]\n[linters.settings.dupl]\nthreshold = 2020-01-01T03:00:00.050\n"},
	{Name: "toml-offset-date-times-in-a-message", File: ".golangci.toml", Config: "version = \"2\"\n[linters]\ndefault = \"none\"\nenable = [\"errcheck\"]\n[linters.settings.dupl]\nthreshold = 2020-01-01T03:00:00.050+00:00\n[linters.settings.lll]\nline-length = 2020-01-01T03:00:00.5-03:00\n[linters.settings.funlen]\nlines = 03:00:00.1000\n"},
	{Name: "json-duplicate-version-last-one", File: ".golangci.json", Config: "{\"version\": \"2\", \"version\": \"1\", \"linters\": {\"default\": \"none\", \"enable\": [\"errcheck\"]}}\n"},
	{Name: "version-1-declared", File: ".golangci.yml", Config: "version: \"1\"\nlinters:\n  default: none\n  enable: [errcheck]\n"},
	{Name: "version-1-with-a-refused-setting", File: ".golangci.yml", Config: "version: \"1\"\nlinters:\n  settings:\n    dupl:\n      threshold: nope\n"},
	{Name: "version-2-point-0", File: ".golangci.yml", Config: "version: \"2.0\"\nlinters:\n  default: none\n  enable: [errcheck]\n"},
	{Name: "dotted-root-key-without-version", File: ".golangci.yml", Config: "run.tests: nope\nlinters:\n  disable-all: true\n  enable: [errcheck]\n"},
	{Name: "v1-staticcheck-without-checks", File: ".golangci.yml", Go: unformatted, Config: "linters:\n  disable-all: true\n  enable: [staticcheck]\nlinters-settings:\n  staticcheck:\n    checks: []\n"},
	{Name: "v1-stylecheck-initialisms-without-checks", File: ".golangci.yml", Go: unformatted, Config: "linters:\n  disable-all: true\n  enable: [staticcheck]\nlinters-settings:\n  stylecheck:\n    initialisms: [ACL]\n"},
	{Name: "v1-output-defaults", File: ".golangci.yml", Go: unformatted, Config: "linters:\n  disable-all: true\n  enable: [staticcheck, unused]\n"},
	{Name: "v1-output-text-format", File: ".golangci.yml", Go: unformatted, Config: "linters:\n  disable-all: true\n  enable: [staticcheck, unused]\noutput:\n  formats:\n    - format: line-number\n  print-issued-lines: false\n  sort-order: [file]\n"},
	{Name: "v1-whole-document-empty-mapping", File: ".golangci.yml", Config: "run:\n  tests: {}\n  timeout: []\nlinters-settings:\n  dupl:\n    threshold: x\nissues:\n  max-issues-per-linter: z\n"},
	{Name: "v1-whole-document-empty-mapping-toml", File: ".golangci.toml", Config: "[run]\ntests = {}\ntimeout = []\n[linters-settings.dupl]\nthreshold = \"x\"\n[issues]\nmax-issues-per-linter = \"z\"\n"},
	{Name: "v1-whole-document-empty-mapping-json", File: ".golangci.json", Config: "{\"run\": {\"tests\": {}, \"timeout\": []}, \"linters-settings\": {\"dupl\": {\"threshold\": \"x\"}}, \"issues\": {\"max-issues-per-linter\": \"z\"}}\n"},
	{Name: "v2-modules-download-mode", File: ".golangci.yml", Config: "version: \"2\"\nrun:\n  modules-download-mode: nope\nlinters:\n  default: none\n  enable: [errcheck]\nformatters:\n  enable: [bogus]\n"},
	{Name: "v2-sort-order-repeated", File: ".golangci.yml", Config: "version: \"2\"\noutput:\n  sort-order: [file, file]\nlinters:\n  default: none\n  enable: [errcheck]\n"},
	{Name: "v2-relative-path-mode", File: ".golangci.yml", Config: "version: \"2\"\nrun:\n  relative-path-mode: zz\nlinters:\n  default: none\n  enable: [errcheck]\n"},
	{Name: "v2-exclusion-rule-regex", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  exclusions:\n    rules: [{path: \"(\", linters: [errcheck]}]\n"},
	{Name: "v2-exclusion-rule-one-condition", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  exclusions:\n    rules: [{linters: [errcheck]}]\n"},
	{Name: "v2-exclusion-preset", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  exclusions:\n    presets: [x]\n"},
	{Name: "v2-severity-rule-without-default", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\nseverity:\n  rules: [{linters: [errcheck], severity: low}]\n"},
	{Name: "v2-severity-rule-without-severity", File: ".golangci.yml", Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\nseverity:\n  default: low\n  rules: [{linters: [errcheck]}]\n"},
	{Name: "v2-disable-comma-list-with-a-space", File: ".golangci.yml", Go: "package m\n\nimport \"os\"\n\nfunc F() { os.Open(\"x\") }\n", Config: "version: \"2\"\nlinters:\n  disable: \"errcheck, govet\"\n"},
	{Name: "v2-disable-comma-list-with-a-space-toml", File: ".golangci.toml", Config: "version = \"2\"\n[linters]\ndefault = \"none\"\nenable = [\"errcheck\"]\ndisable = \"errcheck, govet\"\n"},
	{Name: "v2-unknown-linters", File: ".golangci.json", Config: "{\"version\": \"2\", \"linters\": {\"enable\": [\"nosuch\", \"errcheck\"], \"disable\": [\"bogus\"]}}\n"},
	{Name: "version-true", File: ".golangci.yml", Config: "version: true\nlinters:\n  default: none\n  enable: [errcheck]\n"},
	{Name: "version-false-json", File: ".golangci.json", Config: "{\"version\": false, \"linters\": {\"default\": \"none\", \"enable\": [\"errcheck\"]}}\n"},
	{Name: "version-true-toml", File: ".golangci.toml", Config: "version = true\n[linters]\ndefault = \"none\"\nenable = [\"errcheck\"]\n"},
	{Name: "v1-output-severity-sort", File: ".golangci.yml", Go: severitySource, Config: "linters:\n  disable-all: true\n  enable: [staticcheck, unused]\nseverity:\n  default-severity: low\n  rules:\n    - linters: [unused]\n      severity: medium\n    - linters: [staticcheck]\n      severity: high\noutput:\n  sort-results: true\n  sort-order: [severity]\n"},
	{Name: "v1-output-sort-by-equal-severity", File: ".golangci.yml", Go: severitySource, Config: "linters:\n  disable-all: true\n  enable: [staticcheck, unused]\noutput:\n  sort-results: true\n  sort-order: [severity]\n"},
	{Name: "v1-output-tab-format", File: ".golangci.yml", Go: unformatted, Config: "linters:\n  disable-all: true\n  enable: [staticcheck, unused]\noutput:\n  formats:\n    - format: tab\n  print-linter-name: false\n"},
	{Name: "v1-output-junit-xml-extended", File: ".golangci.yml", Go: unformatted, Config: "linters:\n  disable-all: true\n  enable: [staticcheck, unused]\noutput:\n  formats:\n    - format: junit-xml-extended\n"},
	{Name: "v2-exclusion-rule-ignored-dotted-key", File: ".golangci.yml", Go: unformatted, Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  exclusions:\n    rules:\n      - linters: [errcheck]\n        path: foo\n        path.ignore: shallow\nformatters:\n  enable: [gofmt]\n"},
	{Name: "v2-severity-rule-ignored-dotted-key", File: ".golangci.yml", Go: unformatted, Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\nseverity:\n  default: error\n  rules:\n    - linters: [errcheck]\n      severity: warning\n      severity.ignore: shallow\nformatters:\n  enable: [gofmt]\n"},
	{Name: "v2-exclusion-rule-exact-name-wins", File: ".golangci.yml", Go: unformatted, Config: "version: \"2\"\nlinters:\n  default: none\n  enable: [errcheck]\n  exclusions:\n    rules:\n      - linters: [errcheck]\n        path: \"^generated\"\n        Path: \"[\"\nformatters:\n  enable: [gofmt]\n"},
	{Name: "v1-empty-root-mappings", File: ".golangci.yml", Config: "run: {}\noutput: {}\nlinters: {}\nlinters-settings: {}\nissues: {}\n"}}

func loadErrorTree(t *testing.T, c loadErrorCase) string {
	t.Helper()
	dir := t.TempDir()
	src := c.Go
	if src == "" {
		src = "package m\n"
	}
	for name, body := range map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n", "a.go": src, c.File: c.Config} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestGolangciLoadErrorsMatchByteForByte(t *testing.T) {
	if *recordLoadErrors {
		recordLoadErrorCases(t)
	}
	data, err := os.ReadFile(loadErrorsGolden)
	if err != nil {
		t.Fatalf("%v: record it with go test . -run TestGolangciLoadErrorsMatchByteForByte -record, golangci-lint 2.15.0 on PATH", err)
	}
	var golden []loadErrorCase
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	for _, c := range loadErrorCases {
		i := slices.IndexFunc(golden, func(g loadErrorCase) bool { return g.Name == c.Name })
		if i < 0 || golden[i].Config != c.Config || golden[i].File != c.File || golden[i].Go != c.Go {
			t.Fatalf("%s: the recording is stale; rerun with -record", c.Name)
		}
		want := golden[i]
		t.Run(c.Name, func(t *testing.T) {
			code, stdout, stderr := runVxlintOn(t, c)
			if code != want.Exit || stdout != want.Stdout || stderr != want.Stderr {
				t.Errorf("golangci-lint 2.15.0 exits %d with\n%s\n%s\nvxlint exits %d with\n%s\n%s", want.Exit, want.Stdout, want.Stderr, code, stdout, stderr)
			}
		})
	}
}

func runVxlintOn(t *testing.T, c loadErrorCase) (int, string, string) {
	t.Helper()
	return runVxlintOnWith(t, c, func(string) {})
}

func runVxlintOnWith(t *testing.T, c loadErrorCase, prepare func(dir string)) (int, string, string) {
	t.Helper()
	dir := loadErrorTree(t, c)
	prepare(dir)
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	code := tool().Main("vxlint", []string{"-delegate=false", "."}, &out, &errOut)
	return code, out.String(), errOut.String()
}

func peerRunner(t *testing.T) func(dir string, args ...string) (int, string, string) {
	t.Helper()
	bin, err := exec.LookPath("golangci-lint")
	if err != nil {
		t.Fatal(err)
	}
	version, err := exec.Command(bin, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("version 2.15.0 ")) {
		t.Fatalf("-record needs golangci-lint 2.15.0 on PATH, got %q %v", version, err)
	}
	cache := t.TempDir()
	return func(dir string, args ...string) (int, string, string) {
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOLANGCI_LINT_CACHE="+cache, "NO_COLOR=1")
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if ee := (*exec.ExitError)(nil); errors.As(err, &ee) {
			return ee.ExitCode(), stdout.String(), stderr.String()
		}
		if err != nil {
			t.Fatal(err)
		}
		return 0, stdout.String(), stderr.String()
	}
}

func recordLoadErrorCases(t *testing.T) {
	t.Helper()
	peer := peerRunner(t)
	var out []loadErrorCase
	for _, c := range loadErrorCases {
		dir := loadErrorTree(t, c)
		if strings.HasPrefix(c.Name, "v1-") {
			c.Exit, c.Stdout, c.Stderr = peer(dir, "migrate")
		}
		if c.Exit == 0 {
			c.Exit, c.Stdout, c.Stderr = peer(dir, "run", "./...")
		}
		out = append(out, c)
	}
	data, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(loadErrorsGolden, append(data, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
}
