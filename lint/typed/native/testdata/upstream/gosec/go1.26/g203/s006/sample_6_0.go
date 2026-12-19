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
		"Body":     template.HTML("<b>" + name + "</b>"), //@ diag("G203: The used method does not auto-escape HTML. This can potentially lead to 'Cross-site Scripting' vulnerabilities, in case the attacker controls the input.")
	}
	t.Execute(os.Stdout, v) //@ diag("G104: Errors unhandled")
}
