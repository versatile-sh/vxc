// A named constant is as safe as a literal
package main

import (
	"html/template"
	"os"
)

const tmpl = ""

const banner = "<b>Scheduled maintenance tonight</b>"

func main() {
	t := template.Must(template.New("ex").Parse(tmpl))
	v := map[string]interface{}{
		"Title":    "Test <b>World</b>",
		"Body":     template.HTML(banner),
	}
	t.Execute(os.Stdout, v) //@ diag("G104: Errors unhandled")
}
