// Code generated from golang.org/x/tools@v0.53.0/go/analysis/passes/ctrlflow/ctrlflow_test.go; DO NOT EDIT.

// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ctrlflow_test

import (
	"go/ast"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/native/ctrlflow"
	"golang.org/x/tools/go/analysis/analysistest"
)

func Test(t *testing.T) {
	testdata := analysistest.TestData()
	results := analysistest.Run(t, testdata, ctrlflow.Analyzer, "a", "typeparams")

	for _, result := range results {
		cfgs := result.Result.(*ctrlflow.CFGs)

		for _, decl := range result.Action.Package.Syntax[0].Decls {
			if decl, ok := decl.(*ast.FuncDecl); ok && decl.Body != nil {
				if cfgs.FuncDecl(decl) == nil {
					t.Errorf("%s: no CFG for func %s",
						result.Action.Package.Fset.Position(decl.Pos()), decl.Name.Name)
				}
			}
		}
	}
}
