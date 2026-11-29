package migrate

type presetEntry struct {
	linter string
	text   string
}

var presetCatalog = map[string][]presetEntry{
	"comments": {
		{linter: "staticcheck", text: `ST1000|ST1020|ST1021|ST1022`},
		{linter: "revive", text: `exported .+ should have comment( \(or a comment on this block\))? or be unexported`},
		{linter: "revive", text: `package comment should be of the form ".+\.\.\."`},
		{linter: "revive", text: `comment on exported .+ should be of the form ".+\.\.\."`},
		{linter: "revive", text: `should have a package comment`},
	},
	"std-error-handling": {
		{linter: "errcheck", text: `(?i)Error return value of .((os\.)?(stdout|stderr)\..*|.*close|.*flush|os\.remove(all)?|.*print(f|ln)?|os\.(un)?setenv). is not checked`},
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
		{linter: "gosec", text: `G30[127]: Expect (directory permissions to be 0750|file permissions to be 0600) or less`},
	},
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
