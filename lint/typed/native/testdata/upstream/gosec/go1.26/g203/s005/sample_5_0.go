// Concatenated literals are constant as well
package main

import (
	"html/template"
	"os"
)

const tmpl = ""

const greeting = "hello"

func main() {
	t := template.Must(template.New("ex").Parse(tmpl))
	v := map[string]interface{}{
		"Title":    "Test <b>World</b>",
		"Body":     template.HTML("<i>" + greeting + "</i>"),
		"Script":   template.JS("console.log('" + greeting + "')"),
	}
	t.Execute(os.Stdout, v) //@ diag("G104: Errors unhandled")
}
