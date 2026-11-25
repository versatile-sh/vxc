package shapes

import (
	html "html/template"
	"text/template"

	fake "example.com/template"
)

const broken = "{{ .Foo }"

type wrapper struct{ *template.Template }

func shapes(t *template.Template, s string) {
	template.New("a").Parse("{{ .Foo }")
	template.New("b").Parse(("{{ .Foo }"))
	template.New("c").Parse((broken))
	template.New("d").Parse("{{ .Foo }}")
	template.New("e").Parse("{{ .Foo")
	template.New("f").Parse("{{end}}")
	template.New("g").Parse("{{ $ }}")
	template.New("h").Parse("{{ a\x01 }}")
	template.New("i").Parse(s)
	template.New("j").Parse("{{" + " .Foo }")
	(template.New("k")).Parse("{{ .Foo }")
	template.New("l").Funcs(nil).Parse("{{ .Foo }")
	t.Parse("{{ .Foo }")
	html.New("m").Parse("{{ .Foo }")
	html.New("n").Parse("{{end}}")
	html.New("o").Parse(`<a href="{{ .X }}">{{ .Y }`)
	fake.New("p").Parse("{{ .Foo }")
	parse := template.New("q").Parse
	parse("{{ .Foo }")
	wrapper{template.New("r")}.Parse("{{ .Foo }")
	template.New("s").Delims("[[", "]]").Parse("[[ .Foo ]")
	(*template.Template).Parse(template.New("t"), "{{ .Foo }")
	template.New("u").New("v").Parse("{{ .Foo }")
	template.New("w").Parse("{{ .Foo }")
	template.New("x").Parse(
		"{{ .Foo }",
	)
}
