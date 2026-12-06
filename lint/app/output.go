package app

import (
	"bytes"
	stdcmp "cmp"
	"errors"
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

var severityRank = []string{"low", "medium", "high", "warning", "error"}

var issueReporters = []string{"dupl", "errcheck", "gocognit", "goconst", "gocyclo", "gomoddirectives", "gomodguard", "gosec", "nolintlint", "promlinter", "revive", "unconvert", "unused"}

func runnerGroup(linter string) int {
	if slices.Contains(issueReporters, linter) {
		return 0
	}
	return 1
}

func severityCompare(a, b string) int {
	ia, ib := slices.Index(severityRank, a), slices.Index(severityRank, b)
	switch {
	case ia >= 0 && ib >= 0:
		return stdcmp.Compare(ia, ib)
	case ia >= 0:
		return 1
	case ib >= 0:
		return -1
	}
	return strings.Compare(a, b)
}

func golangciOrder(found []port.Finding, d *delegation, fs *flag.FlagSet) []port.Finding {
	if d == nil || formatGiven(fs) {
		return found
	}
	o := d.output
	linter := func(f *port.Finding) string { return linterOf(o, *f) }
	severity := func(f *port.Finding) string {
		s, ok := o.Severity[linter(f)]
		if !ok {
			s = o.Severity[""]
		}
		return s
	}
	if o.Sorted {
		slices.SortStableFunc(found, func(a, b port.Finding) int {
			for _, key := range append(slices.Clone(o.SortOrder), "runner") {
				var c int
				switch key {
				case "file":
					c = stdcmp.Or(strings.Compare(a.Pos.Filename, b.Pos.Filename), stdcmp.Compare(a.Pos.Line, b.Pos.Line), stdcmp.Compare(a.Pos.Column, b.Pos.Column))
				case "linter":
					c = strings.Compare(linter(&a), linter(&b))
				case "severity":
					c = severityCompare(severity(&a), severity(&b))
				case "runner":
					la, lb := linter(&a), linter(&b)
					c = stdcmp.Or(stdcmp.Compare(runnerGroup(la), runnerGroup(lb)), strings.Compare(la, lb), strings.Compare(a.Pos.Filename, b.Pos.Filename), stdcmp.Compare(a.Pos.Line, b.Pos.Line), stdcmp.Compare(a.Pos.Column, b.Pos.Column))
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

func writeGolangci(w io.Writer, found []port.Finding, o migrate.Output, cfgDir string) error {
	shown := slices.Clone(found)
	for i := range shown {
		shown[i].Pos.Filename = displayName(o, cfgDir, shown[i].Pos.Filename)
	}
	opts := output.GolangciOptions{IssuedLines: o.IssuedLines, LinterName: o.LinterName, Stats: o.Stats, Colors: o.Colors && isTerminal(w), Linter: func(f port.Finding) string { return linterOf(o, f) }}
	return output.GolangciText(w, shown, opts, func(name string) ([]byte, error) {
		return readSource(sourcePath(o, cfgDir, name))
	})
}

func displayName(o migrate.Output, cfgDir, name string) string {
	if o.PathMode == "abs" || o.PathPrefix != "" {
		return name
	}
	abs, err := filepath.Abs(name)
	if err != nil {
		return name
	}
	rel, err := filepath.Rel(cfgDir, abs)
	if err != nil {
		return name
	}
	return rel
}

func sourcePath(o migrate.Output, cfgDir, name string) string {
	switch {
	case filepath.IsAbs(name):
		return name
	case o.PathMode == "abs" || o.PathPrefix != "":
		if rel, err := filepath.Rel(o.PathPrefix, name); err == nil && o.PathPrefix != "" {
			return rel
		}
		return name
	}
	return filepath.Join(cfgDir, name)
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
		return writeConfigFormats(w, found, d)
	}
	return output.WriteWith(w, format, found, outputMeta())
}

func writeConfigFormats(w io.Writer, found []port.Finding, d *delegation) error {
	o := d.output
	cfgDir, err := filepath.Abs(filepath.Dir(d.config))
	if err != nil {
		return err
	}
	var active []migrate.Format
	for _, f := range o.Formats {
		if f.Path != "" && (f.Name == "text" || slices.Contains(output.GolangciFormats, f.Name)) {
			active = append(active, f)
		}
	}
	if len(active) == 0 {
		return writeGolangci(w, found, o, cfgDir)
	}
	slices.SortStableFunc(active, func(a, b migrate.Format) int {
		return stdcmp.Compare(printerRank(a.Name), printerRank(b.Name))
	})
	issues := golangciIssues(found, o, cfgDir)
	enabled := append([]string{"typecheck"}, d.peerLinters...)
	lines := o
	lines.Stats = false
	for _, f := range active {
		dst, closer, err := formatWriter(w, f.Path)
		if err != nil {
			return err
		}
		if f.Name == "text" {
			err = writeGolangci(dst, found, lines, cfgDir)
		} else {
			err = output.WriteGolangciFormat(dst, f.Name, issues, output.GolangciFormatOptions{Enabled: enabled, HideLinterName: f.HideLinterName, Extended: f.Extended})
		}
		if closer != nil {
			err = errors.Join(err, closer())
		}
		if err != nil {
			return err
		}
	}
	if o.Stats {
		return output.GolangciSummary(w, found, func(f port.Finding) string { return linterOf(o, f) })
	}
	return nil
}

var printerOrder = []string{"text", "json", "tab", "checkstyle", "code-climate", "junit-xml", "teamcity", "sarif"}

func printerRank(name string) int {
	if i := slices.Index(printerOrder, name); i >= 0 {
		return i
	}
	return len(printerOrder)
}

func formatWriter(stdout io.Writer, path string) (io.Writer, func() error, error) {
	if path == "stdout" {
		return stdout, nil, nil
	}
	f, err := os.Create(path)
	if err != nil {
		return nil, nil, err
	}
	return f, f.Close, nil
}

func golangciIssues(found []port.Finding, o migrate.Output, cfgDir string) []output.GolangciIssue {
	sources := map[string][]byte{}
	out := make([]output.GolangciIssue, 0, len(found))
	for _, f := range found {
		shown := displayName(o, cfgDir, f.Pos.Filename)
		src, seen := sources[shown]
		if !seen {
			src, _ = readSource(sourcePath(o, cfgDir, shown))
			sources[shown] = src
		}
		line, offset := sourceAt(src, f.Pos.Line, f.Pos.Column)
		noSource := offset < 0
		if noSource {
			offset = f.Pos.Offset
		}
		linter := linterOf(o, f)
		out = append(out, output.GolangciIssue{Linter: linter, Text: f.Message, Severity: o.Severity[linter], Source: line, File: shown, Line: f.Pos.Line, Column: f.Pos.Column, Offset: offset, NoSource: noSource})
	}
	return out
}

func sourceAt(src []byte, line, column int) (string, int) {
	if line < 1 || src == nil {
		return "", -1
	}
	off := 0
	for n := 1; n < line; n++ {
		i := bytes.IndexByte(src[off:], '\n')
		if i < 0 {
			return "", -1
		}
		off += i + 1
	}
	end := bytes.IndexByte(src[off:], '\n')
	text := src[off:]
	if end >= 0 {
		text = src[off : off+end]
	}
	return string(text), off + max(column, 1) - 1
}

func ruleLinter(d *delegation) func(string) string {
	if d == nil {
		return nil
	}
	return func(rule string) string { return linterOf(d.output, port.Finding{Rule: rule}) }
}
