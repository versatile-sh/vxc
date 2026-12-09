// Package vet is the analyzer set of go test's vet step: vxc's ports of the go vet passes, and the x/tools copylocks,
// printf and unsafeptr passes not yet ported; it links none of the hosted linters.
package vet

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/copylock"
	"golang.org/x/tools/go/analysis/passes/printf"
	"golang.org/x/tools/go/analysis/passes/unsafeptr"

	"github.com/versatile-sh/vxc/lint/typed/analyzer"
	"github.com/versatile-sh/vxc/lint/typed/native/appends"
	"github.com/versatile-sh/vxc/lint/typed/native/asmdecl"
	"github.com/versatile-sh/vxc/lint/typed/native/assign"
	"github.com/versatile-sh/vxc/lint/typed/native/atomic"
	"github.com/versatile-sh/vxc/lint/typed/native/bools"
	"github.com/versatile-sh/vxc/lint/typed/native/buildtag"
	"github.com/versatile-sh/vxc/lint/typed/native/cgocall"
	"github.com/versatile-sh/vxc/lint/typed/native/composite"
	"github.com/versatile-sh/vxc/lint/typed/native/defers"
	"github.com/versatile-sh/vxc/lint/typed/native/directive"
	"github.com/versatile-sh/vxc/lint/typed/native/errorsas"
	"github.com/versatile-sh/vxc/lint/typed/native/framepointer"
	"github.com/versatile-sh/vxc/lint/typed/native/hostport"
	"github.com/versatile-sh/vxc/lint/typed/native/httpresponse"
	"github.com/versatile-sh/vxc/lint/typed/native/ifaceassert"
	"github.com/versatile-sh/vxc/lint/typed/native/loopclosure"
	"github.com/versatile-sh/vxc/lint/typed/native/lostcancel"
	"github.com/versatile-sh/vxc/lint/typed/native/nilfunc"
	"github.com/versatile-sh/vxc/lint/typed/native/shift"
	"github.com/versatile-sh/vxc/lint/typed/native/sigchanyzer"
	"github.com/versatile-sh/vxc/lint/typed/native/slog"
	"github.com/versatile-sh/vxc/lint/typed/native/stdmethods"
	"github.com/versatile-sh/vxc/lint/typed/native/stdversion"
	"github.com/versatile-sh/vxc/lint/typed/native/stringintconv"
	"github.com/versatile-sh/vxc/lint/typed/native/structtag"
	"github.com/versatile-sh/vxc/lint/typed/native/testinggoroutine"
	"github.com/versatile-sh/vxc/lint/typed/native/tests"
	"github.com/versatile-sh/vxc/lint/typed/native/timeformat"
	"github.com/versatile-sh/vxc/lint/typed/native/unmarshal"
	"github.com/versatile-sh/vxc/lint/typed/native/unreachable"
	"github.com/versatile-sh/vxc/lint/typed/native/unusedresult"
	"github.com/versatile-sh/vxc/lint/typed/native/waitgroup"
)

var imports = map[string][]string{"errorsas": {"errors"}, "lostcancel": {"context"}}

var passes = sync.OnceValue(func() map[string]analyzer.Analyzer {
	out := map[string]analyzer.Analyzer{}
	for _, a := range []*analysis.Analyzer{
		appends.Analyzer, asmdecl.Analyzer, assign.Analyzer, atomic.Analyzer, bools.Analyzer, buildtag.Analyzer,
		cgocall.Analyzer, composite.Analyzer, copylock.Analyzer, defers.Analyzer, directive.Analyzer, errorsas.Analyzer,
		framepointer.Analyzer, hostport.Analyzer, httpresponse.Analyzer, ifaceassert.Analyzer, loopclosure.Analyzer,
		lostcancel.Analyzer, nilfunc.Analyzer, printf.Analyzer, shift.Analyzer, sigchanyzer.Analyzer, slog.Analyzer,
		stdmethods.Analyzer, stdversion.Analyzer, stringintconv.Analyzer, structtag.Analyzer, tests.Analyzer,
		testinggoroutine.Analyzer, timeformat.Analyzer, unmarshal.Analyzer, unreachable.Analyzer, unsafeptr.Analyzer,
		unusedresult.Analyzer, waitgroup.Analyzer,
	} {
		out[a.Name] = analyzer.Analyzer{Analyzer: a, Imports: imports[a.Name], Linter: "govet"}
	}
	return out
})

// Names returns the names of the go vet passes, sorted.
func Names() []string {
	out := make([]string, 0, len(passes()))
	for n := range passes() {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// Select returns the go vet passes named, sorted by name, or an error naming one that is not a go vet pass.
func Select(names []string) ([]analyzer.Analyzer, error) {
	var out []analyzer.Analyzer
	for _, n := range names {
		a, ok := passes()[n]
		if !ok {
			return nil, fmt.Errorf("unknown go vet pass %q; known: %s", n, strings.Join(Names(), ", "))
		}
		if !slices.ContainsFunc(out, func(b analyzer.Analyzer) bool { return b.Name == n }) {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b analyzer.Analyzer) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}
