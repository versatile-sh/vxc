// Package host runs upstream go/analysis linters under their golangci-lint names, reporting with golangci-lint's
// message text; the typed engine registers them next to its own analyzers.
package host

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	checkcompilerdirectives "4d63.com/gocheckcompilerdirectives/checkcompilerdirectives"
	checknoglobals "4d63.com/gochecknoglobals/checknoglobals"
	noinlineerr "github.com/AlwxSin/noinlineerr"
	errname "github.com/Antonboom/errname/pkg/analyzer"
	err113 "github.com/Djarvur/go-err113"
	"github.com/charithe/durationcheck"
	"github.com/golangci/asciicheck"
	printffuncname "github.com/golangci/go-printf-func-name/pkg/analyzer"
	"github.com/gordonklaus/ineffassign/pkg/ineffassign"
	forcetypeassert "github.com/gostaticanalysis/forcetypeassert"
	"github.com/ldez/exptostd"
	"github.com/maratori/testableexamples/pkg/testableexamples"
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
	arangolintLinter(),
	checked("asasalint", asasalintLinter),
	named("asciicheck", asciicheck.NewAnalyzer()),
	checked("bidichk", bidichkLinter),
	configurable("bodyclose", bodycloseLinter),
	canonicalheaderLinter(),
	clickhouselintLinter(),
	named("containedctx", containedctx.Analyzer),
	checked("decorder", decorderLinter),
	checked("dupword", dupwordLinter),
	named("contextcheck", contextcheck.NewAnalyzer(contextcheck.Configuration{})),
	checked("copyloopvar", copyloopvarLinter),
	configurable("dupl", duplLinter),
	checked("cyclop", cyclopLinter),
	named("durationcheck", durationcheck.Analyzer),
	configurable("embeddedstructfieldcheck", embeddedstructfieldcheckLinter),
	configurable("errcheck", errcheckLinter),
	checked("errchkjson", errchkjsonLinter),
	named("errname", errname.New()),
	gochecksumtypeLinter(),
	checked("godoclint", godoclintLinter),
	checked("errorlint", errorlinthost.Linter),
	checked("exhaustruct", exhaustructLinter),
	named("exptostd", exptostd.NewAnalyzer()),
	checked("exhaustive", exhaustiveLinter),
	checked("fatcontext", fatcontextLinter),
	checked("forbidigo", forbidigoLinter),
	checked("ginkgolinter", ginkgolinterLinter),
	configurable("funcorder", funcorderLinter),
	named("err113", err113.NewAnalyzer()),
	named("forcetypeassert", forcetypeassert.Analyzer),
	named("gochecknoglobals", checknoglobals.Analyzer()),
	named("noinlineerr", noinlineerr.NewAnalyzer()),
	named("gocheckcompilerdirectives", checkcompilerdirectives.Analyzer()),
	checked("goconst", goconstLinter),
	checked("gocritic", gocritichost.Linter),
	configurable("godox", godoxLinter),
	configurable("gocyclo", gocycloLinter),
	checked("godot", godotLinter),
	checked("funlen", funlenLinter),
	checked("gocognit", gocognitLinter),
	loose("gomoddirectives", gomoddirectivesLinter),
	loose("gomodguard", func(s typedapi.GomodguardSettings) (*analysis.Analyzer, error) { return gomodguardLinter(s), nil }),
	loose("gomodguard_v2", gomodguardV2Linter),
	named("goprintffuncname", printffuncname.Analyzer),
	checked("gosec", gosechost.Linter),
	ifaceLinter(),
	checked("importas", importasLinter),
	checked("inamedparam", inamedparamLinter),
	configurable("ineffassign", ineffassignLinter),
	configurable("iotamixing", iotamixingLinter),
	named("intrange", intrangeGated()),
	checked("ireturn", ireturnLinter),
	checked("makezero", makezeroLinter),
	named("mirror", mirrorAnalyzer()),
	loggercheckLinter(),
	checked("interfacebloat", interfacebloatLinter),
	checked("maintidx", maintidxLinter),
	checked("misspell", misspellLinter),
	checked("mnd", mndLinter),
	checked("modernize", modernizeLinter),
	checked("nakedret", nakedretLinter),
	checked("nestif", nestifLinter),
	named("nilerr", nilerr.Analyzer),
	named("nilnesserr", nilnesserrAnalyzer()),
	checked("nilnil", nilnilLinter),
	configurable("nlreturn", nlreturnLinter),
	named("noctx", noctx.Analyzer),
	named("nosprintfhostport", hostport.Analyzer),
	promlinterLinter(),
	spancheckLinter(),
	checked("paralleltest", paralleltestLinter),
	checked("perfsprint", perfsprintLinter),
	configurable("prealloc", preallocLinter),
	configurable("predeclared", predeclaredLinter),
	configurable("protogetter", protogetterLinter),
	checked("reassign", reassignLinter),
	configurable("recvcheck", recvcheckLinter),
	checked("revive", revivehost.Linter),
	configurable("rowserrcheck", rowserrcheckLinter),
	named("sqlclosecheck", sqlclosecheck.NewAnalyzer()),
	configurable("tagalign", tagalignLinter),
	named("testableexamples", testableexamples.NewAnalyzer()),
	checked("testifylint", testifylintLinter),
	checked("testpackage", testpackageLinter),
	checked("thelper", thelperLinter),
	named("tparallel", tparallel.Analyzer),
	configurable("unconvert", unconvertLinter),
	configurable("unparam", unparamLinter),
	configurable("unqueryvet", unqueryvetLinter),
	configurable("unused", unusedLinter),
	checked("usestdlibvars", usestdlibvarsLinter),
	checked("usetesting", usetestingLinter),
	checked("varnamelen", varnamelenLinter),
	named("wastedassign", wastedassign.Analyzer),
	checked("whitespace", whitespaceLinter),
	configurable("wsl", wslLinter),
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
