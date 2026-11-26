package output

import (
	"bufio"
	"fmt"
	"go/token"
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
	sources := map[string][]string{}
	stats := map[string]int{}
	var line []byte
	for _, f := range found {
		name := o.Linter(f)
		stats[name]++
		line = appendHead(line[:0], f, name, o)
		if src, ok := sourceLine(sources, f.Pos, read); o.IssuedLines && ok {
			line = appendCaret(append(append(line, src...), '\n'), src, f.Pos.Column, o.Colors)
		}
		if _, err := bw.Write(line); err != nil {
			return err
		}
	}
	if o.Stats {
		if len(found) == 0 {
			fmt.Fprintln(bw, "0 issues.")
		} else {
			fmt.Fprintf(bw, "%d issues:\n", len(found))
			for _, name := range slices.Sorted(maps.Keys(stats)) {
				fmt.Fprintf(bw, "* %s: %d\n", name, stats[name])
			}
		}
	}
	return bw.Flush()
}

func appendHead(line []byte, f port.Finding, linter string, o GolangciOptions) []byte {
	pos := f.Pos
	pos.Column = 0
	text := strings.TrimSpace(f.Message)
	if o.Colors {
		line = append(append(append(line, bold...), appendPosition(nil, pos)...), unbold...)
		text = red + text + reset
	} else {
		line = appendPosition(line, pos)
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

func sourceLine(cache map[string][]string, pos token.Position, read func(string) ([]byte, error)) (string, bool) {
	lines, seen := cache[pos.Filename]
	if !seen {
		if src, err := read(pos.Filename); err == nil {
			lines = strings.Split(string(src), "\n")
		}
		cache[pos.Filename] = lines
	}
	if pos.Line < 1 || pos.Line > len(lines) {
		return "", false
	}
	return strings.TrimSuffix(lines[pos.Line-1], "\r"), true
}
