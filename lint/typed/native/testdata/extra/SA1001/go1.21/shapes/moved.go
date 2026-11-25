package shapes

import "text/template"

//line gen.go:40
func moved() {
	template.New("a").Parse("{{ .Foo }")
}
