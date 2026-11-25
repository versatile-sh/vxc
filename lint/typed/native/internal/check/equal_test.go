package check_test

import (
	"go/ast"
	"go/parser"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

func TestEqualComparesNodesBySpelling(t *testing.T) {
	expr := func(src string) ast.Node {
		t.Helper()
		e, err := parser.ParseExpr(src)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	cases := []struct {
		name, a, b string
		want       bool
	}{
		{"same identifier", "x", "x", true},
		{"different identifier", "x", "y", false},
		{"same literal", "1", "1", true},
		{"different literal value", "1", "2", false},
		{"different node kinds", "x", "1", false},
		{"same binary", "a + b*c", "a + b*c", true},
		{"different operator", "a + b", "a - b", false},
		{"same call", "f(a, b)", "f(a, b)", true},
		{"different arity", "f(a)", "f(a, b)", false},
		{"same selector", "p.q.r", "p.q.r", true},
		{"different selector", "p.q.r", "p.q.s", false},
		{"same index", "a[i]", "a[i]", true},
		{"func literals are never equal", "func() {}", "func() {}", false},
	}
	for _, c := range cases {
		if got := check.Equal(expr(c.a), expr(c.b)); got != c.want {
			t.Errorf("%s: Equal(%q, %q) = %v, want %v", c.name, c.a, c.b, got, c.want)
		}
	}
}

func TestEqualTakesNilForEqualOnlyToNil(t *testing.T) {
	x, err := parser.ParseExpr("x")
	if err != nil {
		t.Fatal(err)
	}
	if !check.Equal(nil, nil) {
		t.Error("Equal(nil, nil) = false, want true")
	}
	if check.Equal(x, nil) || check.Equal(nil, x) {
		t.Error("Equal against nil = true, want false")
	}
}
