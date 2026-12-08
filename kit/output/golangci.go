package output

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
)

// GolangciOptions selects the parts of golangci-lint's text output; Linter names the linter of a finding.
type GolangciOptions struct {
	IssuedLines, LinterName, Stats, Colors bool
	Linter                                 func(port.Finding) string
}

const (
	bold   = "\x1b[1m"
	unbold = "\x1b[22m"
	red    = "\x1b[31m"
	yellow = "\x1b[33m"
	reset  = "\x1b[0m"
)

// GolangciText prints the findings as golangci-lint's text printer does, then its stats footer when asked.
func GolangciText(w io.Writer, found []port.Finding, o GolangciOptions, read func(string) ([]byte, error)) error {
	bw := bufio.NewWriterSize(w, 64<<10)
	source := GolangciSource(read)
	stats := map[string]int{}
	var line []byte
	for _, f := range found {
		name := o.Linter(f)
		stats[name]++
		line = appendHead(line[:0], f, name, o)
		if o.IssuedLines {
			src := source(f)
			for _, l := range src {
				line = append(append(line, l...), '\n')
			}
			if len(src) == 1 {
				line = appendCaret(line, src[0], f.Pos.Column, o.Colors)
			}
		}
		if _, err := bw.Write(line); err != nil {
			return err
		}
	}
	if o.Stats {
		writeStats(bw, stats)
	}
	return bw.Flush()
}

// GolangciSummary prints the stats footer of the text printer: the count of findings and of findings per linter.
func GolangciSummary(w io.Writer, found []port.Finding, linter func(port.Finding) string) error {
	stats := map[string]int{}
	for _, f := range found {
		stats[linter(f)]++
	}
	bw := bufio.NewWriter(w)
	writeStats(bw, stats)
	return bw.Flush()
}

func writeStats(w io.Writer, stats map[string]int) {
	total := 0
	for _, n := range stats {
		total += n
	}
	if total == 0 {
		fmt.Fprintln(w, "0 issues.")
		return
	}
	fmt.Fprintf(w, "%d issues:\n", total)
	for _, name := range slices.Sorted(maps.Keys(stats)) {
		fmt.Fprintf(w, "* %s: %d\n", name, stats[name])
	}
}

func appendHead(line []byte, f port.Finding, linter string, o GolangciOptions) []byte {
	text := strings.TrimSpace(f.Message)
	if o.Colors {
		line = append(line, bold...)
	}
	line = strconv.AppendInt(append(append(line, f.Pos.Filename...), ':'), int64(f.Pos.Line), 10)
	if o.Colors {
		line = append(line, unbold...)
		text = red + text + reset
	}
	if f.Pos.Column != 0 {
		line = strconv.AppendInt(append(line, ':'), int64(f.Pos.Column), 10)
	}
	line = append(append(line, ": "...), text...)
	if o.LinterName {
		line = append(append(append(line, " ("...), linter...), ')')
	}
	return append(line, '\n')
}

func appendCaret(line []byte, src string, column int, colors bool) []byte {
	if column == 0 {
		return line
	}
	for j := 0; j < len(src) && j < column-1; j++ {
		if src[j] == '\t' {
			line = append(line, '\t')
		} else {
			line = append(line, ' ')
		}
	}
	if colors {
		return append(line, yellow+"^"+reset+"\n"...)
	}
	return append(line, "^\n"...)
}

// GolangciSource returns the source lines golangci-lint 2.15.0 shows for a finding (its line range, else its line),
// reading each file once and trimming carriage returns; nil when the file or a line is missing.
func GolangciSource(read func(string) ([]byte, error)) func(port.Finding) []string {
	files := map[string][][]byte{}
	return func(f port.Finding) []string {
		lines, seen := files[f.Pos.Filename]
		if !seen {
			if src, err := read(f.Pos.Filename); err == nil {
				lines = bytes.Split(src, []byte("\n"))
			}
			files[f.Pos.Filename] = lines
		}
		if lines == nil {
			return nil
		}
		from, to := f.Pos.Line, f.Pos.Line
		if f.Lines.From != 0 {
			from, to = f.Lines.From, f.Lines.To
		}
		var out []string
		for n := from; n <= to; n++ {
			i := max(n, 1) - 1
			if n < 0 || i >= len(lines) {
				return nil
			}
			out = append(out, string(bytes.Trim(lines[i], "\r")))
		}
		return out
	}
}
