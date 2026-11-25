// Package host runs upstream go/analysis linters under their golangci-lint names, reporting with golangci-lint's
// message text; the typed engine registers them next to its own analyzers.
package host

import (
	"fmt"
	"strconv"

	errname "github.com/Antonboom/errname/pkg/analyzer"
	"github.com/charithe/durationcheck"
	"github.com/golangci/asciicheck"
	printffuncname "github.com/golangci/go-printf-func-name/pkg/analyzer"
	"github.com/gordonklaus/ineffassign/pkg/ineffassign"
	"github.com/gostaticanalysis/nilerr"
	"github.com/sanposhiho/wastedassign/v2"
	"github.com/sivchari/containedctx"
	hostport "github.com/stbenjam/no-sprintf-host-port/pkg/analyzer"
	"github.com/timakin/bodyclose/passes/bodyclose"
	"golang.org/x/tools/go/analysis"

	errorlinthost "github.com/versatile-sh/vxc/lint/host/errorlint"
	gocritichost "github.com/versatile-sh/vxc/lint/host/gocritic"
	gosechost "github.com/versatile-sh/vxc/lint/host/gosec"
	revivehost "github.com/versatile-sh/vxc/lint/host/revive"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Linter is one hosted golangci-lint linter: the analyzer with golangci-lint's default settings and, when the linter
// has settings, Configure building it from its linters.settings entry.
type Linter struct {
	Name      string
	Analyzer  *analysis.Analyzer
	Configure func(settings map[string]any) (*analysis.Analyzer, error)
}

// Linters lists every hosted linter, by golangci-lint name.
var Linters = []Linter{
	named("asciicheck", asciicheck.NewAnalyzer()),
	configurable("bodyclose", bodycloseLinter),
	named("containedctx", containedctx.Analyzer),
	checked("copyloopvar", copyloopvarLinter),
	named("durationcheck", durationcheck.Analyzer),
	configurable("errcheck", errcheckLinter),
	named("errname", errname.New()),
	checked("errorlint", errorlinthost.Linter),
	checked("forbidigo", forbidigoLinter),
	checked("gocritic", gocritichost.Linter),
	named("goprintffuncname", printffuncname.Analyzer),
	checked("gosec", gosechost.Linter),
	configurable("ineffassign", ineffassignLinter),
	checked("misspell", misspellLinter),
	checked("modernize", modernizeLinter),
	checked("nakedret", nakedretLinter),
	named("nilerr", nilerr.Analyzer),
	named("nosprintfhostport", hostport.Analyzer),
	checked("revive", revivehost.Linter),
	configurable("unconvert", unconvertLinter),
	configurable("unparam", unparamLinter),
	configurable("unused", unusedLinter),
	checked("usestdlibvars", usestdlibvarsLinter),
	named("wastedassign", wastedassign.Analyzer),
	checked("whitespace", whitespaceLinter),
}

func bodycloseLinter(s typedapi.BodycloseSettings) *analysis.Analyzer {
	if err := bodyclose.Analyzer.Flags.Set("check-consumption", strconv.FormatBool(s.CheckConsumption)); err != nil {
		panic(err)
	}
	return bodyclose.Analyzer
}

func named(name string, a *analysis.Analyzer) Linter {
	if a.Name != name {
		c := *a
		c.Name = name
		a = &c
	}
	return Linter{Name: name, Analyzer: a}
}

func configurable[S any](name string, build func(S) *analysis.Analyzer) Linter {
	return checked(name, func(s S) (*analysis.Analyzer, error) { return build(s), nil })
}

func checked[S any](name string, build func(S) (*analysis.Analyzer, error)) Linter {
	var zero S
	def, err := build(zero)
	if err != nil {
		panic(fmt.Sprintf("%s: default settings: %v", name, err))
	}
	return Linter{Name: name, Analyzer: def, Configure: func(m map[string]any) (*analysis.Analyzer, error) {
		s, err := typedapi.DecodeSettings[S](name, m)
		if err != nil {
			return nil, err
		}
		a, err := build(s)
		if err != nil {
			return nil, fmt.Errorf("%s settings: %w", name, err)
		}
		return a, nil
	}}
}

func ineffassignLinter(s typedapi.IneffassignSettings) *analysis.Analyzer {
	if err := ineffassign.Analyzer.Flags.Set("check-escaping-errors", strconv.FormatBool(s.CheckEscapingErrors)); err != nil {
		panic(err)
	}
	return ineffassign.Analyzer
}
