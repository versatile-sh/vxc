// Code generated from github.com/gostaticanalysis/comment@v1.5.0/passes/commentmap/commentmap.go; DO NOT EDIT.

package commentmap

import (
	"reflect"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/analysisutil/comment"
)

var Analyzer = &analysis.Analyzer{
	Name:             "commentmap",
	Doc:              "create comment map",
	Run:              run,
	RunDespiteErrors: true,
	ResultType:       reflect.TypeOf(comment.Maps{}),
}

func run(pass *analysis.Pass) (interface{}, error) {
	return comment.New(pass.Fset, pass.Files), nil
}
