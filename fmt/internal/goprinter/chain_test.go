package goprinter_test

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

func chainSource(n int, ops ...string) []byte {
	var b strings.Builder
	b.WriteString("package p\nvar x = ")
	for i := range n {
		b.WriteString("a" + ops[i%len(ops)] + "\n\t")
	}
	b.WriteString("a\n")
	return []byte(b.String())
}

func printChain(tb testing.TB, src []byte) {
	tb.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		tb.Fatal(err)
	}
	var buf bytes.Buffer
	if err := ours.Fprint(&buf, fset, f); err != nil {
		tb.Fatal(err)
	}
}

func BenchmarkBinaryChain(b *testing.B) {
	for _, n := range []int{1000, 2000, 4000, 8000} {
		src := chainSource(n, " +")
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				printChain(b, src)
			}
		})
	}
}

func TestBinaryChainPrintsAsGoPrinter(t *testing.T) {
	mixes := [][]string{
		{" +"},
		{"+"},
		{" +", " *"},
		{" -", " /", " +", "*"},
		{" &&", " ||"},
		{" <", " &&", " +", " ||", " *"},
		{" /", " *"},
		{" &", " &^", " |", " ^"},
		{" +", " +", " +", " ==", " +"},
	}
	for _, ops := range mixes {
		src := chainSource(300, ops...)
		src = append(src, "var y = (a + b) * c + d*(e+f) - g/h*(i-j) + k\nvar z = a - -b + +c - *d + ^e&^f\n"...)
		want, ok := render(src, false, func(b *bytes.Buffer, fs *token.FileSet, f *ast.File) error { return std.Fprint(b, fs, f) })
		if !ok {
			t.Fatalf("%q: go/printer rejected the source", ops)
		}
		got, ok := render(src, false, func(b *bytes.Buffer, fs *token.FileSet, f *ast.File) error { return ours.Fprint(b, fs, f) })
		if !ok || !bytes.Equal(want, got) {
			t.Errorf("%q: differs from go/printer", ops)
		}
	}
}
