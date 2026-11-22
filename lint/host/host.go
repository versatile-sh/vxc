// Package host runs upstream go/analysis linters under their golangci-lint names, reporting with golangci-lint's
// message text; the typed engine registers them next to its own analyzers.
package host

import (
	"bytes"
	"encoding/json"
	"fmt"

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
	named("bodyclose", bodyclose.Analyzer),
	named("containedctx", containedctx.Analyzer),
	named("durationcheck", durationcheck.Analyzer),
	configurable("errcheck", errcheckLinter),
	named("errname", errname.New()),
	named("goprintffuncname", printffuncname.Analyzer),
	named("ineffassign", ineffassign.Analyzer),
	checked("misspell", misspellLinter),
	named("nilerr", nilerr.Analyzer),
	named("nosprintfhostport", hostport.Analyzer),
	configurable("unconvert", unconvertLinter),
	configurable("unparam", unparamLinter),
	configurable("unused", unusedLinter),
	named("wastedassign", wastedassign.Analyzer),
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
		var s S
		if err := decode(m, &s); err != nil {
			return nil, fmt.Errorf("%s settings: %w", name, err)
		}
		a, err := build(s)
		if err != nil {
			return nil, fmt.Errorf("%s settings: %w", name, err)
		}
		return a, nil
	}}
}

func decode(m map[string]any, into any) error {
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(into)
}
