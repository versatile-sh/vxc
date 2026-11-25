package migrate

func (p *plan) formatterExclusions(d *doc, m map[string]any, source string) {
	ex := d.obj(m, "exclusions")
	if ex["paths"] != nil {
		p.add(source, "formatters.exclusions.paths", "", Migrated, "applied by the golangci-lint run vxlint delegates formatters to")
	}
	for _, k := range []string{"generated", "warn-unused"} {
		if ex[k] != nil {
			p.add(source, "formatters.exclusions."+k, "", Migrated, "golangci-lint run does not apply it; vxfmt reads it for formatting")
		}
	}
}
