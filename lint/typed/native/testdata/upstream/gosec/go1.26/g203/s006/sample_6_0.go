// Concatenating a variable into a constant is not safe
package main

import (
	"html/template"
	"os"
)

const tmpl = ""

func main() {
	name := os.Getenv("NAME")
	t := template.Must(template.New("ex").Parse(tmpl))
	v := map[string]interface{}{
		"Title":    "Test <b>World</b>",
		"Body":     template.HTML("<b>" + name + "</b>"),
	}
	t.Execute(os.Stdout, v)
}
