package migrate

import "github.com/versatile-sh/vxc/lint/coverage"

var fastLinters = []string{
	"asciicheck",
	"bidichk",
	"copyloopvar",
	"cyclop",
	"decorder",
	"depguard",
	"dogsled",
	"dupl",
	"dupword",
	"embeddedstructfieldcheck",
	"funcorder",
	"funlen",
	"gocheckcompilerdirectives",
	"gochecknoinits",
	"gocognit",
	"gocyclo",
	"godoclint",
	"godot",
	"godox",
	"goheader",
	"gomoddirectives",
	"gomodguard",
	"gomodguard_v2",
	"goprintffuncname",
	"grouper",
	"inamedparam",
	"ineffassign",
	"interfacebloat",
	"iotamixing",
	"lll",
	"maintidx",
	"misspell",
	"mnd",
	"nakedret",
	"nestif",
	"nlreturn",
	"nolintlint",
	"nosprintfhostport",
	"promlinter",
	"tagalign",
	"testableexamples",
	"testpackage",
	"unqueryvet",
	"usestdlibvars",
	"whitespace",
	"wsl",
}

func allLinters() []string {
	inv, err := coverage.Load()
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range inv.Linters {
		if l.Kind == "linter" {
			out = append(out, l.Name)
		}
	}
	return out
}
