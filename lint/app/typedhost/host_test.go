package typedhost

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestLeversAreTheSwitches(t *testing.T) {
	if got := slices.Sorted(maps.Keys(leverSwitches)); !slices.Equal(got, typedapi.Levers) {
		t.Fatalf("switches %v, typedapi.Levers %v", got, typedapi.Levers)
	}
}

func TestTypedOffKeepsPortedChecksHosted(t *testing.T) {
	check := typed.Ported()[0]
	one, err := tune([]string{typedapi.HostedPrefix + check, "cutoff"})
	if err != nil || !slices.Equal(one.hosted, []string{check}) || !one.levers.Native || one.levers.Cutoff {
		t.Fatalf("native:%s: %+v, %v", check, one, err)
	}
	all, err := tune([]string{"native"})
	if err != nil || all.levers.Native || len(all.hosted) != 0 {
		t.Fatalf("native: %+v, %v", all, err)
	}
	if _, err := tune([]string{typedapi.HostedPrefix + "printf"}); err == nil || !strings.Contains(err.Error(), "printf is no ported check") {
		t.Fatalf("native:printf: %v", err)
	}
}

func TestConcurrentRunsKeepTheirOwnSettings(t *testing.T) {
	mk := func() string {
		d := t.TempDir()
		for name, body := range map[string]string{
			"go.mod": "module example.com/m\n\ngo 1.22\n",
			"a.go":   "package m\n\nimport \"errors\"\n\nfunc f() error { return errors.New(\"x\") }\n\nfunc g() {\n\tvar err error\n\tp := &err\n\t_ = p\n\terr = f()\n\terr = f()\n\t_ = err\n}\n",
		} {
			if err := os.WriteFile(filepath.Join(d, name), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return d
	}
	on := map[string]map[string]any{"ineffassign": {"check-escaping-errors": true}}
	off := map[string]map[string]any{"ineffassign": {"check-escaping-errors": false}}
	root := mk()
	req := func(s map[string]map[string]any) typedapi.Request {
		return typedapi.Request{Root: root, Names: []string{"ineffassign"}, Loader: "go-list", NoCache: true, Settings: s}
	}
	solo := func(s map[string]map[string]any) int {
		o, err := Host{}.Run(context.Background(), req(s))
		if err != nil {
			t.Fatal(err)
		}
		return len(o.Findings)
	}
	wantOn, wantOff := solo(on), solo(off)
	if wantOn == wantOff {
		t.Fatalf("fixture does not tell the settings apart: %d findings both ways", wantOn)
	}
	var wg sync.WaitGroup
	for i := range 8 {
		s, want := on, wantOn
		if i%2 == 1 {
			s, want = off, wantOff
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			o, err := Host{}.Run(context.Background(), req(s))
			if err != nil || len(o.Findings) != want {
				t.Errorf("run %d: %d findings, err %v, want %d", i, len(o.Findings), err, want)
			}
		}()
	}
	wg.Wait()
}
