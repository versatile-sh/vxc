package host_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func runGocriticOnSource(t *testing.T, settings map[string]any, src string) ([]string, error) {
	t.Helper()
	a, err := gocritic(t, settings)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	conf := types.Config{Importer: importer.Default()}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Implicits:  map[ast.Node]types.Object{},
		Scopes:     map[ast.Node]*types.Scope{},
	}
	pkg, err := conf.Check("p", fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	var msgs []string
	pass := &analysis.Pass{
		Analyzer:   a,
		Fset:       fset,
		Files:      []*ast.File{f},
		Pkg:        pkg,
		TypesInfo:  info,
		TypesSizes: types.SizesFor("gc", "amd64"),
		Report: func(d analysis.Diagnostic) {
			msgs = append(msgs, d.Message)
		},
	}
	if _, err := a.Run(pass); err != nil {
		t.Fatal(err)
	}
	return msgs, nil
}

func TestGocriticSpecExamples(t *testing.T) {
	t.Run("disabled tag overrides enabled check", func(t *testing.T) {
		src := `package p
type big [128]byte
func f(b big) int { return len(b) }
`
		msgs, err := runGocriticOnSource(t, map[string]any{
			"enabled-checks": []any{"hugeParam"},
			"disabled-tags":  []any{"performance"},
		}, src)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range msgs {
			if strings.HasPrefix(m, "hugeParam:") {
				t.Errorf("hugeParam should be disabled by disabled-tags performance, got %q", m)
			}
		}
	})

	t.Run("unknown param on check without params", func(t *testing.T) {
		_, err := gocritic(t, map[string]any{
			"settings": map[string]any{"appendAssign": map[string]any{"nope": 1}},
		})
		want := "checker appendAssign config param nope doesn't exist: checker doesn't have params"
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("err = %v, want %q", err, want)
		}
	})

	t.Run("float64 integer param accepted and non-integral rejected", func(t *testing.T) {
		src := `package p
type big [128]byte
func f(b big) int { return len(b) }
`
		msgs, err := runGocriticOnSource(t, map[string]any{
			"enabled-checks": []any{"hugeParam"},
			"settings":       map[string]any{"hugeparam": map[string]any{"sizethreshold": float64(8)}},
		}, src)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, m := range msgs {
			if strings.Contains(m, "hugeParam: b is heavy (128 bytes)") {
				found = true
			}
		}
		if !found {
			t.Errorf("expected hugeParam diagnostic, got %v", msgs)
		}
		if _, err := gocritic(t, map[string]any{
			"enabled-checks": []any{"hugeParam"},
			"settings":       map[string]any{"hugeParam": map[string]any{"sizeThreshold": 8.5}},
		}); err == nil || !strings.Contains(err.Error(), "want an integer") {
			t.Errorf("non-integral float err = %v, want integer error", err)
		}
	})

	t.Run("wrong bool and string parameter types rejected", func(t *testing.T) {
		if _, err := gocritic(t, map[string]any{
			"enabled-checks": []any{"hugeParam"},
			"settings":       map[string]any{"hugeParam": map[string]any{"sizeThreshold": true}},
		}); err == nil || !strings.Contains(err.Error(), "want an integer") {
			t.Errorf("err = %v, want integer error", err)
		}
		if _, err := gocritic(t, map[string]any{
			"enabled-checks": []any{"ruleguard"},
			"settings":       map[string]any{"ruleguard": map[string]any{"rules": 123}},
		}); err == nil || !strings.Contains(err.Error(), "want a string") {
			t.Errorf("err = %v, want string error", err)
		}
		if _, err := gocritic(t, map[string]any{
			"enabled-checks": []any{"ifElseChain"},
			"settings":       map[string]any{"ifElseChain": map[string]any{"minThreshold": "no"}},
		}); err == nil || !strings.Contains(err.Error(), "want an integer") {
			t.Errorf("err = %v, want integer error", err)
		}
		if _, err := gocritic(t, map[string]any{
			"enabled-checks": []any{"captLocal"},
			"settings":       map[string]any{"captLocal": map[string]any{"paramsOnly": "yes"}},
		}); err == nil || !strings.Contains(err.Error(), "want a boolean") {
			t.Errorf("err = %v, want boolean error", err)
		}
	})
}
