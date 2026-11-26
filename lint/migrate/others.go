package migrate

import (
	"slices"
	"strings"
)

func (p *plan) revive(d *doc, m map[string]any, source string) {
	rules := d.obj(m, "rule")
	var doc, other []string
	level := "warn"
	for n, r := range rules {
		rm, _ := r.(map[string]any)
		if d.flagStrict(rm, "disabled") {
			continue
		}
		if n != "exported" && n != "package-comments" {
			other = append(other, n)
			continue
		}
		doc = append(doc, n)
		if d.str(rm, "severity") != "warning" && d.str(m, "severity") != "warning" {
			level = "error"
		}
	}
	if rules == nil {
		doc, level = []string{"exported", "package-comments"}, "error"
	}
	slices.Sort(doc)
	slices.Sort(other)
	if len(doc) > 0 {
		p.add(source, "revive", "doc-comment", Partial, reviveNote(doc))
		p.enable("doc-comment", level)
	}
	if len(other) > 0 {
		p.add(source, "revive", "", Unsupported, "rules not migrated: "+strings.Join(other, ", "))
	}
}

func (p *plan) staticcheck(d *doc, m map[string]any, source string) {
	if staticcheckDoc(d.strs(m, "checks")) {
		p.add(source, "staticcheck", "doc-comment", Partial, "the enabled ST1000, ST1020, ST1021 or ST1022 map to doc-comment")
		p.enable("doc-comment", "error")
	}
	p.add(source, "staticcheck", "", Unsupported, "no SA, S1, QF or other ST check is migrated; keep running staticcheck")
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

func reviveNote(names []string) string {
	return strings.Join(names, " and ") + " map to doc-comment, which wants a doc comment of at most two lines on exported symbols and bans inline comments, and does not require the comment to start with the name"
}
