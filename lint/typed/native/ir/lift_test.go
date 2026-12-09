package ir

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestInsertBeforeAllocatesTheMapOnFirstWriteOnly(t *testing.T) {
	var w liftInstructions
	if w.insertInstructions != nil {
		t.Fatal("zero value must not hold a map")
	}
	first, second, third := &Alloc{}, &Alloc{}, &Alloc{}
	anchor := &Alloc{}
	w.insertBefore(anchor, first)
	w.insertBefore(anchor, second, third)
	got := w.insertInstructions[anchor]
	if len(got) != 3 || got[0] != Instruction(first) || got[1] != Instruction(second) || got[2] != Instruction(third) {
		t.Fatalf("insertions = %v, want the three in call order", got)
	}
}

func buildBranchy(t *testing.T, branches int) *Function {
	t.Helper()
	var src strings.Builder
	src.WriteString("package p\n\nfunc F(a int) int {\n\ts := 0\n")
	for range branches {
		src.WriteString("\tif a > s {\n\t\ts++\n\t}\n")
	}
	src.WriteString("\treturn s\n}\n")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src.String(), 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Scopes:     make(map[ast.Node]*types.Scope),
	}
	pkg, err := new(types.Config).Check("p", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	irpkg := NewProgram(fset, 0).CreatePackage(pkg, []*ast.File{file}, info, false)
	irpkg.Build()
	fn := irpkg.Func("F")
	if fn == nil {
		t.Fatal("no function F")
	}
	return fn
}

func TestLiftRemovesEveryLiftableAllocOfAFunctionWithManyBlocks(t *testing.T) {
	fn := buildBranchy(t, 150)
	if len(fn.Blocks) < 150 {
		t.Fatalf("F has %d blocks, want at least 150", len(fn.Blocks))
	}
	for _, b := range fn.Blocks {
		for _, instr := range b.Instrs {
			if _, ok := instr.(*Alloc); ok {
				t.Fatalf("alloc %v survived lifting in block %d", instr, b.Index)
			}
		}
	}
}

func TestLiftAllocationsDoNotGrowWithTheBlockCount(t *testing.T) {
	fn := buildBranchy(t, 150)
	got := testing.AllocsPerRun(20, func() { lift(fn) })
	if limit := float64(len(fn.Blocks)) / 4; got >= limit {
		t.Fatalf("lift of a function with %d blocks and nothing to lift made %.0f allocations, want fewer than %.0f", len(fn.Blocks), got, limit)
	}
}
