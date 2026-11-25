package migrate

import "github.com/versatile-sh/vxc/lint/rules"

func (p *plan) generatedMode(d *doc, m map[string]any, source string) string {
	if d.str(m, "version") != "2" {
		return ""
	}
	set := d.str(d.obj(d.obj(m, "linters"), "exclusions"), "generated")
	mode := set
	if mode == "" {
		mode = "strict"
	}
	if !p.delegateGaps && set != "" {
		p.add(source, "exclusions.generated", "", Unsupported, "a "+rules.FileName+" has no such key: vxlint's own rules skip the files with go/ast's generated marker and the typed analyzers skip none; running the golangci-lint config directly applies it")
	}
	return mode
}
