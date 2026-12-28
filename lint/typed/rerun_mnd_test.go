package typed_test

import (
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
)

func TestASecondRunOfOneProcessForgetsWhereConstantsWere(t *testing.T) {
	dir := t.TempDir()
	keepOutOfUserCache(t, dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.24\n")
	as, err := typed.Select([]string{"mnd"})
	if err != nil {
		t.Fatal(err)
	}
	for i, step := range []struct {
		body string
		want int
	}{{"const c = 1\n\tf(c)", 0}, {"f(42)", 1}, {"const c = 1; f(42)", 0}} {
		writeFile(t, filepath.Join(dir, "m.go"), "package m\n\nfunc f(int) {}\n\nfunc g() {\n\t"+step.body+"\n}\n")
		res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 2, Version: "v1", Levers: typed.AllLevers()})
		if err != nil || len(res.Errors) > 0 {
			t.Fatal(err, res.Errors)
		}
		if len(res.Findings) != step.want {
			t.Errorf("run %d: %d findings, want %d: %v", i+1, len(res.Findings), step.want, res.Findings)
		}
	}
}
