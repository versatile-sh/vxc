// Code generated from golang.org/x/tools@v0.52.0/internal/analysis/intconv/intconv.go; DO NOT EDIT.

// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package intconv

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"strings"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/astutil"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/refactor"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/typeparams"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/xtools/typesinternal"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
)

func describe(typ, inType types.Type, inName string) string {
	name := inName
	if typ != inType {
		name = typeName(typ)
	}
	if name == "" {
		return ""
	}

	var parentheticals []string
	if underName := typeName(typ.Underlying()); underName != "" && underName != name {
		parentheticals = append(parentheticals, underName)
	}

	if typ != inType && inName != "" && inName != name {
		parentheticals = append(parentheticals, "in "+inName)
	}

	if len(parentheticals) > 0 {
		name += " (" + strings.Join(parentheticals, ", ") + ")"
	}

	return name
}

func typeName(t types.Type) string {
	if basic, ok := t.(*types.Basic); ok {
		return basic.Name()
	}
	if tname := typesinternal.TypeNameFor(t); tname != nil {
		return tname.Name()
	}
	return ""
}

func Check(info *types.Info, curCall inspector.Cursor) (_ analysis.Diagnostic, ok bool) {
	call := curCall.Node().(*ast.CallExpr)

	if len(call.Args) != 1 {
		return
	}
	arg := call.Args[0]

	var tname *types.TypeName
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		tname, _ = info.Uses[fun].(*types.TypeName)
	case *ast.SelectorExpr:
		tname, _ = info.Uses[fun.Sel].(*types.TypeName)
	}
	if tname == nil {
		return
	}

	T := tname.Type()
	ttypes := typeparams.TypeSetOf(T)

	var T0 types.Type

	for term := range ttypes.Terms() {
		tt := term.Type()
		u, _ := tt.Underlying().(*types.Basic)
		if u != nil && u.Kind() == types.String {
			T0 = tt
			break
		}
	}

	if T0 == nil {

		return
	}

	V := info.TypeOf(arg)
	vtypes := typeparams.TypeSetOf(V)

	var V0 types.Type

	for term := range vtypes.Terms() {
		vt := term.Type()
		u, _ := vt.Underlying().(*types.Basic)
		if u != nil && u.Info()&types.IsInteger != 0 {
			switch u.Kind() {
			case types.Byte, types.Rune, types.UntypedRune:
				continue
			}
			V0 = vt
			break
		}
	}

	if V0 == nil {

		return
	}

	convertibleToRune := true
	for term := range vtypes.Terms() {
		if !types.ConvertibleTo(term.Type(), types.Typ[types.Rune]) {
			convertibleToRune = false
			break
		}
	}

	target := describe(T0, T, tname.Name())
	source := describe(V0, V, typeName(V))

	if target == "" || source == "" {
		return
	}

	diag := analysis.Diagnostic{
		Pos:     call.Pos(),
		Message: fmt.Sprintf("conversion from %s to %s yields a string of one rune, not a string of digits", source, target),
	}
	if !convertibleToRune {
		return diag, true
	}
	addFix := func(message string, edits ...analysis.TextEdit) {
		diag.SuggestedFixes = append(diag.SuggestedFixes, analysis.SuggestedFix{
			Message:   message,
			TextEdits: edits,
		})
	}
	edit := func(start, end token.Pos, text string) analysis.TextEdit {
		return analysis.TextEdit{Pos: start, End: end, NewText: []byte(text)}
	}

	sprintf := func(verb string) []analysis.TextEdit {
		start, end := arg.Pos(), arg.End()
		if types.Identical(T, types.Typ[types.String]) {
			start, end = call.Pos(), call.End()
		}
		file := astutil.EnclosingFile(curCall)
		prefix, importEdits := refactor.AddImport(info, file, "fmt", "fmt", "Sprintf", arg.Pos())
		return append(importEdits,
			edit(start, arg.Pos(), prefix+`Sprintf("%`+verb+`", `),
			edit(arg.End(), end, ")"))
	}

	sprintfOK := ttypes.Len() == 1 && vtypes.Len() == 1 && types.NewMethodSet(V0).Len() == 0

	if runeIsExact(info, arg, vtypes) {
		addFix("Convert a single rune to a string",
			edit(arg.Pos(), arg.Pos(), "rune("),
			edit(arg.End(), arg.End(), ")"))

	} else if sprintfOK &&
		!is[*types.TypeParam](types.Unalias(V)) &&
		!isUntypedConst(info, arg) {
		addFix("Convert single rune to string (preserves behavior)", sprintf("c")...)

	} else {
		return diag, true
	}

	if sprintfOK {
		addFix("Format number as decimal (changes behavior)", sprintf("d")...)
	}

	return diag, true
}

func runeIsExact(info *types.Info, x ast.Expr, vtypes typeparams.TypeSet) bool {

	if tv := info.Types[x]; tv.Value != nil {
		v, exact := constant.Int64Val(constant.ToInt(tv.Value))
		return exact && math.MinInt32 <= v && v <= math.MaxInt32
	}

	for under := range vtypes.UnderlyingTypes() {
		u, ok := under.(*types.Basic)
		if !ok {
			return false
		}
		switch u.Kind() {
		case types.Int8, types.Int16, types.Int32,
			types.Uint8, types.Uint16, types.Uint32:
		default:
			return false
		}
	}
	return true
}

func isUntypedConst(info *types.Info, x ast.Expr) bool {
	tv := info.Types[x]
	if tv.Value == nil {
		return false
	}
	u, ok := tv.Type.(*types.Basic)
	return ok && u.Info()&types.IsUntyped != 0
}

func is[T any](x any) bool {
	_, ok := x.(T)
	return ok
}
