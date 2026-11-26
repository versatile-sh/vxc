// Package sa5008 is staticcheck's SA5008: a struct tag that does not parse, repeats a key, or is not a valid json or
// xml tag.
package sa5008

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports each field tag of a struct type that does not parse, that repeats a key (go-flags' repeatable
// keys excepted in a package importing it), or whose json or xml value encoding/json or encoding/xml rejects.
var Analyzer = &analysis.Analyzer{
	Name:     "SA5008",
	Doc:      "Invalid struct tag",
	URL:      "https://staticcheck.dev/docs/checks/#SA5008",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func tagged(st *ast.StructType) bool {
	for _, field := range st.Fields.List {
		if field.Tag != nil {
			return true
		}
	}
	return false
}

func run(pass *analysis.Pass) (any, error) {
	importsGoFlags := false
	for _, f := range pass.Files {
		for _, imp := range f.Imports {
			v := imp.Path.Value
			if v[1:len(v)-1] == "github.com/jessevdk/go-flags" {
				importsGoFlags = true
				break
			}
		}
	}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.StructType)(nil)}, func(node ast.Node) {
		structNode := node.(*ast.StructType)
		if check.Rejects(!tagged(structNode)) {
			return
		}
		T := pass.TypesInfo.Types[structNode].Type.(*types.Struct)
		rt := typeAndCanAddr{Type: T}
		for i, field := range structNode.Fields.List {
			if field.Tag == nil {
				continue
			}
			tags, err := parseStructTag(field.Tag.Value[1 : len(field.Tag.Value)-1])
			if err != nil {
				report(pass, field, fmt.Sprintf("unparseable struct tag: %s", err))
				continue
			}
			for _, tv := range tags {
				k, v := tv.key, tv.values
				if len(v) > 1 {
					isGoFlagsTag := importsGoFlags && (k == "choice" || k == "optional-value" || k == "default")
					if !isGoFlagsTag {
						report(pass, field, fmt.Sprintf("duplicate struct tag %q", k))
					}
				}
				switch k {
				case "json":
					checkJSONTag(pass, field, v[0])
				case "xml":
					if _, err := structFieldInfo(rt.Field(i)); err != nil {
						report(pass, field, fmt.Sprintf("invalid XML tag: %s", err))
					}
					checkXMLTag(pass, field, v[0])
				}
			}
		}
	})
	return nil, nil
}

func report(pass *analysis.Pass, field *ast.Field, message string) {
	pass.Report(analysis.Diagnostic{Pos: field.Tag.Pos(), End: field.Tag.End(), Message: message})
}

func checkJSONTag(pass *analysis.Pass, field *ast.Field, tag string) {
	switch pass.Pkg.Path() {
	case "encoding/json", "encoding/json_test", "encoding/json/v2", "encoding/json/v2_test":
		return
	}
	validateJSONTag(pass, field, tag)
}

func checkXMLTag(pass *analysis.Pass, field *ast.Field, tag string) {
	fields := strings.Split(tag, ",")
	var order []string
	counts := map[string]int{}
	for _, s := range fields[1:] {
		switch s {
		case "attr", "chardata", "cdata", "innerxml", "comment", "omitempty", "any":
			if counts[s]++; counts[s] == 1 {
				order = append(order, s)
			}
		case "":
		default:
			report(pass, field, fmt.Sprintf("invalid XML tag: unknown option %q", s))
		}
	}
	for _, k := range order {
		if counts[k] > 1 {
			report(pass, field, fmt.Sprintf("invalid XML tag: duplicate option %q", k))
		}
	}
}
