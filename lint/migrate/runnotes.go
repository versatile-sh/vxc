package migrate

import (
	"slices"
	"sort"

	"github.com/versatile-sh/vxc/kit/output"
)

func (d *doc) strictBool(m map[string]any, path, key string) bool {
	v, err := looseBool(m[key])
	if err != nil {
		d.failf(key, "cannot parse '%s' as bool: %v", path, err)
	}
	return v
}

func (p *plan) keyNotes(d *doc, m map[string]any, source string) {
	run, issues := d.obj(m, "run"), d.obj(m, "issues")
	for _, k := range []struct{ key, msg string }{
		{"allow-parallel-runners", "vxlint takes no lock and runs beside any other run"},
		{"allow-serial-runners", "vxlint takes no lock and runs beside any other run"},
		{"enable-build-vcs", "vxlint does not build the packages it loads, so the flag changes nothing"},
	} {
		if run[k.key] != nil && d.strictBool(run, "run."+k.key, k.key) {
			p.add(source, "run."+k.key, "", Migrated, k.msg)
		}
	}
	if run["concurrency"] != nil {
		p.add(source, "run.concurrency", "", Migrated, "vxlint sizes its own workers; the value changes speed, never the findings")
	}
	if run["modules-download-mode"] != nil {
		p.add(source, "run.modules-download-mode", "", Unsupported, "vxlint does not set -mod; export GOFLAGS=-mod=<mode> for the packages it loads")
	}
	if issues["fix"] != nil && d.strictBool(issues, "issues.fix", "fix") {
		p.add(source, "issues.fix", "", Unsupported, "vxlint never rewrites files from a config; golangci-lint would apply the fixes")
	}
	if d.str(m, "version") == "2" {
		p.formatNotes(d, d.obj(d.obj(m, "output"), "formats"), source)
		return
	}
	if len(d.strs(issues, "include")) > 0 {
		p.add(source, "issues.include", "", Unsupported, "vxlint applies only the revive comments exclusions of golangci-lint 1.64, so include re-enables nothing")
	}
	if len(d.list(d.obj(m, "output"), "formats")) > 0 {
		p.add(source, "output.formats", "", Unsupported, "vxlint prints one format to stdout, chosen with -format")
	}
}

func (p *plan) formatNotes(d *doc, formats map[string]any, source string) {
	names := make([]string, 0, len(formats))
	for n := range formats {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		f := d.obj(formats, n)
		if !slices.Contains(append(output.GolangciFormats, "text"), n) {
			p.add(source, "output.formats."+n, "", Unsupported, "vxlint has no "+n+" format")
			continue
		}
		if n == "junit-xml" && f["extended"] != nil && d.strictBool(f, "output.formats.junit-xml.extended", "extended") {
			p.add(source, "output.formats.junit-xml.extended", "", Unsupported, "vxlint has no junit-xml format")
		}
	}
}
