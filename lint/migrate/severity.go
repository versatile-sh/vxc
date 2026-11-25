package migrate

import (
	"errors"
	"fmt"
	"regexp"
)

func (p *plan) severityRules(d *doc, sev map[string]any, rs []map[string]any, v2 bool, source string) {
	if !v2 && d.flag(sev, "case-sensitive") {
		p.add(source, "severity.case-sensitive", "", Unsupported, "severity rules with text or source are not migrated")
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
