package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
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

var configPrefix = regexp.MustCompile(`(?m)^\.golangci\.yml:\d+: `)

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
	return b.String(), code, configPrefix.ReplaceAllString(errOut.String(), "")
}

const (
	loadError    = "#334: a package that does not load is a vxlint error, where golangci-lint prints only typecheck issues"
	unstableSort = "#518: golangci-lint's sort is unstable across the files of one package; vxlint keeps emission order"
)

func TestSloglintSpecThroughVxlint(t *testing.T) {
	pipelineDivergences := map[string]string{
		"178-type-error-other-package": loadError,
		"136-ordering":                 unstableSort,
	}
	spectest.Score(t, "../../rules/slogstyle/testdata/spec", runVxlint, pipelineDivergences)
}
