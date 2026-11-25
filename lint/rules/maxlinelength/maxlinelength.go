// Package maxlinelength is the lll linter of golangci-lint as a per-file syntax rule: lines longer than a maximum.
package maxlinelength

import (
	"bytes"
	"errors"
	"fmt"
	"go/token"
	"strconv"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
)

// Name is the rule name used in findings and in rule selection.
const Name = "max-line-length"

// Defaults of the options, those of golangci-lint's lll.
const (
	DefaultLineLength = 120
	DefaultTabWidth   = 1
)

// ScanLimit is the longest line, in bytes with its line feed, that the peer reads; a longer one ends the file's scan.
const ScanLimit = 65536

// TooLong is the message at the last line read before a line longer than ScanLimit.
const TooLong = "line is more than 65536 characters"

// Options configures the rule: LineLength is the maximum, TabWidth what each tab counts; nil keeps the default.
type Options struct {
	LineLength *int64 `yaml:"line-length"`
	TabWidth   *int64 `yaml:"tab-width"`
}

// Rule reports every line longer than line-length characters, each rune one and each tab tab-width, except lines starting with //go: or import and the lines of an import block.
// The zero value has the defaults; Configure returns a copy with the options.
type Rule struct {
	port.NoBodies
	max, tab int64
	set      bool
}

// Configure returns a copy of the rule with the options applied, or an error for a negative tab-width.
func (r Rule) Configure(o Options) (Rule, error) {
	r.max, r.tab, r.set = DefaultLineLength, DefaultTabWidth, true
	if o.LineLength != nil {
		r.max = *o.LineLength
	}
	if o.TabWidth != nil {
		r.tab = *o.TabWidth
	}
	if r.tab < 0 {
		return r, fmt.Errorf("tab-width must be 0 or more, got %d (golangci-lint's lll stops the run on it)", r.tab)
	}
	return r, nil
}

func (r Rule) limits() (maxLen, tab int64) {
	if !r.set {
		return DefaultLineLength, DefaultTabWidth
	}
	return r.max, r.tab
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

// ErrScan is the error of a file the peer cannot read through: a line longer than ScanLimit that it cannot report.
var ErrScan = errors.New("a line is longer than the 65536 bytes golangci-lint's lll reads")

// Refuse returns an error wrapping ErrScan when golangci-lint's lll fails the whole run on the file: a line of more than
// ScanLimit bytes as the first line, or anywhere when line-length is ScanLimit or more.
func (r Rule) Refuse(f port.File) error {
	maxLen, _ := r.limits()
	line, ok := overLong(f.Src)
	switch {
	case !ok:
		return nil
	case line == 1:
		return fmt.Errorf("%s: %w: line 1 (lll panics on it)", f.Path, ErrScan)
	case maxLen >= ScanLimit:
		return fmt.Errorf("%s: %w: line %d with line-length %d (lll stops the run with bufio.Scanner: token too long)", f.Path, ErrScan, line, maxLen)
	}
	return nil
}

func overLong(src []byte) (line int, ok bool) {
	if len(src) < ScanLimit {
		return 0, false
	}
	line = 1
	for len(src) > 0 {
		i := bytes.IndexByte(src, '\n')
		if i < 0 {
			i = len(src)
		}
		if i >= ScanLimit {
			return line, true
		}
		if i == len(src) {
			break
		}
		src = src[i+1:]
		line++
	}
	return 0, false
}

// Check runs the rule on one file.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs the rule on the file's text; generated files are skipped, as golangci-lint's generated "strict" exclusion does.
func (r Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	if t.Generated() {
		return true
	}
	r.scan(t.Src, t.Base, report)
	return true
}

var (
	goDirective = []byte("//go:")
	importWord  = []byte("import")
	openParen   = []byte("(")
	closeParen  = []byte(")")
	tabByte     = []byte("\t")
)

func (r Rule) scan(src []byte, base token.Pos, report port.Report) {
	maxLen, tab := r.limits()
	start, prev := 0, -1
	inImport := false
	for start < len(src) {
		end := bytes.IndexByte(src[start:], '\n')
		if end < 0 {
			end = len(src)
		} else {
			end += start
		}
		if end-start >= ScanLimit {
			if prev >= 0 && maxLen < ScanLimit {
				report(base+token.Pos(prev), TooLong)
			}
			return
		}
		line := src[start:end]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		eff := line
		if tab == 0 && bytes.IndexByte(line, '\t') >= 0 {
			eff = bytes.ReplaceAll(line, tabByte, nil)
		}
		switch {
		case bytes.HasPrefix(eff, importWord):
			inImport = bytes.HasSuffix(eff, openParen)
		case inImport:
			inImport = !bytes.Equal(eff, closeParen)
		case bytes.HasPrefix(eff, goDirective):
		default:
			if n := length(line, tab, maxLen); n > maxLen {
				report(base+token.Pos(start), message(n, maxLen))
			}
		}
		prev = start
		start = end + 1
	}
}

func length(line []byte, tab, maxLen int64) int64 {
	n := int64(len(line))
	if tab <= 1 && n <= maxLen {
		return n
	}
	runes := int64(utf8.RuneCount(line))
	if tab == 1 {
		return runes
	}
	return runes + int64(bytes.Count(line, []byte{'\t'}))*(tab-1)
}

func message(n, maxLen int64) string {
	var buf [96]byte
	b := buf[:0]
	b = append(b, "The line is "...)
	b = strconv.AppendInt(b, n, 10)
	b = append(b, " characters long, which exceeds the maximum of "...)
	b = strconv.AppendInt(b, maxLen, 10)
	return string(append(b, " characters."...))
}
