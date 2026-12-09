package typed_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

func TestContextcheckFactsStayInsideTheLintedRepository(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"dep/go.mod": "module example.org/other/dep\n\ngo 1.26\n",
		"dep/dep.go": `package dep

import "context"

func use(ctx context.Context) {}

func Remote() { use(context.TODO()) }
`,
		"app/go.mod": "module example.com/own/app\n\ngo 1.26\n\nrequire example.org/other/dep v0.0.0\n\nreplace example.org/other/dep => ../dep\n",
		"app/inner/inner.go": `package inner

import "context"

func use(ctx context.Context) {}

func Local() { use(context.TODO()) }
`,
		"app/main.go": `package main

import (
	"context"

	"example.com/own/app/inner"
	"example.org/other/dep"
)

func Run(ctx context.Context) {
	inner.Local()
	dep.Remote()
}

func main() { Run(context.Background()) }
`,
	}
	for name, body := range files {
		writeFile(t, filepath.Join(dir, name), body)
	}
	as, err := full.Select([]string{"contextcheck"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := typed.Run(t.Context(), typed.Options{Dir: filepath.Join(dir, "app"), Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 2, Version: "v1", Levers: typed.AllLevers()})
	if err != nil || len(res.Errors) > 0 {
		t.Fatalf("run: %v %v", err, res.Errors)
	}
	var lines []int
	for _, f := range res.Findings {
		if f.Rule == "contextcheck" && filepath.Base(f.Pos.Filename) == "main.go" {
			lines = append(lines, f.Pos.Line)
		}
	}
	if !slices.Equal(lines, []int{11}) {
		t.Fatalf("contextcheck findings in main.go at lines %v, want only line 11 (inner.Local; dep.Remote is another repository)", lines)
	}
}
