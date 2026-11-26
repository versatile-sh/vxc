package app_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

type failingHost struct{ out typedapi.Outcome }

func (h failingHost) Run(context.Context, typedapi.Request) (typedapi.Outcome, error) {
	return h.out, nil
}

func (failingHost) Serve(string, time.Duration) error { return nil }

func TestAFailingAnalyzerExitsLikeGolangciLintsRunningError(t *testing.T) {
	for name, c := range map[string]struct {
		out  typedapi.Outcome
		want int
	}{
		"analyzer panic":  {typedapi.Outcome{Errors: []string{"p: boom: panic: x"}, Analyzers: 1}, 3},
		"load failure":    {typedapi.Outcome{Errors: []string{"p: no export data"}}, 2},
		"both":            {typedapi.Outcome{Errors: []string{"p: boom: panic: x", "q: no export data"}, Analyzers: 1}, 3},
		"no error at all": {typedapi.Outcome{}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, map[string]string{"go.mod": "module example.com/f\n\ngo 1.22\n", "p/a.go": "package p\n"})
			t.Chdir(dir)
			var out, errOut strings.Builder
			code := app.Tool{Host: failingHost{c.out}}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-typed", "govet", "."}, &out, &errOut)
			if code != c.want {
				t.Fatalf("exit %d, want %d\n%s", code, c.want, errOut.String())
			}
		})
	}
}
