package migrate

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/golangcisettings"
)

func rejectTypecheck(d *doc, linters map[string]any) {
	for _, k := range []string{"enable", "disable"} {
		if slices.Contains(d.strs(linters, k), "typecheck") {
			d.failf(k, "can't load config: typecheck is not a linter, it cannot be enabled or disabled")
			return
		}
	}
}

func unknownLinters(d *doc, sel selection, custom map[string]any) {
	known := d.allLinters()
	var unknown []string
	for _, n := range slices.Concat(sel.enable, sel.disable) {
		if _, ok := custom[n]; !ok && !slices.Contains(known, n) {
			unknown = append(unknown, n)
		}
	}
	if len(unknown) > 0 && d.err == nil && len(known) > 0 {
		d.err = &golangcisettings.Error{Section: golangcisettings.Linters, Text: fmt.Sprintf("unknown linters: '%v', run 'golangci-lint help linters' to see the list of supported linters", strings.Join(unknown, ","))}
	}
}

func (p *plan) onlyNegations(source, linter string, checks []string) {
	if len(checks) == 0 || slices.ContainsFunc(checks, func(c string) bool { return !strings.HasPrefix(c, "-") }) {
		return
	}
	p.add(source, linter+".checks", "", Migrated, "lists only negations ("+strings.Join(checks, ", ")+"), so golangci-lint runs none of its checks and neither does vxlint; start the list with \"all\" to keep the others")
}

var v1Dropped = map[string][]string{
	"errcheck":   {"ignore"},
	"exhaustive": {"check-generated"},
	"gosec":      {"exclude-generated"},
	"revive":     {"ignore-generated-header"},
	"unparam":    {"algo"},
	"unused":     {"check-exported", "go"},
}

func v1Settings(name string, s map[string]any) map[string]any {
	words, ok := s["ignore-words"]
	if name != "misspell" || !ok {
		return s
	}
	out := maps.Clone(s)
	delete(out, "ignore-words")
	rules, _ := out["ignore-rules"].([]any)
	switch w := words.(type) {
	case []any:
		rules = append(slices.Clone(rules), w...)
	case nil:
	default:
		rules = append(slices.Clone(rules), w)
	}
	out["ignore-rules"] = rules
	return out
}

func (p *plan) droppedStatus(name string, dropped []string) (Status, string) {
	if len(dropped) == 0 {
		return Migrated, ""
	}
	if !p.v1 {
		return Migrated, "golangci-lint ignores the unknown settings " + strings.Join(dropped, ", ") + " and keeps the others; so does vxlint"
	}
	var kept []string
	for _, k := range dropped {
		if !slices.Contains(v1Dropped[name], k) {
			kept = append(kept, k)
		}
	}
	if len(kept) == 0 {
		return Migrated, "golangci-lint migrate drops the golangci-lint 1.64 settings " + strings.Join(dropped, ", ") + "; so does vxlint"
	}
	return Partial, "the golangci-lint 1.64 settings " + strings.Join(kept, ", ") + " are not carried: golangci-lint 2.15.0 has no such key, and golangci-lint migrate may convert them; check them by hand"
}

func (p *plan) newCodeKeys(d *doc, issues map[string]any, source string) {
	patch, base, rev := d.str(issues, "new-from-patch"), d.str(issues, "new-from-merge-base"), d.str(issues, "new-from-rev")
	onlyNew := issues["new"] != nil && d.flagStrict(issues, "new")
	whole := issues["whole-files"] != nil && d.flagStrict(issues, "whole-files")
	nc := &p.newCode
	switch {
	case patch != "":
		nc.FromPatch = patch
	case base != "":
		nc.FromMergeBase = base
	case rev != "":
		nc.FromRev = rev
	default:
		nc.New = onlyNew
	}
	active := nc.New || nc.FromRev != "" || nc.FromMergeBase != "" || nc.FromPatch != ""
	nc.WholeFiles = active && whole
	for _, k := range []struct {
		key  string
		set  bool
		used bool
	}{
		{"new", onlyNew, nc.New},
		{"new-from-rev", rev != "", nc.FromRev != ""},
		{"new-from-merge-base", base != "", nc.FromMergeBase != ""},
		{"new-from-patch", patch != "", nc.FromPatch != ""},
		{"whole-files", whole, nc.WholeFiles},
	} {
		switch {
		case !k.set:
		case k.used:
			p.add(source, "issues."+k.key, "", Migrated, "written as "+k.key)
		case k.key == "whole-files":
			p.add(source, "issues."+k.key, "", Migrated, "changes nothing without a new-code filter, as in golangci-lint")
		default:
			p.add(source, "issues."+k.key, "", Migrated, "not written: another new-code key wins, as in golangci-lint (new-from-patch, then new-from-merge-base, then new-from-rev, then new)")
		}
	}
}

var excPresets = map[string]string{
	"EXC0001": "std-error-handling",
	"EXC0004": "legacy", "EXC0005": "legacy", "EXC0008": "legacy", "EXC0009": "legacy",
	"EXC0006": "common-false-positives", "EXC0007": "common-false-positives", "EXC0010": "common-false-positives",
	"EXC0011": "comments", "EXC0012": "comments", "EXC0013": "comments", "EXC0014": "comments", "EXC0015": "comments",
}

func (p *plan) v1Presets(d *doc, issues map[string]any, source string, applied map[string]string) {
	if issues["exclude-use-default"] != nil && !d.flagStrict(issues, "exclude-use-default") {
		return
	}
	names := []string{"comments", "common-false-positives", "legacy", "std-error-handling"}
	var whole []string
	for _, id := range d.strs(issues, "include") {
		if n, ok := excPresets[id]; ok && slices.Contains(names, n) {
			names = slices.DeleteFunc(names, func(s string) bool { return s == n })
			whole = append(whole, id+" drops the whole "+n+" preset")
		}
	}
	p.presets(d, names, applied)
	note := "golangci-lint 1.64's default exclusions, written as the exclusions of the presets " + strings.Join(names, ", ") + ", as golangci-lint migrate converts them"
	if len(whole) > 0 {
		note += "; in issues.include, " + strings.Join(whole, ", ") + ", as golangci-lint migrate does"
	}
	if len(names) > 0 || len(whole) > 0 {
		p.add(source, "issues.exclude-use-default", "", Migrated, note)
	}
	if len(d.strs(issues, "include")) > 0 {
		p.add(source, "issues.include", "", Migrated, "applied to the presets above, as golangci-lint migrate applies it")
	}
}

func v1Generated(d *doc, issues map[string]any) string {
	switch v := d.str(issues, "exclude-generated"); v {
	case "", "lax":
		return "lax"
	case "strict", "disable":
		return v
	}
	return "lax"
}

var v1SettingsKeys = []string{
	"asasalint", "bidichk", "copyloopvar", "cyclop", "decorder", "depguard", "dogsled", "dupl", "dupword", "errcheck",
	"errchkjson", "errorlint", "exhaustive", "exhaustruct", "fatcontext", "forbidigo", "funlen", "ginkgolinter", "gocognit",
	"gochecksumtype", "goconst", "gocritic", "gocyclo", "godot", "godox", "goheader", "gomoddirectives", "gomodguard", "gosec",
	"gosimple", "gosmopolitan", "govet", "grouper", "iface", "importas", "inamedparam", "interfacebloat", "ireturn", "lll",
	"loggercheck", "maintidx", "makezero", "misspell", "mnd", "musttag", "nakedret", "nestif", "nilnil", "nlreturn",
	"nolintlint", "nonamedreturns", "paralleltest", "perfsprint", "prealloc", "predeclared", "promlinter", "protogetter",
	"reassign", "recvcheck", "revive", "rowserrcheck", "sloglint", "spancheck", "staticcheck", "stylecheck", "tagalign",
	"tagliatelle", "tenv", "testifylint", "testpackage", "thelper", "unconvert", "unparam", "unused", "usestdlibvars",
	"usetesting", "varnamelen", "whitespace", "wrapcheck", "wsl", "custom", "gci", "gofmt", "gofumpt", "goimports",
}

func (p *plan) v1KnownSettings(s map[string]any, source string) map[string]any {
	var dropped []string
	for k := range s {
		if !slices.Contains(v1SettingsKeys, k) {
			dropped = append(dropped, k)
		}
	}
	if len(dropped) == 0 {
		return s
	}
	slices.Sort(dropped)
	out := maps.Clone(s)
	for _, k := range dropped {
		delete(out, k)
		if k == "gomnd" {
			continue
		}
		p.add(source, "linters-settings."+k, "", Migrated, "golangci-lint migrate drops it: golangci-lint 1.64 has no settings for "+k+", so "+k+" runs with its defaults; so does vxlint")
	}
	return out
}
