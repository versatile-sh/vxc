// Package gcshallow is the shallow export data of golang.org/x/tools, the format gopls uses: a package writes its own declarations and names the others, so the bytes do not grow with what it imports.
package gcshallow

const (
	debug = false
	trace = false
)
