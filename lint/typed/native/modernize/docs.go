package modernize

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"sync"
)

var docSections = sync.OnceValue(func() []string {
	f, err := parser.ParseFile(token.NewFileSet(), "", doc, parser.ParseComments|parser.PackageClauseOnly)
	if err != nil || f.Doc == nil {
		panic(fmt.Sprintf("modernize: doc.txt has no package doc comment: %v", err))
	}
	return strings.Split(f.Doc.Text(), "\n# ")
})

func analyzerDoc(name string) string {
	for _, section := range docSections() {
		body, ok := strings.CutPrefix(section, "Analyzer "+name)
		if !ok || body == "" || (body[0] != '\r' && body[0] != '\n') {
			continue
		}
		rest, ok := strings.CutPrefix(strings.TrimSpace(body), name+":")
		if !ok {
			panic(fmt.Sprintf("modernize: 'Analyzer %s' heading not followed by '%s: summary...' line", name, name))
		}
		return strings.TrimSpace(rest)
	}
	panic(fmt.Sprintf("modernize: doc.txt contains no 'Analyzer %s' heading", name))
}
