package migrate

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

// Report writes the text report of a migration to out: the sources read and the items by status, with their totals.
func Report(out io.Writer, sources []Source, items []Item) {
	fmt.Fprintln(out, "Sources")
	for _, s := range sources {
		fmt.Fprintf(out, "  %s  %s\n", s.Path, s.Kind)
	}
	if len(sources) == 0 {
		fmt.Fprintln(out, "  none found: looked for .golangci.{yml,yaml,toml,json}, revive.toml, .revive.toml and staticcheck.conf, here and in .config/lint and the module root")
	}
	var c Counts
	section := func(title string, st Status) int {
		var lines []string
		for _, it := range items {
			if it.Status != st {
				continue
			}
			l := "  " + it.Linter
			if it.Rule != "" {
				l += " -> " + it.Rule
			}
			if it.Note != "" {
				l += ": " + it.Note
			}
			lines = append(lines, l)
		}
		fmt.Fprintf(out, "\n%s (%d)\n%s", title, len(lines), strings.Join(lines, "\n"))
		if len(lines) > 0 {
			fmt.Fprintln(out)
		}
		return len(lines)
	}
	c.Migrated = section("Migrated", Migrated)
	c.Partial = section("Partial", Partial)
	c.Unsupported = section("Unsupported: keep running the original linter for these", Unsupported)
	fmt.Fprintf(out, "\nTotals: migrated=%d partial=%d unsupported=%d\n", c.Migrated, c.Partial, c.Unsupported)
}

// Lost lists what the proposed config does not carry in full: each unsupported or partial item, a linter or a setting such
// as issues.exclude, with "(partial)" after a partial one, once each, in report order.
func (r *Result) Lost() []string {
	var out []string
	for _, it := range r.Items {
		if it.Status == Migrated {
			continue
		}
		name := it.Linter
		if it.Status == Partial {
			name += " (partial)"
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}
