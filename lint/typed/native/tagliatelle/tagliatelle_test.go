package tagliatelle

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func findings(t *testing.T, s typedapi.TagliatelleSettings, pkgPath, fields string) []string {
	t.Helper()
	fset := token.NewFileSet()
	src := "package p\n\ntype T struct {\n" + strings.ReplaceAll(fields, "~", "`") + "}\n"
	f, err := parser.ParseFile(fset, "a.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	pass := &analysis.Pass{
		Fset:     fset,
		Files:    []*ast.File{f},
		Pkg:      types.NewPackage(pkgPath, "p"),
		Module:   &analysis.Module{Path: "example.com/m"},
		ResultOf: map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New([]*ast.File{f})},
		Report: func(d analysis.Diagnostic) {
			got = append(got, fmt.Sprintf("%d: %s", fset.Position(d.Pos).Line, d.Message))
		},
	}
	if _, err := New(s).Run(pass); err != nil {
		t.Fatal(err)
	}
	return got
}

func caseOf(c typedapi.TagliatelleCase) typedapi.TagliatelleSettings {
	return typedapi.TagliatelleSettings{Case: c}
}

func TestExtendedRulesReportBeforeSimpleRulesEachGroupByKey(t *testing.T) {
	s := caseOf(typedapi.TagliatelleCase{ExtendedRules: map[string]typedapi.TagliatelleExtendedRule{
		"yaml": {Case: "snake"},
		"xml":  {Case: "snake"},
	}})
	got := findings(t, s, "example.com/m", "\tUserID string ~header:\"user_id\" json:\"user_id\" xml:\"userId\" yaml:\"userId\"~\n")
	want := []string{
		"4: xml(snake): got 'userId' want 'user_id'",
		"4: yaml(snake): got 'userId' want 'user_id'",
		"4: header(header): got 'user_id' want 'User-Id'",
		"4: json(camel): got 'user_id' want 'userId'",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEachCaseStyle(t *testing.T) {
	for _, c := range []struct{ style, tag, want string }{
		{"camel", "user_name", "userName"},
		{"pascal", "user_name", "UserName"},
		{"kebab", "userName", "user-name"},
		{"snake", "userName", "user_name"},
		{"goCamel", "user_id", "userID"},
		{"goPascal", "user_id", "UserID"},
		{"goKebab", "userID", "user-ID"},
		{"goSnake", "userID", "user_ID"},
		{"upperSnake", "userName", "USER_NAME"},
		{"header", "user_name", "User-Name"},
		{"upper", "userName", "USERNAME"},
		{"lower", "userName", "username"},
	} {
		t.Run(c.style, func(t *testing.T) {
			s := caseOf(typedapi.TagliatelleCase{Rules: map[string]string{"json": c.style}})
			got := findings(t, s, "example.com/m", "\tF string ~json:\""+c.tag+"\"~\n\tG string ~json:\""+c.want+",omitempty\"~\n")
			want := []string{fmt.Sprintf("4: json(%s): got '%s' want '%s'", c.style, c.tag, c.want)}
			if !slices.Equal(got, want) {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestUnsupportedCaseIsReportedAtTheStruct(t *testing.T) {
	s := caseOf(typedapi.TagliatelleCase{Rules: map[string]string{"json": "nosuchcase"}})
	got := findings(t, s, "example.com/m", "\tF string ~json:\"f\"~\n")
	if want := []string{"3: json(nosuchcase): unsupported case: nosuchcase"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSkippedTags(t *testing.T) {
	s := caseOf(typedapi.TagliatelleCase{Rules: map[string]string{"xml": "camel", "bson": ""}})
	got := findings(t, s, "example.com/m", "\tA_b string ~json:\"-\"~\n\tC_d string ~json:\"c_d,inline\"~\n\tE_f string ~json:\"e_f,embed\"~\n\tG_h string ~xml:\"g_h>i\"~\n\tJ_k string ~bson:\"j_k\"~\n\tL_m string\n\tN_o string ~json:\",omitempty\"~\n")
	if want := []string{"10: json(camel): got 'N_o' want 'nO'"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUseFieldNameAndIgnoredFields(t *testing.T) {
	const fields = "\tUserName string ~json:\"name\"~\n\tOther string ~json:\"other_thing\"~\n"
	s := caseOf(typedapi.TagliatelleCase{UseFieldName: true, IgnoredFields: []string{"Other"}})
	got := findings(t, s, "example.com/m", fields)
	if want := []string{"4: json(camel): got 'name' want 'userName'"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestOverridesApplyToTheLongestMatchingPackage(t *testing.T) {
	const fields = "\tUserName string ~json:\"user_name\"~\n\tOther string ~json:\"otherThing\"~\n"
	s := caseOf(typedapi.TagliatelleCase{
		IgnoredFields: []string{"Other"},
		Overrides: []typedapi.TagliatelleOverride{
			{Package: "sub", Rules: map[string]string{"json": "snake"}},
			{Package: "sub/deep", Ignore: true},
			{Package: "fields", IgnoredFields: []string{"UserName"}},
			{Package: "named", UseFieldName: true, Rules: map[string]string{"json": "upperSnake"}},
		},
	})
	for _, c := range []struct {
		pkg  string
		want []string
	}{
		{"example.com/m", []string{"4: json(camel): got 'user_name' want 'userName'"}},
		{"example.com/m/other", []string{"4: json(camel): got 'user_name' want 'userName'"}},
		{"example.com/m/sub", nil},
		{"example.com/m/sub/deep", nil},
		{"example.com/m/fields", nil},
		{"example.com/m/named", []string{"4: json(upperSnake): got 'user_name' want 'USER_NAME'"}},
	} {
		if got := findings(t, s, c.pkg, fields); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.pkg, got, c.want)
		}
	}
}

func TestLookupTagAgreesWithReflect(t *testing.T) {
	for _, tag := range []string{
		``,
		`json:"a"`,
		`json:"a" json:"b"`,
		`  json:"a"   yaml:"b,omitempty"`,
		`a:"\q" json:"x"`,
		`json:"\q" yaml:"x"`,
		`json:"unterminated`,
		`json:"a\"b" yaml:"c"`,
		`json:"a\\" yaml:"c"`,
		`json: "a"`,
		`json:a yaml:"b"`,
		`:"a" json:"b"`,
		`xml:"a" json`,
		"json:\"a\"\tyaml:\"b\"",
		`json:"" yaml:"-"`,
		`jsonx:"a"`,
	} {
		for _, key := range []string{"json", "yaml", "a", "xml", ""} {
			want, wantOK := reflect.StructTag(tag).Lookup(key)
			if got, ok := lookupTag(tag, key); got != want || ok != wantOK {
				t.Errorf("lookupTag(%q, %q) = %q, %v; reflect gives %q, %v", tag, key, got, ok, want, wantOK)
			}
		}
	}
}
