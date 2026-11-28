package accept

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

const (
	samplesPerClass = 3
	topLinters      = 8
)

// Summary is the committed result of a run over the pinned repositories, the shape schema/summary.schema.json describes.
type Summary struct {
	Schema    string         `json:"schema"`
	Date      string         `json:"date"`
	Command   string         `json:"command"`
	GoVersion string         `json:"goVersion"`
	Tools     []Tool         `json:"tools"`
	Verdicts  map[string]int `json:"verdicts"`
	Classes   map[string]int `json:"classes"`
	Repos     []RepoResult   `json:"repos"`
}

// LinterCount is the number of differences of one class from one linter.
type LinterCount struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

// RepoResult is one repository of a Summary: the verdict, both sides' totals and the largest differences.
type RepoResult struct {
	Repo          string            `json:"repo"`
	Path          string            `json:"path"`
	Commit        string            `json:"commit"`
	Stars         int               `json:"stars"`
	ConfigVersion string            `json:"configVersion"`
	GoFiles       int               `json:"goFiles"`
	Verdict       string            `json:"verdict"`
	Matched       int               `json:"matched"`
	Golangci      Totals            `json:"golangci"`
	Vxc           Totals            `json:"vxc"`
	Classes       map[string]int    `json:"classes"`
	Top           []LinterCount     `json:"top"`
	Samples       []Difference      `json:"samples"`
	Gaps          []string          `json:"gaps"`
	Overrides     map[string]string `json:"overrides"`
	Errors        []string          `json:"errors"`
}

func repoResult(r Repo, base, change Side, c Comparison) RepoResult {
	res := RepoResult{
		Repo: r.Repo, Path: c.Path, Commit: r.Commit, Stars: r.Stars, ConfigVersion: r.ConfigV, GoFiles: r.GoFiles, Verdict: c.Verdict,
		Matched: c.Matched, Golangci: c.Base, Vxc: c.Change, Classes: c.Classes, Top: []LinterCount{}, Samples: []Difference{},
		Overrides: map[string]string{SideGolangci: strings.Join(base.Overrides, "; "), change.Side: strings.Join(change.Overrides, "; ")},
		Errors:    []string{}, Gaps: c.Gaps,
	}
	for _, k := range slices.Sorted(maps.Keys(c.ByLinter)) {
		res.Top = append(res.Top, LinterCount{Key: k, Count: c.ByLinter[k]})
	}
	slices.SortStableFunc(res.Top, func(a, b LinterCount) int { return cmp.Compare(b.Count, a.Count) })
	res.Top = res.Top[:min(len(res.Top), topLinters)]
	seen := map[string]int{}
	for _, d := range c.Differences {
		if seen[d.Class] < samplesPerClass {
			seen[d.Class]++
			res.Samples = append(res.Samples, d)
		}
	}
	for _, s := range []Side{base, change} {
		for _, e := range s.Lint.Errors {
			res.Errors = append(res.Errors, s.Side+": "+e)
		}
	}
	res.Errors = res.Errors[:min(len(res.Errors), 6)]
	return res
}

func summarize(date, command string, tools []Tool, goVersion string, repos []RepoResult) Summary {
	s := Summary{Schema: summarySchema, Date: date, Command: command, GoVersion: goVersion, Tools: tools, Verdicts: map[string]int{}, Classes: map[string]int{}, Repos: repos}
	for _, r := range repos {
		s.Verdicts[r.Verdict]++
		for k, v := range r.Classes {
			s.Classes[k] += v
		}
	}
	return s
}

func secs(ms int64) string {
	return fmt.Sprintf("%.1f", float64(ms)/1000)
}

func mib(kib int64) string {
	return fmt.Sprintf("%d", kib/1024)
}

func classList(m map[string]int) string {
	var parts []string
	for _, c := range Classes {
		if m[c] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", c, m[c]))
		}
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

func cell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return s
}

func describe(d Difference) string {
	switch {
	case d.Finding != nil && d.Other != nil:
		return fmt.Sprintf("`%s:%d:%d` %s: golangci-lint %q at %d:%d, vxlint %q at %d:%d", d.Finding.File, d.Finding.Line, d.Finding.Col, d.Finding.Linter,
			d.Finding.Message, d.Finding.Line, d.Finding.Col, d.Other.Message, d.Other.Line, d.Other.Col)
	case d.Finding != nil:
		return fmt.Sprintf("`%s:%d:%d` %s (%s only): %q", d.Finding.File, d.Finding.Line, d.Finding.Col, d.Finding.Linter, d.Side, d.Finding.Message)
	case d.File != "":
		return fmt.Sprintf("`%s`: %s", d.File, d.Detail)
	}
	return d.Detail
}

// WriteReport renders a Summary as the Markdown report committed next to it.
func WriteReport(w io.Writer, s Summary) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# Acceptance run %s\n\n", s.Date)
	b.WriteString("golangci-lint and vxc on the same pinned commits of the repositories in `accept/repos.jsonl`. ")
	b.WriteString("Schema of the data: `accept/schema/summary.schema.json`; how to read it and rerun it: `accept/README.md`.\n\n")
	fmt.Fprintf(&b, "Command: `%s`. Go: %s.\n\n", s.Command, s.GoVersion)
	b.WriteString("| Tool | Version | sha256 |\n| --- | --- | --- |\n")
	for _, t := range s.Tools {
		fmt.Fprintf(&b, "| %s | %s | `%s` |\n", t.Name, cell(t.Version), t.SHA256)
	}
	fmt.Fprintf(&b, "\nVerdicts: %s. Differences: %s.\n\n", verdicts(s.Verdicts), classList(s.Classes))
	b.WriteString("| Repository | Stars | Config | Go files | vxc path | Verdict | Matched | golangci-lint | vxlint | Differences | fmt files (gl / vx) | lint wall s (gl / vx) | lint CPU s (gl / vx) | peak RSS MiB (gl / vx) |\n")
	b.WriteString("| --- | ---: | --- | ---: | --- | --- | ---: | ---: | ---: | --- | --- | --- | --- | --- |\n")
	for _, r := range s.Repos {
		fmt.Fprintf(&b, "| %s | %d | v%s | %d | %s | %s | %d | %d | %d | %s | %s | %s / %s | %s / %s | %s / %s |\n",
			r.Repo, r.Stars, r.ConfigVersion, r.GoFiles, r.Path, r.Verdict, r.Matched, r.Golangci.Findings, r.Vxc.Findings, classList(r.Classes),
			fmtFiles(r), secs(r.Golangci.LintWallMs), secs(r.Vxc.LintWallMs),
			secs(r.Golangci.LintCPUMs), secs(r.Vxc.LintCPUMs), mib(r.Golangci.LintRSSKiB), mib(r.Vxc.LintRSSKiB))
	}
	b.WriteString("\nTimings are one run each on a shared machine with warm caches where an earlier run left them: read them as orders of magnitude, not as a benchmark.\n")
	for _, r := range s.Repos {
		fmt.Fprintf(&b, "\n## %s, %s\n\n", r.Repo, r.Path)
		fmt.Fprintf(&b, "Commit `%s`, verdict **%s**, %d findings matched exactly.\n", r.Commit, r.Verdict, r.Matched)
		if len(r.Top) > 0 {
			b.WriteString("\nLargest differences (class/linter: count):\n\n")
			for _, t := range r.Top {
				fmt.Fprintf(&b, "- %s: %d\n", t.Key, t.Count)
			}
		}
		if len(r.Samples) > 0 {
			b.WriteString("\nSamples:\n\n")
			for _, d := range r.Samples {
				fmt.Fprintf(&b, "- %s: %s\n", d.Class, cell(describe(d)))
			}
		}
		if len(r.Gaps) > 0 {
			b.WriteString("\nConfiguration gaps reported by migrate:\n\n")
			for _, g := range r.Gaps {
				fmt.Fprintf(&b, "- %s\n", cell(g))
			}
		}
		for _, e := range r.Errors {
			fmt.Fprintf(&b, "\nError: %s\n", cell(e))
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func fmtFiles(r RepoResult) string {
	if !r.Vxc.FmtRan {
		return fmt.Sprintf("%d / no fmt step (formatter findings %d / %d)", r.Golangci.FmtChanged, r.Golangci.FormatFinds, r.Vxc.FormatFinds)
	}
	return fmt.Sprintf("%d / %d", r.Golangci.FmtChanged, r.Vxc.FmtChanged)
}

func verdicts(m map[string]int) string {
	var parts []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		parts = append(parts, fmt.Sprintf("%s %d", k, m[k]))
	}
	return strings.Join(parts, ", ")
}
