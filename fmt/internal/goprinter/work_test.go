package goprinter

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func binaryWalks(t *testing.T, n int) int {
	t.Helper()
	src := []byte("package p\nvar x = ")
	for range n {
		src = append(src, "a +\n\t"...)
	}
	src = append(src, "a\n"...)
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	p := newPrinter(&Config{Mode: UseSpaces | TabIndent, Tabwidth: 8}, fset, map[ast.Node]int{})
	if err := p.printNode(f); err != nil {
		t.Fatal(err)
	}
	return p.binaryWalks
}

func TestBinaryChainWorkIsLinear(t *testing.T) {
	small, large := binaryWalks(t, 2000), binaryWalks(t, 8000)
	if small < 2000 {
		t.Fatalf("2000 operands counted %d walks: the counter does not see the chain", small)
	}
	if ratio := float64(large) / float64(small); ratio > 4.5 {
		t.Fatalf("8000 operands took %d walks, %.1fx the %d of 2000 (linear 4x, quadratic 16x)", large, ratio, small)
	}
}
