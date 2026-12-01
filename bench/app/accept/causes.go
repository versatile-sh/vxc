package accept

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// CauseRule is one line of accept/causes.jsonl: a known cause of differences, with the issue that tracks it.
type CauseRule struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Issue  string `json:"issue"`
	Path   string `json:"path"`
	Config string `json:"config"`
	Class  string `json:"class"`
	Linter string `json:"linter"`
	Match  string `json:"match"`
	// Accepted makes Accept turn the differences this line matches into known ones.
	Accepted bool `json:"accepted,omitempty"`
}

// Cause is one cause of differences across the run: the repositories and differences it hits.
type Cause struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Issue       string         `json:"issue"`
	Repos       int            `json:"repos"`
	Differences int            `json:"differences"`
	PathRepos   map[string]int `json:"pathRepos"`
	Examples    []string       `json:"examples"`
}

type causeRule struct {
	CauseRule
	re *regexp.Regexp
}

const causeExamples = 3

func compileCauses(rs []CauseRule) ([]causeRule, error) {
	out := make([]causeRule, 0, len(rs))
	for _, r := range rs {
		re, err := regexp.Compile(r.Match)
		if err != nil {
			return nil, fmt.Errorf("cause %s: %w", r.ID, err)
		}
		if r.ID == "" || r.Title == "" || !strings.Contains(r.Issue, "/issues/") {
			return nil, fmt.Errorf("cause %q needs an id, a title and an issue link", r.ID)
		}
		out = append(out, causeRule{CauseRule: r, re: re})
	}
	return out, nil
}

func diffText(d Difference) (linter, text string) {
	if d.Finding != nil {
		return d.Finding.Linter, d.Finding.Message
	}
	if d.File != "" {
		return "*", d.File + " " + d.Detail
	}
	return "*", d.Detail
}

func (r causeRule) matches(path, config string, d Difference) bool {
	linter, text := diffText(d)
	return (r.Path == "*" || r.Path == path) && (r.Config == "*" || r.Config == config) && (r.Class == "*" || r.Class == d.Class) &&
		(r.Linter == "*" || r.Linter == linter) && r.re.MatchString(text)
}

func autoCause(d Difference) (id, title string) {
	linter, _ := diffText(d)
	switch {
	case d.Class == classExit:
		return "auto/exit-code", "exit-code: a side failed or the exit codes differ (no cause line matched)"
	case d.Class == classFormatter:
		return "auto/formatter", "formatter: the formatters change other files or produce other content (no cause line matched)"
	case d.Finding != nil && d.Finding.Rule != "":
		id = "auto/" + d.Class + "/" + linter + "/" + d.Finding.Rule
	default:
		id = "auto/" + d.Class + "/" + linter
	}
	return id, strings.TrimPrefix(id, "auto/") + " (no cause line matched)"
}

// BreakdownRow counts the differences of one repository and path that share a cause, class, linter and check.
type BreakdownRow struct {
	Cause  string `json:"cause"`
	Class  string `json:"class"`
	Linter string `json:"linter,omitempty"`
	Rule   string `json:"rule,omitempty"`
	Count  int    `json:"count"`
}

func breakdownKey(repo, path string) string {
	return repo + "\x00" + path
}

// Causes assigns each difference a cause; it returns the ranked causes and the per-comparison breakdowns.
func Causes(rules []CauseRule, cmps []Comparison, configs map[string]string) ([]Cause, map[string][]BreakdownRow, error) {
	rs, err := compileCauses(rules)
	if err != nil {
		return nil, nil, err
	}
	meta := map[string]*Cause{}
	breakdowns := map[string][]BreakdownRow{}
	for _, c := range cmps {
		counts := map[BreakdownRow]int{}
		for _, d := range c.Differences {
			id, title, issue := "", "", ""
			for _, r := range rs {
				if d.Class != classKnown && r.matches(c.Path, configs[c.Repo], d) {
					id, title, issue = r.ID, r.Title, r.Issue
					break
				}
			}
			switch {
			case d.Class == classKnown:
				id, title = "known", "accepted in known-differences.jsonl"
			case id == "":
				id, title = autoCause(d)
			}
			m := meta[id]
			if m == nil {
				m = &Cause{ID: id, Title: title, Issue: issue, PathRepos: map[string]int{}, Examples: []string{}}
				meta[id] = m
			}
			if d.Class != classKnown && len(m.Examples) < causeExamples && !slices.ContainsFunc(m.Examples, func(e string) bool { return strings.HasPrefix(e, c.Repo+" (") }) {
				m.Examples = append(m.Examples, c.Repo+" ("+c.Path+"): "+describe(d))
			}
			row := BreakdownRow{Cause: id, Class: d.Class}
			if d.Finding != nil {
				row.Linter, row.Rule = d.Finding.Linter, d.Finding.Rule
			}
			counts[row]++
		}
		rows := make([]BreakdownRow, 0, len(counts))
		for r, n := range counts {
			r.Count = n
			rows = append(rows, r)
		}
		slices.SortFunc(rows, func(a, b BreakdownRow) int {
			return cmp.Or(strings.Compare(a.Cause, b.Cause), strings.Compare(a.Class, b.Class), strings.Compare(a.Linter, b.Linter), strings.Compare(a.Rule, b.Rule))
		})
		breakdowns[breakdownKey(c.Repo, c.Path)] = rows
	}
	return RankCauses(meta, breakdowns), breakdowns, nil
}

// RankCauses sums the breakdowns per cause, leaving known differences out, and ranks by repositories, then differences.
func RankCauses(meta map[string]*Cause, breakdowns map[string][]BreakdownRow) []Cause {
	repos := map[string]map[string]bool{}
	paths := map[string]map[string]map[string]bool{}
	diffs := map[string]int{}
	for key, rows := range breakdowns {
		repo, path, _ := strings.Cut(key, "\x00")
		for _, r := range rows {
			if r.Class == classKnown {
				continue
			}
			if repos[r.Cause] == nil {
				repos[r.Cause], paths[r.Cause] = map[string]bool{}, map[string]map[string]bool{}
			}
			if paths[r.Cause][path] == nil {
				paths[r.Cause][path] = map[string]bool{}
			}
			repos[r.Cause][repo], paths[r.Cause][path][repo] = true, true
			diffs[r.Cause] += r.Count
		}
	}
	out := make([]Cause, 0, len(repos))
	for _, id := range slices.Sorted(maps.Keys(repos)) {
		c := Cause{ID: id, PathRepos: map[string]int{}, Examples: []string{}}
		if m := meta[id]; m != nil {
			c = *m
			c.PathRepos = map[string]int{}
		}
		c.Repos, c.Differences = len(repos[id]), diffs[id]
		for p, rs := range paths[id] {
			c.PathRepos[p] = len(rs)
		}
		out = append(out, c)
	}
	slices.SortStableFunc(out, func(a, b Cause) int {
		return cmp.Or(cmp.Compare(b.Repos, a.Repos), cmp.Compare(b.Differences, a.Differences))
	})
	return out
}

// Accept turns each difference whose first matching cause line is accepted into a known one and derives the verdict
// again: known when only known differences are left, different when any other remains.
func Accept(c Comparison, rules []CauseRule, config string) (Comparison, error) {
	rs, err := compileCauses(rules)
	if err != nil {
		return c, err
	}
	c.Differences = slices.Clone(c.Differences)
	for i, d := range c.Differences {
		if d.Class == classKnown {
			continue
		}
		for _, r := range rs {
			if r.matches(c.Path, config, d) {
				if r.Accepted {
					c.Differences[i].Class, c.Differences[i].Known, c.Differences[i].Detail = classKnown, r.Issue, "would be "+d.Class+": "+r.Title
				}
				break
			}
		}
	}
	c.tally()
	return c, nil
}
