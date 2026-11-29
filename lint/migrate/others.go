package migrate

import (
	"strings"
)

func (p *plan) staticcheck(source string) {
	p.add(source, "staticcheck", "", Unsupported, "no check is migrated; keep running staticcheck")
}

func (p *plan) goLint(source string) {
	for _, r := range []string{"doc-comment", "adr-ref", "clock-seam", "env-root", "layout"} {
		p.add(source, "vlint "+strings.ReplaceAll(r, "-", ""), r, Migrated, "same rule, shared defaults")
		p.enable(r, "error")
	}
	for _, a := range []string{"errstring", "noskipenv"} {
		p.add(source, "vlint "+a, "", Unsupported, "no vxlint rule; keep running vlint -"+a)
	}
}
