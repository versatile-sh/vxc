// Package edit turns a formatter's output into line edits of its input, keeps the edits that touch a range of lines,
// and applies them: the base of range formatting and of the language server's text edits.
package edit

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/fmt/internal/diff"
)

// Edit replaces the old lines [Start, End) (0-based) with New, whole lines each ending in a newline.
type Edit struct {
	Start, End int
	New        []byte
}

// Lines computes the edits that turn before into after, from the unified diff of gofmt -d, without context lines; a block
// that swaps as many lines as it removes is split into one edit per line.
func Lines(before, after []byte) []Edit {
	if bytes.Equal(before, after) {
		return nil
	}
	if len(before) > 0 && before[len(before)-1] != '\n' {
		return []Edit{{Start: 0, End: countLines(before), New: after}}
	}
	var out []Edit
	var cur *Edit
	line := 0
	flush := func() {
		if cur != nil {
			out = append(out, split(*cur)...)
			cur = nil
		}
	}
	for _, l := range strings.SplitAfter(string(diff.Diff("old", before, "new", after)), "\n") {
		switch {
		case strings.HasPrefix(l, "@@ "):
			flush()
			line = hunkStart(l)
		case strings.HasPrefix(l, "--- "), strings.HasPrefix(l, "+++ "), strings.HasPrefix(l, "diff "), l == "":
		case l[0] == ' ':
			flush()
			line++
		case l[0] == '-':
			if cur == nil {
				cur = &Edit{Start: line, End: line}
			}
			cur.End++
			line++
		case l[0] == '+':
			if cur == nil {
				cur = &Edit{Start: line, End: line}
			}
			cur.New = append(cur.New, l[1:]...)
		}
	}
	flush()
	return out
}

func split(e Edit) []Edit {
	n := e.End - e.Start
	if n < 2 || countLines(e.New) != n {
		return []Edit{e}
	}
	out := make([]Edit, 0, n)
	rest := e.New
	for i := range n {
		cut := bytes.IndexByte(rest, '\n') + 1
		out = append(out, Edit{Start: e.Start + i, End: e.Start + i + 1, New: rest[:cut]})
		rest = rest[cut:]
	}
	return out
}

func hunkStart(h string) int {
	f := strings.Fields(h)
	if len(f) < 2 {
		return 0
	}
	start, _, _ := strings.Cut(strings.TrimPrefix(f[1], "-"), ",")
	n, err := strconv.Atoi(start)
	if err != nil || n == 0 {
		return 0
	}
	return n - 1
}

func countLines(b []byte) int {
	n := bytes.Count(b, []byte("\n"))
	if len(b) > 0 && b[len(b)-1] != '\n' {
		n++
	}
	return n
}

// Within keeps the edits whose old lines meet [start, end] (0-based, inclusive); an insertion meets it when its line
// lies in the range.
func Within(edits []Edit, start, end int) []Edit {
	var out []Edit
	for _, e := range edits {
		last := e.End - 1
		if e.End == e.Start {
			last = e.Start
		}
		if e.Start <= end && last >= start {
			out = append(out, e)
		}
	}
	return out
}

// Apply applies edits, sorted and not overlapping as Lines returns them, to old.
func Apply(old []byte, edits []Edit) []byte {
	lines := bytes.SplitAfter(old, []byte("\n"))
	if len(lines) > 0 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	var out bytes.Buffer
	next := 0
	for _, e := range edits {
		for ; next < e.Start && next < len(lines); next++ {
			out.Write(lines[next])
		}
		out.Write(e.New)
		next = e.End
	}
	for ; next < len(lines); next++ {
		out.Write(lines[next])
	}
	return out.Bytes()
}
