package shapes

import . "text/template"

func dotted() {
	New("a").Parse("{{ .Foo }")
	Must(New("b").Parse("{{ .Foo }"))
}
