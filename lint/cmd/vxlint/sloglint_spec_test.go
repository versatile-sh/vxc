package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
	"github.com/versatile-sh/vxc/lint/rules/slogstyle/spectest"
)

type vxFinding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Col     int    `json:"col"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

func runVxlint(t *testing.T, caseDir string) (stdout string, exit int, stderr string) {
	t.Helper()
	t.Chdir(spectest.Materialise(t, caseDir))
	var out, errOut bytes.Buffer
	code := app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-workers", "2", "-format", "json", "./..."}, &out, &errOut)
	var found []vxFinding
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("vxlint json: %v\n%s", err, out.String())
		}
	}
	var b strings.Builder
	for _, f := range found {
		if f.Col == 0 {
			fmt.Fprintf(&b, "%s:%d: %s (%s)\n", filepath.ToSlash(f.File), f.Line, f.Message, f.Rule)
		} else {
			fmt.Fprintf(&b, "%s:%d:%d: %s (%s)\n", filepath.ToSlash(f.File), f.Line, f.Col, f.Message, f.Rule)
		}
	}
	if code == 2 {
		code = 3
	}
	return b.String(), code, errOut.String()
}

const (
	settingsError = "#519: a settings error runs sloglint with its defaults instead of failing the run with exit 3"
	loadError     = "#334: a package that does not load is a vxlint error, where golangci-lint prints only typecheck issues"
	generated     = "#475: exclusions.generated lax and strict are not read yet"
	samePosition  = "#518: findings at one position are sorted by message instead of keeping the analyzer's order"
)

func TestSloglintSpecThroughVxlint(t *testing.T) {
	pipelineDivergences := map[string]string{
		"17-mixed-yes":                        settingsError,
		"18-mixed-string-no":                  settingsError,
		"20-mixed-list":                       settingsError,
		"21-mixed-map":                        settingsError,
		"28-kv-only-yes":                      settingsError,
		"33-kv-and-attr-only":                 settingsError,
		"40-no-global-bad":                    settingsError,
		"41-no-global-upper":                  settingsError,
		"42-no-global-true":                   settingsError,
		"43-no-global-int":                    settingsError,
		"44-no-global-list":                   settingsError,
		"48-context-bad":                      settingsError,
		"50-context-true":                     settingsError,
		"56-static-msg-yes":                   settingsError,
		"60-msg-style-bad":                    settingsError,
		"61-msg-style-upper":                  settingsError,
		"68-no-raw-keys-yes":                  settingsError,
		"74-key-naming-bad":                   settingsError,
		"75-key-naming-upper":                 settingsError,
		"83-forbidden-keys-map":               settingsError,
		"94-args-sep-yes":                     settingsError,
		"111-custom-funcs-bad-pos":            settingsError,
		"115-custom-funcs-x-exp-slog-missing": loadError,
		"130-syntax-error":                    loadError,
		"131-type-error":                      loadError,
		"132-unresolved-slog":                 loadError,
		"178-type-error-other-package":        loadError,
		"124-generated-lax":                   generated,
		"125-generated-strict":                generated,
		"88-allowed-and-forbidden":            samePosition,
		"89-allowed-with-raw-keys":            samePosition,
		"118-call-shapes-all":                 samePosition,
		"119-import-alias":                    samePosition,
		"120-import-dot":                      samePosition,
		"121-go-1-20-module":                  samePosition,
		"122-positions":                       samePosition,
		"123-generated-disable":               samePosition,
		"126-nolint":                          samePosition,
		"127-tests-default":                   samePosition,
		"128-tests-false":                     samePosition,
		"129-build-tags":                      samePosition,
		"136-ordering":                        samePosition,
		"137-vendored-dirs":                   samePosition,
		"138-line-directive":                  samePosition,
		"141-groups":                          samePosition,
		"147-combined-order":                  samePosition,
		"148-combined-attr-only":              samePosition,
		"153-mixed-positions-kv-only":         samePosition,
		"165-args-sep-three":                  samePosition,
		"195-shapes-from-goroot":              samePosition,
	}
	spectest.Score(t, "../../rules/slogstyle/testdata/spec", runVxlint, pipelineDivergences)
}
