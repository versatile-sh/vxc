// Package host runs upstream go/analysis linters under their golangci-lint names, reporting with golangci-lint's
// message text; the typed engine registers them next to its own analyzers.
package host

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	checkcompilerdirectives "4d63.com/gocheckcompilerdirectives/checkcompilerdirectives"
	errname "github.com/Antonboom/errname/pkg/analyzer"
	"github.com/charithe/durationcheck"
	"github.com/golangci/asciicheck"
	printffuncname "github.com/golangci/go-printf-func-name/pkg/analyzer"
	"github.com/gordonklaus/ineffassign/pkg/ineffassign"
	"github.com/sanposhiho/wastedassign/v2"
	hostport "github.com/stbenjam/no-sprintf-host-port/pkg/analyzer"
	"golang.org/x/tools/go/analysis"

	errorlinthost "github.com/versatile-sh/vxc/lint/host/errorlint"
	gocritichost "github.com/versatile-sh/vxc/lint/host/gocritic"
	gosechost "github.com/versatile-sh/vxc/lint/host/gosec"
	"github.com/versatile-sh/vxc/lint/host/internal/shared"
	"github.com/versatile-sh/vxc/lint/host/internal/upstream/ckaznocha/intrange"
	"github.com/versatile-sh/vxc/lint/host/internal/upstream/gostaticanalysis/nilerr"
	"github.com/versatile-sh/vxc/lint/host/internal/upstream/kkHAIKE/contextcheck"
	"github.com/versatile-sh/vxc/lint/host/internal/upstream/moricho/tparallel"
	sqlclosecheck "github.com/versatile-sh/vxc/lint/host/internal/upstream/ryanrolds/sqlclosecheck/pkg/analyzer"
	"github.com/versatile-sh/vxc/lint/host/internal/upstream/sivchari/containedctx"
	"github.com/versatile-sh/vxc/lint/host/internal/upstream/sonatard/noctx"
	"github.com/versatile-sh/vxc/lint/host/internal/upstream/timakin/bodyclose/passes/bodyclose"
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

// SetWorkdir sets the directory dupl and goconst name the other copy of a duplicate relative to; empty means the process working directory.
func SetWorkdir(dir string) { shared.Workdir = dir }

// Linters lists every hosted linter, by golangci-lint name.
var Linters = []Linter{
	checked("asasalint", asasalintLinter),
	named("asciicheck", asciicheck.NewAnalyzer()),
	checked("bidichk", bidichkLinter),
	configurable("bodyclose", bodycloseLinter),
	named("containedctx", containedctx.Analyzer),
	named("contextcheck", contextcheck.NewAnalyzer(contextcheck.Configuration{})),
	checked("copyloopvar", copyloopvarLinter),
	configurable("dupl", duplLinter),
	named("durationcheck", durationcheck.Analyzer),
	configurable("errcheck", errcheckLinter),
	checked("errchkjson", errchkjsonLinter),
	named("errname", errname.New()),
	checked("errorlint", errorlinthost.Linter),
	checked("fatcontext", fatcontextLinter),
	checked("forbidigo", forbidigoLinter),
	named("gocheckcompilerdirectives", checkcompilerdirectives.Analyzer()),
	checked("goconst", goconstLinter),
	checked("gocritic", gocritichost.Linter),
	configurable("gocyclo", gocycloLinter),
	checked("godot", godotLinter),
	named("goprintffuncname", printffuncname.Analyzer),
	checked("gosec", gosechost.Linter),
	checked("importas", importasLinter),
	configurable("ineffassign", ineffassignLinter),
	named("intrange", intrangeGated()),
	checked("makezero", makezeroLinter),
	named("mirror", mirrorAnalyzer()),
	checked("misspell", misspellLinter),
	checked("modernize", modernizeLinter),
	checked("nakedret", nakedretLinter),
	named("nilerr", nilerr.Analyzer),
	checked("nilnil", nilnilLinter),
	named("noctx", noctx.Analyzer),
	named("nosprintfhostport", hostport.Analyzer),
	checked("perfsprint", perfsprintLinter),
	configurable("prealloc", preallocLinter),
	configurable("predeclared", predeclaredLinter),
	checked("reassign", reassignLinter),
	checked("revive", revivehost.Linter),
	configurable("rowserrcheck", rowserrcheckLinter),
	named("sqlclosecheck", sqlclosecheck.NewAnalyzer()),
	checked("testifylint", testifylintLinter),
	checked("thelper", thelperLinter),
	named("tparallel", tparallel.Analyzer),
	configurable("unconvert", unconvertLinter),
	configurable("unparam", unparamLinter),
	configurable("unused", unusedLinter),
	checked("usestdlibvars", usestdlibvarsLinter),
	checked("usetesting", usetestingLinter),
	named("wastedassign", wastedassign.Analyzer),
	checked("whitespace", whitespaceLinter),
}

func bodycloseLinter(s typedapi.BodycloseSettings) *analysis.Analyzer {
	if err := bodyclose.Analyzer.Flags.Set("check-consumption", strconv.FormatBool(s.CheckConsumption)); err != nil {
		panic(err)
	}
	return bodyclose.Analyzer
}

func intrangeGated() *analysis.Analyzer {
	a := *intrange.Analyzer
	run := a.Run
	a.Run = func(pass *analysis.Pass) (any, error) {
		if pass.Module != nil && goMinor(pass.Module.GoVersion) < 22 {
			return nil, nil
		}
		return run(pass)
	}
	return &a
}

func goMinor(version string) int {
	parts := strings.Split(version, ".")
	if len(parts) < 2 || parts[0] != "1" {
		return math.MaxInt
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return math.MaxInt
	}
	return minor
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
