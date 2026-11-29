package accept

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

const (
	classKnown         = "known"
	classMissingLinter = "missing-linter"
	classIgnoredKey    = "ignored-config-key"
	classGenerated     = "generated-file"
	classPreset        = "exclusion-preset"
	classDepguard      = "depguard-default"
	classPosition      = "position"
	classMessage       = "message"
	classExtra         = "extra-finding"
	classMissing       = "missing-finding"
	classFormatter     = "formatter"
	classExit          = "exit-code"

	verdictIdentical = "identical"
	verdictDifferent = "different"
)

// Classes lists every difference class, in the order the report prints them.
var Classes = []string{
	classKnown, classMissingLinter, classIgnoredKey, classGenerated, classPreset, classDepguard,
	classPosition, classMessage, classExtra, classMissing, classFormatter, classExit,
}

type presetRule struct {
	preset, linter string
	re             *regexp.Regexp
}

var presetRules = []presetRule{
	{"comments", "staticcheck", regexp.MustCompile(`(ST1000|ST1020|ST1021|ST1022)`)},
	{"comments", "revive", regexp.MustCompile(`exported (.+) should have comment( \(or a comment on this block\))? or be unexported`)},
	{"comments", "revive", regexp.MustCompile(`package comment should be of the form "(.+)..."`)},
	{"comments", "revive", regexp.MustCompile(`comment on exported (.+) should be of the form "(.+)..."`)},
	{"comments", "revive", regexp.MustCompile(`should have a package comment`)},
	{"std-error-handling", "errcheck", regexp.MustCompile(`(?i)Error return value of .((os\.)?std(out|err)\..*|.*Close|.*Flush|os\.Remove(All)?|.*print(f|ln)?|os\.(Un)?Setenv). is not checked`)},
	{"common-false-positives", "gosec", regexp.MustCompile(`G103: Use of unsafe calls should be audited`)},
	{"common-false-positives", "gosec", regexp.MustCompile(`G204: Subprocess launched with variable`)},
	{"common-false-positives", "gosec", regexp.MustCompile(`G304: Potential file inclusion via variable`)},
	{"legacy", "govet", regexp.MustCompile(`(possible misuse of unsafe.Pointer|should have signature)`)},
	{"legacy", "staticcheck", regexp.MustCompile(`SA4011`)},
	{"legacy", "gosec", regexp.MustCompile(`G104`)},
	{"legacy", "gosec", regexp.MustCompile(`(G301|G302|G307): Expect (directory permissions to be 0750|file permissions to be 0600) or less`)},
}

func presetFor(presets []string, f Finding) string {
	for _, p := range presetRules {
		if p.linter == f.Linter && slices.Contains(presets, p.preset) && p.re.MatchString(f.Message) {
			return p.preset
		}
	}
	return ""
}

type knownRule struct {
	Known
	re *regexp.Regexp
}

func compileKnown(ks []Known) ([]knownRule, error) {
	out := make([]knownRule, 0, len(ks))
	for _, k := range ks {
		re, err := regexp.Compile(k.Match)
		if err != nil {
			return nil, fmt.Errorf("known difference %q: %w", k.Match, err)
		}
		if k.Reason == "" || !strings.Contains(k.Link, "DIVERGENCES.md#") {
			return nil, fmt.Errorf("known difference %q needs a reason and a link to a lint/DIVERGENCES.md anchor", k.Match)
		}
		out = append(out, knownRule{Known: k, re: re})
	}
	return out, nil
}

func (k knownRule) matches(repo, class, linter, text string) bool {
	return (k.Repo == "*" || strings.EqualFold(k.Repo, repo)) &&
		(k.Linter == "*" || k.Linter == linter) &&
		(k.Kind == "*" || k.Kind == class) &&
		k.re.MatchString(text)
}

type migration struct {
	ported  map[string]bool
	partial map[string]bool
}

func newMigration(notes []Note) migration {
	m := migration{ported: map[string]bool{}, partial: map[string]bool{}}
	for _, n := range notes {
		if n.Tool != "vxlint" {
			continue
		}
		switch n.Status {
		case "migrated":
			m.ported[n.Linter] = true
		case "partial":
			m.ported[n.Linter] = true
			m.partial[n.Linter] = true
		}
		for _, prefix := range []string{"settings.", "linters.settings.", "linters-settings."} {
			if rest, ok := strings.CutPrefix(n.Linter, prefix); ok && n.Status != "migrated" {
				name, _, _ := strings.Cut(rest, ".")
				m.partial[name] = true
			}
		}
	}
	return m
}

type comparer struct {
	repo   string
	known  []knownRule
	mig    migration
	ported bool
	out    []Difference
}

func (c *comparer) add(class, side string, f, other *Finding, detail string) {
	d := Difference{Class: class, Side: side, Finding: f, Other: other, Detail: detail}
	linter, text := "", detail
	if f != nil {
		linter, text = f.Linter, f.Message
	}
	for _, k := range c.known {
		if k.matches(c.repo, class, linter, text) {
			d.Class, d.Known, d.Detail = classKnown, k.Link, "would be "+class+": "+k.Reason
			break
		}
	}
	c.out = append(c.out, d)
}

func (c *comparer) addFile(class, file, detail string) {
	d := Difference{Class: class, Side: "both", File: file, Detail: detail}
	text := file
	if file == "" {
		text = detail
	}
	for _, k := range c.known {
		if k.matches(c.repo, class, "*", text) {
			d.Class, d.Known, d.Detail = classKnown, k.Link, "would be "+class+": "+k.Reason
			break
		}
	}
	c.out = append(c.out, d)
}

// Compare classifies every difference between the golangci-lint side and one vxc side of one repository.
func Compare(base, change Side, known []Known) (Comparison, error) {
	rules, err := compileKnown(known)
	if err != nil {
		return Comparison{}, err
	}
	c := &comparer{repo: base.Repo, known: rules}
	if change.Side == SideMigrate && !slices.Contains(change.Overrides, noConfigNote) {
		c.mig = newMigration(change.Notes)
		c.ported = true
	}
	a, b, matched := exact(base.Lint.Findings, change.Lint.Findings)
	a, b = c.pair(a, b, func(f Finding) string { return fmt.Sprintf("%s\x00%s\x00%d\x00%d", f.File, f.Linter, f.Line, f.Col) }, classMessage)
	a, b = c.pair(a, b, func(f Finding) string { return f.File + "\x00" + f.Linter + "\x00" + f.Message }, classPosition)
	for i := range a {
		c.onlyBase(a[i])
	}
	for i := range b {
		c.onlyChange(b[i], base.Lint.Presets, change.Side)
	}
	if base.Fmt.Ran && change.Fmt.Ran {
		c.formatter(base.Fmt, change.Fmt)
	} else {
		c.formatterFindings(base.Lint.FormatterFindings, change.Lint.FormatterFindings, change.Side)
	}
	for _, s := range []Side{base, change} {
		if f := Failures(s); len(f) > 0 {
			c.addFile(classExit, "", s.Side+" failed: "+strings.Join(f[:min(2, len(f))], "; "))
		}
	}
	if base.Lint.Exit != change.Lint.Exit {
		c.addFile(classExit, "", fmt.Sprintf("lint exit %d (golangci-lint) vs %d (vxlint)%s", base.Lint.Exit, change.Lint.Exit, firstError(base, change)))
	}
	if base.Fmt.Ran && change.Fmt.Ran && base.Fmt.Exit != change.Fmt.Exit {
		c.addFile(classExit, "", fmt.Sprintf("fmt exit %d (golangci-lint fmt) vs %d (vxfmt)", base.Fmt.Exit, change.Fmt.Exit))
	}
	cmp := c.result(base, change, matched)
	cmp.Gaps = gaps(base, change)
	return cmp, nil
}

// Failures lists what went wrong on a side: a step that did not run or was killed, a migrate, lint or fmt step that
// exited with an error status, and the errors the side recorded. A failed side never compares as identical.
func Failures(s Side) []string {
	var out []string
	for _, st := range s.Steps {
		bad := st.Exit < 0 || st.Error != ""
		switch st.Name {
		case "lint", "vxlint migrate", "vxfmt migrate":
			bad = bad || st.Exit > 1
		case "fmt", "migrate":
			bad = bad || st.Exit != 0
		}
		if bad {
			out = append(out, fmt.Sprintf("%s exited %d %s", st.Name, st.Exit, st.Error))
		}
	}
	return append(out, s.Lint.Errors...)
}

func fileLinter(f Finding) string {
	return f.File + "\x00" + f.Linter
}

func (c *comparer) formatterFindings(a, b []Finding, path string) {
	inA, inB := map[string]bool{}, map[string]bool{}
	for _, f := range a {
		inA[fileLinter(f)] = true
	}
	for _, f := range b {
		inB[fileLinter(f)] = true
	}
	seen := map[string]bool{}
	for i := range a {
		if k := fileLinter(a[i]); !inB[k] && !seen[k] {
			seen[k] = true
			c.add(classFormatter, SideGolangci, &a[i], nil, "golangci-lint run reports this file unformatted, vxlint does not")
		}
	}
	for i := range b {
		if k := fileLinter(b[i]); !inA[k] && !seen[k] {
			seen[k] = true
			c.add(classFormatter, path, &b[i], nil, "vxlint reports this file unformatted, golangci-lint run does not")
		}
	}
}

func (c *comparer) onlyBase(f Finding) {
	switch {
	case f.Generated:
		c.add(classGenerated, SideGolangci, &f, nil, "in a generated file")
	case f.Linter == "depguard" && strings.Contains(f.Message, "from list 'Main'"):
		c.add(classDepguard, SideGolangci, &f, nil, "golangci-lint's depguard applies its default Main list when the config has no depguard rules")
	case c.ported && !c.mig.ported[f.Linter]:
		c.add(classMissingLinter, SideGolangci, &f, nil, "vxc migrate did not port "+f.Linter)
	case c.mig.partial[f.Linter]:
		c.add(classIgnoredKey, SideGolangci, &f, nil, "vxc migrate ported "+f.Linter+" without some of its settings")
	default:
		c.add(classMissing, SideGolangci, &f, nil, "")
	}
}

func (c *comparer) onlyChange(f Finding, presets []string, path string) {
	switch p := presetFor(presets, f); {
	case f.Generated:
		c.add(classGenerated, path, &f, nil, "in a generated file")
	case p != "":
		c.add(classPreset, path, &f, nil, "golangci-lint drops it with the exclusion preset "+p)
	case c.mig.partial[f.Linter]:
		c.add(classIgnoredKey, path, &f, nil, "vxc migrate ported "+f.Linter+" without some of its settings")
	default:
		c.add(classExtra, path, &f, nil, "")
	}
}

func gaps(base, change Side) []string {
	out := []string{}
	seen := map[string]bool{}
	addGap := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, n := range change.Notes {
		if n.Status == "migrated" {
			continue
		}
		g := n.Tool + " migrate: " + n.Linter + " " + n.Status
		if n.Note != "" {
			g += ": " + n.Note
		}
		addGap(g)
	}
	if slices.Contains(change.Overrides, noCapsWritten) {
		addGap(noCapsWritten + ": golangci-lint caps at 3 per message and 50 per linter unless the config sets them, vxlint does not cap")
	}
	if change.Side == SideMigrate && len(base.Lint.FormatterFindings) > 0 && len(change.Lint.FormatterFindings) == 0 {
		addGap(fmt.Sprintf("golangci-lint run reports %d unformatted files as findings; with vxc.yml the formatters move to fmt: and vxlint reports none (the fmt comparison covers them)", len(base.Lint.FormatterFindings)))
	}
	return out
}

func firstError(sides ...Side) string {
	for _, s := range sides {
		if len(s.Lint.Errors) > 0 {
			return "; " + s.Side + ": " + s.Lint.Errors[0]
		}
	}
	return ""
}

func key(f Finding) string {
	return fmt.Sprintf("%s\x00%d\x00%d\x00%s\x00%s", f.File, f.Line, f.Col, f.Linter, f.Message)
}

func exact(a, b []Finding) (onlyA, onlyB []Finding, matched int) {
	count := map[string]int{}
	for _, f := range b {
		count[key(f)]++
	}
	for _, f := range a {
		if k := key(f); count[k] > 0 {
			count[k]--
			matched++
			continue
		}
		onlyA = append(onlyA, f)
	}
	left := map[string]int{}
	for _, f := range a {
		left[key(f)]++
	}
	for _, f := range b {
		if k := key(f); left[k] > 0 {
			left[k]--
			continue
		}
		onlyB = append(onlyB, f)
	}
	return onlyA, onlyB, matched
}

func (c *comparer) pair(a, b []Finding, group func(Finding) string, class string) (restA, restB []Finding) {
	byGroup := map[string][]int{}
	for i, f := range b {
		g := group(f)
		byGroup[g] = append(byGroup[g], i)
	}
	used := make([]bool, len(b))
	for i := range a {
		f := a[i]
		best := -1
		for _, j := range byGroup[group(f)] {
			if !used[j] && (best < 0 || distance(f, b[j]) < distance(f, b[best])) {
				best = j
			}
		}
		if best < 0 {
			restA = append(restA, f)
			continue
		}
		used[best] = true
		o := b[best]
		c.add(class, "both", &f, &o, "")
	}
	for j, f := range b {
		if !used[j] {
			restB = append(restB, f)
		}
	}
	return restA, restB
}

func distance(a, b Finding) int {
	return abs(a.Line-b.Line)*1000 + abs(a.Col-b.Col)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func (c *comparer) formatter(a, b Fmt) {
	ha, hb := map[string]string{}, map[string]string{}
	for _, f := range a.Changed {
		ha[f.File] = f.SHA256
	}
	for _, f := range b.Changed {
		hb[f.File] = f.SHA256
	}
	files := slices.Sorted(maps.Keys(ha))
	for f := range hb {
		if _, ok := ha[f]; !ok {
			files = append(files, f)
		}
	}
	slices.Sort(files)
	for _, f := range files {
		x, inA := ha[f]
		y, inB := hb[f]
		switch {
		case inA && !inB:
			c.addFile(classFormatter, f, "golangci-lint fmt changes it, vxfmt does not")
		case !inA && inB:
			c.addFile(classFormatter, f, "vxfmt changes it, golangci-lint fmt does not")
		case x != y:
			c.addFile(classFormatter, f, "both change it, to different content")
		}
	}
}

func totals(s Side) Totals {
	t := Totals{
		Findings: len(s.Lint.Findings), LintExit: s.Lint.Exit, FmtRan: s.Fmt.Ran, FmtChanged: len(s.Fmt.Changed), FmtExit: s.Fmt.Exit,
		Errors: len(s.Lint.Errors), FormatFinds: len(s.Lint.FormatterFindings),
	}
	for _, st := range s.Steps {
		switch st.Name {
		case "lint":
			t.LintWallMs, t.LintCPUMs, t.LintRSSKiB = st.WallMs, st.CPUMs, max(st.MaxRSSKiB, st.TreeRSSKiB)
		case "fmt":
			t.FmtWallMs = st.WallMs
		}
	}
	return t
}

func (c *comparer) result(base, change Side, matched int) Comparison {
	cmp := Comparison{
		Schema: comparisonSchema, Path: change.Side, Repo: base.Repo, Commit: base.Commit, Verdict: verdictIdentical, Matched: matched,
		Base: totals(base), Change: totals(change), Classes: map[string]int{}, ByLinter: map[string]int{}, Differences: c.out,
	}
	if cmp.Differences == nil {
		cmp.Differences = []Difference{}
	}
	for _, d := range c.out {
		cmp.Classes[d.Class]++
		linter := "fmt"
		if d.Finding != nil {
			linter = d.Finding.Linter
		} else if d.Class == classExit {
			linter = "exit"
		}
		cmp.ByLinter[d.Class+"/"+linter]++
		if d.Class != classKnown {
			cmp.Verdict = verdictDifferent
		}
	}
	return cmp
}
