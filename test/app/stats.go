package app

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"

	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/trace"
)

type statRow struct {
	Name    string  `json:"name"`
	Seconds float64 `json:"seconds"`
	RSSKiB  int64   `json:"rss_kib,omitempty"`
	Passes  int     `json:"passes,omitempty"`
	Fails   int     `json:"fails,omitempty"`
}

// Stats is what vxtest stats prints: the slowest packages and tests and the tests that both passed and failed.
type Stats struct {
	Packages []statRow `json:"packages"`
	Tests    []statRow `json:"tests"`
	Flaky    []statRow `json:"flaky"`
}

// StatsCmd runs vxtest stats in dir and returns the exit code.
func StatsCmd(ctx context.Context, dir string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("vxtest stats", flag.ContinueOnError)
	fs.SetOutput(stderr)
	top := fs.Int("top", 10, "rows per list")
	format := fs.String("format", "text", "text or json")
	dirFlag := fs.String("cache", defaultCache(envFrom(ctx)), "directory of the result cache")
	from := fs.String("from", "", "with -phases: read this --trace file instead of the last run in the cache")
	htmlFile := fs.String("html", "", "with -phases: also write a self-contained HTML page of the phases to this file")
	phases := fs.Bool("phases", false, "the phases of the last run: select, compile, link, vet, test, per phase and for the costliest packages")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if v, ok := configValue(dir, "cache"); ok && getenv(ctx, envOf["cache"]) == "" && !isSet(fs, "cache") {
		*dirFlag = v
	}
	if *phases {
		path := *from
		if path == "" {
			path = lastTracePath(*dirFlag, repoRoot(ctx, dir))
		}
		return printPhases(path, *htmlFile, *top, *format, stdout, stderr)
	}
	book := cost.Open(*dirFlag, repoRoot(ctx, dir))
	var s Stats
	for _, name := range slices.Sorted(maps.Keys(book.Entries)) {
		e := book.Entries[name]
		s.Packages = append(s.Packages, statRow{Name: name, Seconds: e.Seconds, RSSKiB: e.RSSKiB})
	}
	records := book.TestRecords()
	for _, name := range slices.Sorted(maps.Keys(records)) {
		e := records[name]
		r := statRow{Name: name, Seconds: e.Seconds, Passes: e.Passes, Fails: e.Fails}
		s.Tests = append(s.Tests, r)
		if e.Passes > 0 && e.Fails > 0 {
			s.Flaky = append(s.Flaky, r)
		}
	}
	slowest := func(a, b statRow) int { return cmp.Compare(b.Seconds, a.Seconds) }
	slices.SortStableFunc(s.Packages, slowest)
	slices.SortStableFunc(s.Tests, slowest)
	s.Packages, s.Tests = s.Packages[:min(*top, len(s.Packages))], s.Tests[:min(*top, len(s.Tests))]
	if *format == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", " ")
		if enc.Encode(s) != nil {
			return 2
		}
		return 0
	}
	for _, sec := range []struct {
		title string
		rows  []statRow
	}{{"slowest packages", s.Packages}, {"slowest tests", s.Tests}, {"tests that passed and failed", s.Flaky}} {
		fmt.Fprintf(stdout, "%s:\n", sec.title)
		for _, r := range sec.rows {
			fmt.Fprintf(stdout, "  %8.3fs  %s", r.Seconds, r.Name)
			if r.Fails > 0 {
				fmt.Fprintf(stdout, "  (%d passed, %d failed)", r.Passes, r.Fails)
			}
			fmt.Fprintln(stdout)
		}
	}
	return 0
}

func printPhases(path, htmlFile string, top int, format string, stdout, stderr io.Writer) int {
	tr, err := trace.Read(path)
	if err != nil {
		fmt.Fprintln(stderr, "vxtest stats: no recorded run:", err)
		return 2
	}
	if htmlFile != "" {
		if err := os.WriteFile(htmlFile, tr.HTML("vxtest phases", top), 0o600); err != nil {
			fmt.Fprintln(stderr, "vxtest stats:", err)
			return 2
		}
	}
	if format == "json" {
		raw, err := json.MarshalIndent(tr, "", " ")
		if err != nil {
			return 2
		}
		fmt.Fprintf(stdout, "%s\n", raw)
		return 0
	}
	fmt.Fprintln(stdout, tr.Line())
	for _, name := range tr.Slowest()[:min(top, len(tr.Packages))] {
		p := tr.Packages[name]
		fmt.Fprintf(stdout, "  %s:", name)
		for _, ph := range slices.Sorted(maps.Keys(p.Phases)) {
			fmt.Fprintf(stdout, " %s %.2fs", ph, p.Phases[ph].CPU)
		}
		if p.Run+p.Skipped > 0 {
			fmt.Fprintf(stdout, " (tests %d run, %d skipped)", p.Run, p.Skipped)
		}
		fmt.Fprintln(stdout)
	}
	return 0
}
