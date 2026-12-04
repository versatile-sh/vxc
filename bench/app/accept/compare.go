package accept

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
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
	classRule          = "rule"
	classExtra         = "extra-finding"
	classMissing       = "missing-finding"
	classFormatter     = "formatter"
	classExit          = "exit-code"

	verdictIdentical = "identical"
	verdictDifferent = "different"
	verdictKnown     = "known"
)

// Classes lists every difference class, in the order the report prints them.
var Classes = []string{
	classKnown, classMissingLinter, classIgnoredKey, classGenerated, classPreset, classDepguard,
	classPosition, classMessage, classRule, classExtra, classMissing, classFormatter, classExit,
}

func presetFor(presets []string, f Finding) string {
	for _, name := range presets {
		if matchesPreset(name, f.Linter, f.Message) {
			return name
		}
	}
	return ""
}

func matchesPreset(name, linter, msg string) bool {
	switch name {
	case "comments":
		return matchesCommentsPreset(linter, msg)
	case "std-error-handling":
		return linter == "errcheck" && matchesStdErrorHandling(msg)
	case "common-false-positives":
		return linter == "gosec" && matchesCommonFalsePositives(msg)
	case "legacy":
		return matchesLegacyPreset(linter, msg)
	default:
		return false
	}
}

func matchesCommentsPreset(linter, msg string) bool {
	switch linter {
	case "staticcheck":
		return strings.Contains(msg, "ST1000") ||
			strings.Contains(msg, "ST1020") ||
			strings.Contains(msg, "ST1021") ||
			strings.Contains(msg, "ST1022")
	case "revive":
		if strings.Contains(msg, "should have a package comment") {
			return true
		}
		if hasNonEmptyBetween(msg, "exported ", " should have comment or be unexported") ||
			hasNonEmptyBetween(msg, "exported ", " should have comment (or a comment on this block) or be unexported") {
			return true
		}
		if hasQuotedEllipsisAfter(msg, `package comment should be of the form "`) {
			return true
		}
		return hasCommentOnExportedForm(msg)
	default:
		return false
	}
}

func hasNonEmptyBetween(s, left, right string) bool {
	for {
		i := strings.Index(s, left)
		if i < 0 {
			return false
		}
		rest := s[i+len(left):]
		if j := strings.Index(rest, right); j > 0 {
			return true
		}
		s = rest
	}
}

func hasQuotedEllipsisAfter(s, prefix string) bool {
	for {
		i := strings.Index(s, prefix)
		if i < 0 {
			return false
		}
		rest := s[i+len(prefix):]
		if j := strings.Index(rest, `..."`); j > 0 {
			return true
		}
		s = rest
	}
}

func hasCommentOnExportedForm(s string) bool {
	const head = "comment on exported "
	const mid = ` should be of the form "`
	for {
		i := strings.Index(s, head)
		if i < 0 {
			return false
		}
		rest := s[i+len(head):]
		if j := strings.Index(rest, mid); j > 0 {
			after := rest[j+len(mid):]
			if k := strings.Index(after, `..."`); k > 0 {
				return true
			}
		}
		s = rest
	}
}

func matchesStdErrorHandling(msg string) bool {
	lower := strings.Map(foldASCIILiteral, msg)
	const head = "error return value of "
	const tail = " is not checked"
	for {
		i := strings.Index(lower, head)
		if i < 0 {
			return false
		}
		rest := lower[i+len(head):]
		if end := strings.Index(rest, tail); end > 0 {
			seg := rest[:end]
			_, w1 := utf8.DecodeRuneInString(seg)
			_, w2 := utf8.DecodeLastRuneInString(seg)
			if w1+w2 <= len(seg) && !strings.ContainsRune(seg, '\n') {
				if isStdIgnoredCall(seg[w1 : len(seg)-w2]) {
					return true
				}
			}
		}
		lower = rest
	}
}

func foldASCIILiteral(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + ('a' - 'A')
	}
	if r > unicode.MaxASCII {
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			if next >= 'a' && next <= 'z' {
				return next
			}
		}
	}
	return r
}

func isStdIgnoredCall(target string) bool {
	if strings.HasPrefix(target, "stdout.") ||
		strings.HasPrefix(target, "stderr.") ||
		strings.HasPrefix(target, "os.stdout.") ||
		strings.HasPrefix(target, "os.stderr.") {
		return true
	}
	if strings.HasSuffix(target, "close") ||
		strings.HasSuffix(target, "flush") ||
		strings.HasSuffix(target, "print") ||
		strings.HasSuffix(target, "printf") ||
		strings.HasSuffix(target, "println") {
		return true
	}
	switch target {
	case "os.remove", "os.removeall", "os.setenv", "os.unsetenv":
		return true
	}
	return false
}

func matchesCommonFalsePositives(msg string) bool {
	return strings.Contains(msg, "G103: Use of unsafe calls should be audited") ||
		strings.Contains(msg, "G204: Subprocess launched with variable") ||
		strings.Contains(msg, "G304: Potential file inclusion via variable")
}

func matchesLegacyPreset(linter, msg string) bool {
	switch linter {
	case "govet":
		return strings.Contains(msg, "possible misuse of unsafe.Pointer") ||
			strings.Contains(msg, "should have signature")
	case "staticcheck":
		return strings.Contains(msg, "SA4011")
	case "gosec":
		if strings.Contains(msg, "G104") {
			return true
		}
		for _, code := range []string{"G301", "G302", "G307"} {
			if strings.Contains(msg, code+": Expect directory permissions to be 0750 or less") ||
				strings.Contains(msg, code+": Expect file permissions to be 0600 or less") {
				return true
			}
		}
		return false
	default:
		return false
	}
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
	a, b = c.pairRules(a, b)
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
	sameFailure := len(failedSteps(base)) > 0 && slices.Equal(failedSteps(base), failedSteps(change)) && !crashed(base) && !crashed(change)
	for _, s := range []Side{base, change} {
		if f := Failures(s); len(f) > 0 {
			how := " failed: "
			if sameFailure {
				how = " failed the same way as the other side: "
			}
			c.addFile(classExit, "", s.Side+how+strings.Join(f[:min(2, len(f))], "; "))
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
		if badStep(st) {
			out = append(out, fmt.Sprintf("%s exited %d %s", st.Name, st.Exit, st.Error))
		}
	}
	return append(out, s.Lint.Errors...)
}

func badStep(st Step) bool {
	bad := st.Exit < 0 || st.Error != ""
	switch st.Name {
	case "lint", "vxlint migrate", "vxfmt migrate":
		bad = bad || st.Exit > 1
	case "fmt", "migrate":
		bad = bad || st.Exit != 0
	}
	return bad
}

var crashSignature = regexp.MustCompile(`panic:|goroutine \d|typed-ir-panic|internal error|SIGSEGV|fatal error: runtime|runtime error:`)

func crashed(s Side) bool {
	return slices.ContainsFunc(Failures(s), crashSignature.MatchString)
}

func failedSteps(s Side) []string {
	var out []string
	for _, st := range s.Steps {
		if badStep(st) {
			out = append(out, fmt.Sprintf("%s %d", st.Name, st.Exit))
		}
	}
	return out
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

func (c *comparer) pairRules(a, b []Finding) (restA, restB []Finding) {
	used := make([]bool, len(b))
	for i := range a {
		best := -1
		for k, o := range b {
			if !used[k] && sameLineOtherRule(a[i], o) && (best < 0 || distance(a[i], o) < distance(a[i], b[best])) {
				best = k
			}
		}
		if best < 0 {
			restA = append(restA, a[i])
			continue
		}
		used[best] = true
		c.add(classRule, "both", &a[i], &b[best], "")
	}
	for j, f := range b {
		if !used[j] {
			restB = append(restB, f)
		}
	}
	return restA, restB
}

func orderedRule(rule string) bool {
	return rule == "exported" || rule == "unused-parameter" || rule == "receiver-naming"
}

func sameLineOtherRule(a, b Finding) bool {
	return a.Linter == "revive" && b.Linter == "revive" && a.File == b.File && a.Line == b.Line && a.Rule != b.Rule && orderedRule(a.Rule) && orderedRule(b.Rule)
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
	for _, finding := range s.Lint.Findings {
		if linter, _, _ := strings.Cut(finding.Linter, "/"); linter == "typecheck" {
			t.TypecheckFinds++
		}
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
	cmp.tally()
	return cmp
}

func (c *Comparison) tally() {
	c.Classes, c.ByLinter, c.Verdict = map[string]int{}, map[string]int{}, verdictIdentical
	for _, d := range c.Differences {
		c.Classes[d.Class]++
		linter := "fmt"
		if d.Finding != nil {
			linter = d.Finding.Linter
		} else if d.Class == classExit {
			linter = "exit"
		}
		c.ByLinter[d.Class+"/"+linter]++
		switch {
		case d.Class != classKnown:
			c.Verdict = verdictDifferent
		case c.Verdict == verdictIdentical:
			c.Verdict = verdictKnown
		}
	}
}
