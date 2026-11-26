package host_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestLoggercheckRunsAreRaceFreeAcrossConcurrentPasses(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "loggercheck" })
	rules := make([]any, 40)
	for n := range rules {
		rules[n] = "(*loggercheck.L" + strconv.Itoa(n) + ").Infow"
	}
	a, err := host.Linters[i].Configure(map[string]any{"rules": rules})
	if err != nil {
		t.Fatal(err)
	}
	gopath, err := filepath.Abs(analysistest.TestData())
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		Dir:  filepath.Join(gopath, "src", "loggercheck"),
		Env:  append(os.Environ(), "GO111MODULE=off", "GOPATH="+gopath),
	}, "loggercheck")
	if err != nil || len(pkgs) != 1 || len(pkgs[0].Errors) > 0 {
		t.Fatalf("load: %v %v", err, pkgs)
	}
	p := pkgs[0]
	var found atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 16 {
		wg.Go(func() {
			<-start
			pass := &analysis.Pass{
				Analyzer: a, Fset: p.Fset, Files: p.Syntax, Pkg: p.Types, TypesInfo: p.TypesInfo,
				ResultOf: map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New(p.Syntax)},
				Report:   func(analysis.Diagnostic) { found.Add(1) },
			}
			if _, err := a.Run(pass); err != nil {
				t.Error(err)
			}
		})
	}
	close(start)
	wg.Wait()
	if got := found.Load(); got != 16*3 {
		t.Errorf("findings = %d, want %d", got, 16*3)
	}
}
