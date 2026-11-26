package migrate

import (
	"fmt"
	"sync"
)

type presetRule struct{ linter, text string }

var exclusionPresets = sync.OnceValue(func() map[string][]presetRule {
	return map[string][]presetRule{
		"comments": {
			{"staticcheck", "(ST1000|ST1020|ST1021|ST1022)"},
			{"revive", `exported (.+) should have comment( \(or a comment on this block\))? or be unexported`},
			{"revive", `package comment should be of the form "(.+)..."`},
			{"revive", `comment on exported (.+) should be of the form "(.+)..."`},
			{"revive", `should have a package comment`},
		},
		"std-error-handling": {
			{"errcheck", "(?i)Error return value of .((os\\.)?std(out|err)\\..*|.*Close|.*Flush|os\\.Remove(All)?|.*print(f|ln)?|os\\.(Un)?Setenv). is not checked"},
		},
		"common-false-positives": {
			{"gosec", "G103: Use of unsafe calls should be audited"},
			{"gosec", "G204: Subprocess launched with variable"},
			{"gosec", "G304: Potential file inclusion via variable"},
		},
		"legacy": {
			{"govet", "(possible misuse of unsafe.Pointer|should have signature)"},
			{"staticcheck", "SA4011"},
			{"gosec", "G104"},
			{"gosec", "(G301|G302|G307): Expect (directory permissions to be 0750|file permissions to be 0600) or less"},
		},
	}
})

func (p *plan) presets(d *doc, names []string, applied map[string]string) {
	for _, n := range names {
		rules, ok := exclusionPresets()[n]
		if !ok {
			if d.err == nil {
				d.err = fmt.Errorf("%s: invalid preset: %s", d.path, n)
			}
			return
		}
		p.presetRules(d, "", rules, applied)
	}
}

func (p *plan) presetRules(d *doc, linter string, rules []presetRule, applied map[string]string) {
	for _, r := range rules {
		if linter != "" && r.linter != linter {
			continue
		}
		ex, _ := exclusionOf(d, map[string]any{"linters": []any{r.linter}, "text": r.text}, applied)
		p.drops = append(p.drops, ex)
	}
}
