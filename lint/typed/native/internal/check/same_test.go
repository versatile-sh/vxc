package check_test

import (
	"go/ast"
	"go/parser"
	"testing"

	"github.com/versatile-sh/vxc/tools/staticcheck/pattern"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

var twice = pattern.MustParse(`(CallExpr _ [x x])`)

func TestSameIsWhatUpstreamMatchesWithOneBinding(t *testing.T) {
	exprs := []string{
		"n", "m", "(n)", "((n))", "n+m", "m+n", "(n)+(m)", "n-m", "n + m*2", "(n+m)*2", "-n", "+n", "!n", "<-n", "*n", "&n",
		"1", "01", "1.0", "'a'", `"a"`, "`a`", "1i",
		"f()", "f(n)", "f(n, m)", "f(m, n)", "f(n...)", "(f)(n)", "f((n))", "g(n)", "p.f(n)", "p.g(n)", "q.f(n)", "f[int](n)", "f[int, string](n)", "f[string](n)",
		"a[0]", "a[1]", "a[n]", "a[(n)]", "a[1:2]", "a[1:2:3]", "a[:2]", "a[1:]", "a[:]", "a[1:(2)]",
		"s.n", "(s).n", "s.m", "t.n", "s.n.m", "x.(int)", "x.(string)", "x.(type)", "int(n)", "int64(n)", "(int)(n)",
		"[]int{1, 2}", "[]int{1, 3}", "[]int{1, (2)}", "[]int{}", "[...]int{1, 2}", "[2]int{1, 2}", "map[string]int{}", "map[string]int{\"a\": 1}", "T{a: 1}", "T{a: 2}", "T{b: 1}", "p.T{}",
		"struct{}{}", "struct{ a int }{1}", "struct{ a, b int }{1, 2}", "struct{ a int `x` }{1}",
		"func() {}", "func() int { return n }", "func() int { return m }", "func() int { { return n } }", "func() int { L: return n }", "func() int { return (n) }",
		"func() { f() }", "func() { L: f() }", "func() { M: f() }", "func() { L: M: f() }", "func() { L: { f() } }", "func() { f(); g() }", "func() { { f(); g() } }", "func() { var x int; _ = x }", "func() { x := 1; _ = x }", "func() { for {} }", "func() { if n {} }", "func() { if n {} else {} }",
		"func(a int) {}", "func(a, b int) {}", "func(int) {}", "func(...int) {}", "func() (int, error) { return 0, nil }", "func(c chan<- int) {}", "func(c <-chan int) {}", "func(c chan int) {}",
		"interface{}(n)", "interface{ M() }(n)", "(*T)(n)", "(*p.T)(n)", "[]byte(n)", "map[int]bool(n)", "chan int(n)", "func()(n)",
		"n == m", "n != m", "n && m", "n || m", "n << 1", "n &^ m",
	}
	parsed := make([]ast.Expr, len(exprs))
	for i, src := range exprs {
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		parsed[i] = e
	}
	seen := map[bool]int{}
	for i, l := range parsed {
		for j, r := range parsed {
			m := &pattern.Matcher{}
			want := m.Match(twice, &ast.CallExpr{Fun: ast.NewIdent("make"), Args: []ast.Expr{l, r}})
			if got := check.Same(ast.Unparen(l), r); got != want {
				t.Errorf("Same(%s, %s) = %v, upstream says %v", exprs[i], exprs[j], got, want)
			}
			seen[want]++
		}
	}
	if seen[true] < len(exprs)/2 || seen[false] == 0 {
		t.Fatalf("the pairs cover too little: %v", seen)
	}
	t.Logf("%d pairs: %d the same, %d different", len(parsed)*len(parsed), seen[true], seen[false])
}
