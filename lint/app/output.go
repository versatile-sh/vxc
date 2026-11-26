package app

import (
	stdcmp "cmp"
	"flag"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/output"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/migrate"
)

var severityRank = []string{"info", "warning", "error"}

func golangciOrder(found []port.Finding, d *delegation, fs *flag.FlagSet) []port.Finding {
	if d == nil || formatGiven(fs) {
		return found
	}
	o := d.output
	linter := func(f *port.Finding) string { return linterOf(o, *f) }
	severity := func(f *port.Finding) int {
		s, ok := o.Severity[linter(f)]
		if !ok {
			s = o.Severity[""]
		}
		return slices.Index(severityRank, s)
	}
	if o.Sorted {
		slices.SortStableFunc(found, func(a, b port.Finding) int {
			for _, key := range append(slices.Clone(o.SortOrder), "linter", "file") {
				var c int
				switch key {
				case "file":
					c = stdcmp.Or(strings.Compare(a.Pos.Filename, b.Pos.Filename), stdcmp.Compare(a.Pos.Line, b.Pos.Line), stdcmp.Compare(a.Pos.Column, b.Pos.Column))
				case "linter":
					c = strings.Compare(linter(&a), linter(&b))
				case "severity":
					c = stdcmp.Compare(severity(&a), severity(&b))
				}
				if c != 0 {
					return c
				}
			}
			return 0
		})
	}
	for i := range found {
		switch {
		case o.PathMode == "abs":
			if abs, err := filepath.Abs(found[i].Pos.Filename); err == nil {
				found[i].Pos.Filename = abs
			}
		case o.PathPrefix != "":
			found[i].Pos.Filename = filepath.Join(o.PathPrefix, found[i].Pos.Filename)
		}
	}
	return found
}

func linterOf(o migrate.Output, f port.Finding) string {
	if l, ok := o.Linters[f.Rule]; ok {
		return l
	}
	return f.Rule
}

func writeGolangci(w io.Writer, found []port.Finding, o migrate.Output) error {
	opts := output.GolangciOptions{IssuedLines: o.IssuedLines, LinterName: o.LinterName, Stats: o.Stats, Colors: o.Colors && isTerminal(w), Linter: func(f port.Finding) string { return linterOf(o, f) }}
	return output.GolangciText(w, found, opts, func(name string) ([]byte, error) {
		if o.PathMode != "abs" && o.PathPrefix != "" {
			if rel, err := filepath.Rel(o.PathPrefix, name); err == nil {
				name = rel
			}
		}
		return readSource(name)
	})
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

func formatGiven(fs *flag.FlagSet) bool {
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == "format" })
	return given
}

func writeFindings(w io.Writer, format string, found []port.Finding, d *delegation, fs *flag.FlagSet) error {
	if d != nil && !formatGiven(fs) {
		return writeGolangci(w, found, d.output)
	}
	return output.WriteWith(w, format, found, outputMeta())
}
