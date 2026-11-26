// Package st1000 is staticcheck's ST1000: a package with no package comment, or one not of the form "Package x ...".
package st1000

import (
	"fmt"
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports, in a package other than main, each package comment that does not start with "Package <name>"
// followed by a non-alphanumeric byte, and every non-test file when no non-test file has a package comment.
var Analyzer = &analysis.Analyzer{
	Name: "ST1000",
	Doc:  "Incorrect or missing package comment",
	URL:  "https://staticcheck.dev/docs/checks/#ST1000",
	Run:  run,
}

func alphanumeric(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil
	}
	hasDocs := false
	for _, f := range pass.Files {
		if check.InTest(pass, f.Pos()) {
			continue
		}
		text, ok := docText(f.Doc)
		if !ok {
			continue
		}
		hasDocs = true
		prefix := "Package " + f.Name.Name
		if !strings.HasPrefix(text, prefix) || (len(text) > len(prefix) && alphanumeric(text[len(prefix)])) {
			pass.Report(analysis.Diagnostic{Pos: f.Doc.Pos(), End: f.Doc.End(), Message: fmt.Sprintf(`package comment should be of the form "%s..."`, prefix)})
		}
	}
	if hasDocs {
		return nil, nil
	}
	for _, f := range pass.Files {
		if check.InTest(pass, f.Pos()) {
			continue
		}
		pass.Report(analysis.Diagnostic{Pos: f.Pos(), End: f.Name.End(), Message: "at least one file in a package should have a package comment"})
	}
	return nil, nil
}

func docText(doc *ast.CommentGroup) (string, bool) {
	if doc == nil {
		return "", false
	}
	text := strings.TrimSpace(doc.Text())
	return text, text != ""
}
