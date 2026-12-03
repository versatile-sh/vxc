package migrate

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

func (p *plan) severityRules(d *doc, sev map[string]any, rs []map[string]any, v2 bool, source string) {
	if !v2 && d.flagStrict(sev, "case-sensitive") {
		p.add(source, "severity.case-sensitive", "", Migrated, "the text and source of severity rules are matched case sensitively")
	}
	for i, r := range rs {
		if err := severityRuleError(d, r); err != nil && d.err == nil {
			d.err = fmt.Errorf("%s: error in severity rule #%d: %w", d.path, i, err)
		}
	}
}

func severityRuleError(d *doc, r map[string]any) error {
	for _, k := range []string{"path", "path-except", "text", "source"} {
		if re := d.str(r, k); re != "" {
			if _, err := regexp.Compile(re); err != nil {
				return fmt.Errorf("invalid %s regex: %w", k, err)
			}
		}
	}
	if d.str(r, "path") != "" && d.str(r, "path-except") != "" {
		return errors.New("path and path-except should not be set at the same time")
	}
	return nil
}

func (p *plan) severityEntries(d *doc, sev map[string]any, rs []map[string]any, v2 bool, applied map[string]string) {
	fold := !v2 && !d.flagStrict(sev, "case-sensitive")
	for _, r := range rs {
		if r["path"] == nil && r["path-except"] == nil && r["text"] == nil && r["source"] == nil && !namesFormatter(d.strs(r, "linters")) {
			continue
		}
		e := outSeverity{outExclusion: exclusionFields(d, r, applied), Level: levelOf(d.str(r, "severity"))}
		if fold {
			e.Text, e.Source = caseInsensitive(e.Text), caseInsensitive(e.Source)
		}
		p.severities = append(p.severities, e)
	}
}

func namesFormatter(linters []string) bool {
	return slices.ContainsFunc(linters, func(l string) bool { return slices.Contains(formatterNames, l) })
}
