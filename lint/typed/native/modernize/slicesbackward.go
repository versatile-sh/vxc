// adapted from golang.org/x/tools@v0.53.0/go/analysis/passes/modernize/slicesbackward.go

// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package modernize

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/versions"
	typeindexanalyzer "github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/analysis/typeindex"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/astutil"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/refactor"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/typesinternal"
	"github.com/versatile-sh/vxc/lint/typed/native/modernize/internal/xtools/typesinternal/typeindex"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

var slicesBackwardAnalyzer = &analysis.Analyzer{
	Name: "slicesbackward",
	Doc:  docOf("slicesbackward"),
	Requires: []*analysis.Analyzer{
		inspect.Analyzer,
		typeindexanalyzer.Analyzer,
	},
	Run: slicesbackward,
	URL: "https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/modernize#hdr-Analyzer_slicesbackward",
}

func slicesbackward(pass *analysis.Pass) (any, error) {

	if within(pass, "slices") {
		return nil, nil
	}

	var (
		info  = pass.TypesInfo
		index = pass.ResultOf[typeindexanalyzer.Analyzer].(*typeindex.Index)
	)

	for curFile := range filesUsingGoVersion(pass, versions.Go1_23) {
		file := curFile.Node().(*ast.File)

	nextLoop:
		for curLoop := range curFile.Preorder((*ast.ForStmt)(nil)) {
			loop := curLoop.Node().(*ast.ForStmt)

			init, ok := loop.Init.(*ast.AssignStmt)
			if !ok || !isSimpleAssign(init) {
				continue
			}

			if init.Tok != token.DEFINE {
				continue
			}
			indexIdent, ok := init.Lhs[0].(*ast.Ident)
			if !ok {
				continue
			}
			indexObj := info.ObjectOf(indexIdent).(*types.Var)

			binRHS, ok := init.Rhs[0].(*ast.BinaryExpr)
			if !ok || binRHS.Op != token.SUB {
				continue
			}
			if !isIntLiteral(info, binRHS.Y, 1) {
				continue
			}
			lenCall, ok := binRHS.X.(*ast.CallExpr)
			if !ok || typeutil.Callee(info, lenCall) != builtinLen {
				continue
			}
			if len(lenCall.Args) != 1 {
				continue
			}
			sliceExpr := lenCall.Args[0]
			if _, ok := info.TypeOf(sliceExpr).Underlying().(*types.Slice); !ok {
				continue
			}

			cond, ok := loop.Cond.(*ast.BinaryExpr)
			if !ok || cond.Op != token.GEQ {
				continue
			}
			if !astutil.EqualSyntax(cond.X, indexIdent) {
				continue
			}
			if !isZeroIntConst(info, cond.Y) {
				continue
			}

			dec, ok := loop.Post.(*ast.IncDecStmt)
			if !ok || dec.Tok != token.DEC {
				continue
			}
			if !astutil.EqualSyntax(dec.X, indexIdent) {
				continue
			}

			bodyCur := curLoop.Child(loop.Body)
			for curUse := range index.Uses(indexObj) {
				if !typesinternal.IsAssignedOrAddressTaken(info, curUse) {
					continue
				}
				if bodyCur.Contains(curUse) {
					continue nextLoop
				}
				if init.Tok == token.ASSIGN && !curLoop.Contains(curUse) {
					continue nextLoop
				}
			}

			var (
				firstSliceIdxAssign *ast.AssignStmt

				firstSliceIdxCur inspector.Cursor

				sliceIdxsReplace []inspector.Cursor

				sliceIdxs int

				otherUses int
			)
			for curUse := range index.Uses(indexObj) {
				if !bodyCur.Contains(curUse) {
					continue
				}

				if curUse.ParentEdgeKind() == edge.IndexExpr_Index {
					curIdx := curUse.Parent()
					if typesinternal.IsAssignedOrAddressTaken(info, curIdx) {
						continue nextLoop
					}
					idxExpr := curIdx.Node().(*ast.IndexExpr)

					sameObj := func(x, y *ast.Ident) bool {
						return x.Name == y.Name && info.ObjectOf(x) == info.ObjectOf(y)
					}
					if astutil.Equal(idxExpr.X, sliceExpr, sameObj) {
						sliceIdxs++

						if firstSliceIdxAssign == nil && curIdx.ParentEdgeKind() == edge.AssignStmt_Rhs {
							assignStmt := curIdx.Parent().Node().(*ast.AssignStmt)
							if len(assignStmt.Lhs) == 1 && assignStmt.Tok == token.DEFINE &&
								len(loop.Body.List) > 0 && loop.Body.List[0] == assignStmt {

								firstSliceIdxAssign = assignStmt
								firstSliceIdxCur = curIdx

								continue
							}
						}
						sliceIdxsReplace = append(sliceIdxsReplace, curIdx)
						continue
					}
				}
				otherUses++
			}

			if sliceIdxs > 0 && !typesinternal.NoEffects(info, sliceExpr) {
				continue nextLoop
			}

			if sliceIdxs > 0 {
				curSlice, _ := curLoop.FindNode(sliceExpr)
				for curIdent := range curSlice.Preorder((*ast.Ident)(nil)) {
					if v, ok := info.Uses[curIdent.Node().(*ast.Ident)].(*types.Var); ok {
						for curUse := range index.Uses(v) {

							if curUse.ParentEdgeKind() == edge.SelectorExpr_Sel {
								curUse = curUse.Parent()
							}
							if bodyCur.Contains(curUse) && typesinternal.IsAssignedOrAddressTaken(info, curUse) {
								continue nextLoop
							}
						}
					}
				}
			}

			if otherUses == 0 && sliceIdxs == 0 {
				continue nextLoop
			}

			sliceStr := astutil.Format(pass.Fset, sliceExpr)
			prefix, edits := refactor.AddImport(info, file, "slices", "slices", "Backward", loop.Pos())

			shadowed := func(name string, want types.Object) bool {
				for _, cur := range sliceIdxsReplace {
					if lookup(info, cur, name) != want {
						return true
					}
				}
				return false
			}

			mutated := func(obj types.Object) bool {
				for cur := range index.Uses(obj) {
					if typesinternal.IsAssignedOrAddressTaken(info, cur) {
						return true
					}
				}
				return false
			}

			var elemName string
			if firstSliceIdxAssign != nil {

				ident := firstSliceIdxAssign.Lhs[0].(*ast.Ident)
				obj := info.Defs[ident]

				if shadowed(ident.Name, obj) || (len(sliceIdxsReplace) > 0 && mutated(obj)) {

					sliceIdxsReplace = append(sliceIdxsReplace, firstSliceIdxCur)
					firstSliceIdxAssign = nil
				} else {
					elemName = ident.Name
				}
			}

			if firstSliceIdxAssign == nil {

				fresh := func(name string) bool {
					outer := lookup(info, bodyCur, name)
					if outer != nil {
					nextUse:
						for use := range index.Uses(outer) {
							if !bodyCur.Contains(use) {
								continue
							}
							for _, cur := range sliceIdxsReplace {
								if cur.Contains(use) {
									continue nextUse
								}
							}
							return false
						}
					}
					return !shadowed(name, outer)
				}
				preferred := chooseValueName(sliceStr)
				elemName = preferred
				for n := 0; !fresh(elemName) || types.Universe.Lookup(elemName) != nil; n++ {
					elemName = fmt.Sprintf("%s%d", preferred, n)
				}
			}

			for _, cur := range sliceIdxsReplace {
				sx := cur.Node()
				edits = append(edits, analysis.TextEdit{
					Pos:     sx.Pos(),
					End:     sx.End(),
					NewText: []byte(elemName),
				})
			}

			if firstSliceIdxAssign != nil {
				edits = append(edits, analysis.TextEdit{
					Pos: firstSliceIdxAssign.Pos(),
					End: firstSliceIdxAssign.End(),
				})
			}

			var vars string
			if otherUses == 0 {

				vars = fmt.Sprintf("_, %s", elemName)
			} else if sliceIdxs == 0 {

				vars = indexIdent.Name
			} else {
				vars = fmt.Sprintf("%s, %s", indexIdent.Name, elemName)
			}
			header := fmt.Sprintf("%s := range %sBackward(%s)", vars, prefix, sliceStr)
			edits = append(edits, analysis.TextEdit{
				Pos:     loop.Init.Pos(),
				End:     loop.Post.End(),
				NewText: []byte(header),
			})

			pass.Report(analysis.Diagnostic{
				Pos:     loop.Init.Pos(),
				End:     loop.Post.End(),
				Message: "backward loop over slice can be modernized using slices.Backward",
				SuggestedFixes: []analysis.SuggestedFix{{
					Message:   fmt.Sprintf("Replace with range slices.Backward(%s)", sliceStr),
					TextEdits: edits,
				}},
			})
		}
	}
	return nil, nil
}

func chooseValueName(sliceStr string) string {

	if token.IsIdentifier(sliceStr) && len(sliceStr) > 1 {
		if single, ok := strings.CutSuffix(sliceStr, "s"); ok &&
			!token.IsKeyword(single) && types.Universe.Lookup(single) == nil && single != "_" {
			return single
		}
		if sliceStr[:1] != "_" {
			return sliceStr[:1]
		}
	}
	return "v"
}
