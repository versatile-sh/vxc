package migrate

import (
	"regexp"
	"strings"
)

type presetEntry struct {
	linter string
	text   string
}

var presetCatalog = map[string][]presetEntry{
	"comments": {
		{linter: "staticcheck", text: literalChoices("ST1000", "ST1020", "ST1021", "ST1022")},
		{linter: "revive", text: missingExportedComment()},
		{linter: "revive", text: malformedComment("package comment")},
		{linter: "revive", text: malformedComment(regexp.QuoteMeta("comment on exported ") + ".+")},
		{linter: "revive", text: `should have a package comment`},
	},
	"std-error-handling": {
		{linter: "errcheck", text: uncheckedStandardError()},
	},
	"common-false-positives": {
		{linter: "gosec", text: `G103: Use of unsafe calls should be audited`},
		{linter: "gosec", text: `G204: Subprocess launched with variable`},
		{linter: "gosec", text: `G304: Potential file inclusion via variable`},
	},
	"legacy": {
		{linter: "govet", text: `possible misuse of unsafe\.Pointer`},
		{linter: "govet", text: `should have signature`},
		{linter: "staticcheck", text: `SA4011`},
		{linter: "gosec", text: `G104`},
		{linter: "gosec", text: permissionWarning()},
	},
}

// literalChoices builds a regular expression from observed diagnostic text.
// Only the diagnostic's variable fields use regular expression operators.
func literalChoices(values ...string) string {
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = regexp.QuoteMeta(value)
	}
	return "(?:" + strings.Join(quoted, "|") + ")"
}

func missingExportedComment() string {
	const missing = " should have comment"
	const unexport = " or be unexported"
	return regexp.QuoteMeta("exported ") + ".+" +
		literalChoices(missing+unexport, missing+" (or a comment on this block)"+unexport)
}

func malformedComment(subjectPattern string) string {
	return subjectPattern + regexp.QuoteMeta(` should be of the form "`) + ".+" + regexp.QuoteMeta(`..."`)
}

func uncheckedStandardError() string {
	streams := literalChoices("stdout.", "stderr.", "os.stdout.", "os.stderr.") + ".*"
	suffixes := ".*" + literalChoices("close", "flush", "print", "printf", "println")
	exact := literalChoices("os.remove", "os.removeall", "os.setenv", "os.unsetenv")
	target := "(?:" + strings.Join([]string{streams, suffixes, exact}, "|") + ")"
	return "(?i:" + regexp.QuoteMeta("Error return value of ") + "." + target + "." +
		regexp.QuoteMeta(" is not checked") + ")"
}

func permissionWarning() string {
	return literalChoices("G301", "G302", "G307") + regexp.QuoteMeta(": Expect ") +
		literalChoices("directory permissions to be 0750", "file permissions to be 0600") +
		regexp.QuoteMeta(" or less")
}

func (p *plan) presets(d *doc, names []string, applied map[string]string) {
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if seen[name] {
			continue
		}
		entries, ok := presetCatalog[name]
		if !ok {
			d.failf("presets", "invalid preset: %s", name)
			return
		}
		seen[name] = true
		for _, e := range entries {
			linter := e.linter
			if mapped, ok := applied[linter]; ok {
				linter = mapped
			}
			p.drops = append(p.drops, outExclusion{
				Linters: []string{linter},
				Text:    e.text,
			})
		}
	}
}
