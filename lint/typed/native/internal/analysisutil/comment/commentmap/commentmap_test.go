// Code generated from github.com/gostaticanalysis/comment@v1.5.0/passes/commentmap/commentmap_test.go; DO NOT EDIT.

package commentmap_test

import (
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/analysisutil/comment"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/analysisutil/comment/commentmap"
)

func Test_Maps_Ignore(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		path  string
		found bool
	}{
		"ignore": {
			path:  "ignore",
			found: true,
		},
		"notignore": {
			path:  "notignore",
			found: false,
		},
		"havecomment": {
			path:  "havecomment",
			found: true,
		},
	}
	for name, tt := range tests {
		name := name
		tt := tt
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			testdata := parseTestdata(t, tt.path)
			analyzer := &analysis.Analyzer{
				Name: "commentmaptest",
				Doc:  "reports whether an ignore directive is found",
				Requires: []*analysis.Analyzer{
					inspect.Analyzer,
					commentmap.Analyzer,
				},
				Run: func(pass *analysis.Pass) (interface{}, error) {
					var found bool

					ins, _ := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
					cmaps, _ := pass.ResultOf[commentmap.Analyzer].(comment.Maps)
					ins.Preorder(nil, func(n ast.Node) {
						if cmaps.Ignore(n, "check") {
							found = true
						}
					})

					if found != tt.found {
						return nil, fmt.Errorf("%q not found", name)
					}

					return nil, nil
				},
			}

			analysistest.Run(t, testdata, analyzer, tt.path)
		})
	}
}

func parseTestdata(t *testing.T, name string) string {
	t.Helper()

	filemap := make(map[string]string)
	walkFn := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		if !strings.Contains(path, name) {
			return filepath.SkipDir
		}

		ar, err := txtar.ParseFile(path)
		if err != nil {
			return err
		}
		for _, file := range ar.Files {
			filemap[filepath.Join(name, file.Name)] = string(file.Data)
		}

		return nil
	}
	if err := filepath.Walk(analysistest.TestData(), walkFn); err != nil {
		t.Fatal(err)
	}

	dir, clean, err := analysistest.WriteFiles(filemap)
	if err != nil {
		t.Fatal("unexpected error:", err)
	}
	t.Cleanup(clean)
	return dir
}
