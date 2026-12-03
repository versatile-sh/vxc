package migrate

func (p *plan) generatedMode(d *doc, m map[string]any, source string) string {
	if d.str(m, "version") != "2" {
		issues := d.obj(m, "issues")
		mode := v1Generated(d, issues)
		if !p.delegateGaps {
			p.generated = mode
			if issues["exclude-generated"] != nil {
				p.add(source, "issues.exclude-generated", "", Migrated, "written as generated: "+mode)
			}
		}
		return mode
	}
	set := d.str(d.obj(d.obj(m, "linters"), "exclusions"), "generated")
	mode := set
	if mode == "" {
		mode = "strict"
	}
	if !p.delegateGaps {
		p.generated = mode
		if mode != "strict" && mode != "disable" {
			p.generated = "lax"
		}
		if set != "" {
			p.add(source, "exclusions.generated", "", Migrated, "written as generated: "+p.generated)
		}
	}
	return mode
}
