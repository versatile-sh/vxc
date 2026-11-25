// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package align is text/tabwriter as go/printer configures it for gofmt, fused with go/printer's trimmer.
package align

import (
	"unicode/utf8"
)

// Escape brackets text the aligner copies verbatim and measures without the brackets, as tabwriter.Escape does.
const Escape = '\xff'

const (
	tabWidth   = 8
	cellPad    = 1
	keptCells  = 1 << 16
	keptPadded = 4 << 10
)

type cell struct {
	start, size, width int
	htab, esc          bool
}

var cellStop = [256]bool{'\t': true, '\v': true, '\n': true, '\f': true, Escape: true}

// Aligner is text/tabwriter (minwidth 0, tabwidth 8, padding 1, padchar ' ', DiscardEmptyColumns|TabIndent) fused with
// go/printer's trimmer on flat reused cells; the zero value is ready, and one goroutine uses it at a time.
type Aligner struct {
	in     []byte
	cells  []cell
	lines  []int
	widths []int

	compare bool
	want    []byte
	at      int
	failed  bool
	out     []byte
	pend    []byte
}

// Append appends the aligned and trimmed form of in to dst.
func (a *Aligner) Append(dst, in []byte) []byte {
	a.compare, a.out = false, dst
	a.reset(in)
	a.run()
	out := a.out
	a.out = nil
	a.release()
	return out
}

// Matches reports whether the aligned and trimmed form of in is want, stopping at the first difference.
func (a *Aligner) Matches(in, want []byte) bool {
	a.compare, a.want = true, want
	a.reset(in)
	ok := a.run()
	a.release()
	return ok
}

func (a *Aligner) reset(in []byte) {
	a.in, a.cells, a.lines, a.widths = in, a.cells[:0], a.lines[:0], a.widths[:0]
	a.at, a.failed, a.pend = 0, false, a.pend[:0]
}

func (a *Aligner) release() {
	if cap(a.cells) > keptCells {
		a.cells = nil
	}
	if cap(a.lines) > keptCells {
		a.lines = nil
	}
	if cap(a.pend) > keptPadded {
		a.pend = nil
	}
	a.in, a.want = nil, nil
}

func (a *Aligner) run() bool {
	in := a.in
	n := len(in)
	cellStart, width, esc := 0, 0, false
	a.lines = append(a.lines, 0)
	i := 0
	for i < n && !a.failed {
		j := i
		for j < n && !cellStop[in[j]] {
			j++
		}
		width += runes(in[i:j])
		if j == n {
			break
		}
		ch := in[j]
		if ch == Escape {
			esc = true
			k := j + 1
			for k < n && in[k] != Escape {
				k++
			}
			if k == n {
				width += runes(in[j+1:k]) - 1
				break
			}
			width += runes(in[j+1 : k])
			i = k + 1
			continue
		}
		a.cells = append(a.cells, cell{start: cellStart, size: j - cellStart, width: width, htab: ch == '\t', esc: esc})
		cellStart, width, esc, i = j+1, 0, false, j+1
		if ch == '\n' || ch == '\f' {
			ncells := len(a.cells) - a.lines[len(a.lines)-1]
			a.lines = append(a.lines, len(a.cells))
			if ch == '\f' || ncells == 1 {
				a.flushLines(false)
			}
		}
	}
	if a.failed {
		return false
	}
	if n-cellStart > 0 {
		a.cells = append(a.cells, cell{start: cellStart, size: n - cellStart, width: width, esc: esc})
	}
	a.lines = append(a.lines, len(a.cells))
	a.flushLines(true)
	if a.compare {
		return !a.failed && a.at == len(a.want)
	}
	return true
}

func runes(b []byte) int {
	for _, c := range b {
		if c >= utf8.RuneSelf {
			return utf8.RuneCount(b)
		}
	}
	return len(b)
}

func (a *Aligner) flushLines(last bool) {
	nl := len(a.lines) - 1
	a.widths = a.widths[:0]
	a.format(0, nl, last)
	if last {
		a.pend = a.pend[:0]
	}
	a.cells = a.cells[:0]
	a.lines = append(a.lines[:0], 0)
}

func (a *Aligner) line(i int) []cell { return a.cells[a.lines[i]:a.lines[i+1]] }

func (a *Aligner) format(line0, line1 int, last bool) {
	column := len(a.widths)
	for this := line0; this < line1; this++ {
		if column >= len(a.line(this))-1 {
			continue
		}
		a.writeLines(line0, this, last)
		line0 = this
		width := (0)
		discardable := true
		for ; this < line1; this++ {
			l := a.line(this)
			if column >= len(l)-1 {
				break
			}
			c := l[column]
			if w := c.width + cellPad; w > width {
				width = w
			}
			if c.width > 0 || c.htab {
				discardable = false
			}
		}
		if discardable {
			width = 0
		}
		a.widths = append(a.widths, width)
		a.format(line0, this, last)
		a.widths = a.widths[:len(a.widths)-1]
		line0 = this
	}
	a.writeLines(line0, line1, last)
}

func (a *Aligner) writeLines(line0, line1 int, last bool) {
	nl := len(a.lines) - 1
	for i := line0; i < line1 && !a.failed; i++ {
		useTabs := true
		for j, c := range a.line(i) {
			if c.size == 0 {
				if j < len(a.widths) {
					a.padding(c.width, a.widths[j], useTabs)
				}
				continue
			}
			useTabs = false
			if c.esc {
				a.text(a.in[c.start : c.start+c.size])
			} else {
				a.plain(a.in[c.start : c.start+c.size])
			}
			if j < len(a.widths) {
				a.padding(c.width, a.widths[j], false)
			}
		}
		if !last || i+1 < nl {
			a.newline()
		}
	}
}

func (a *Aligner) padding(textw, cellw int, useTabs bool) {
	if useTabs {
		cellw = (cellw + tabWidth - 1) / tabWidth * tabWidth
		for range (cellw - textw + tabWidth - 1) / tabWidth {
			a.pend = append(a.pend, '\t')
		}
		return
	}
	for range cellw - textw {
		a.pend = append(a.pend, ' ')
	}
}

func (a *Aligner) text(t []byte) {
	for len(t) > 0 {
		if t[0] == Escape {
			k := 1
			for k < len(t) && t[k] != Escape {
				k++
			}
			a.emit(t[1:k])
			if k < len(t) {
				k++
			}
			t = t[k:]
			continue
		}
		k := 0
		for k < len(t) && t[k] != Escape {
			k++
		}
		a.plain(t[:k])
		t = t[k:]
	}
}

func (a *Aligner) plain(seg []byte) {
	e := len(seg)
	for e > 0 && (seg[e-1] == ' ' || seg[e-1] == '\t') {
		e--
	}
	if e > 0 {
		a.emit(seg[:e])
	}
	a.pend = append(a.pend, seg[e:]...)
}

func (a *Aligner) emit(b []byte) {
	if len(a.pend) > 0 {
		a.put(a.pend)
		a.pend = a.pend[:0]
	}
	a.put(b)
}

func (a *Aligner) newline() {
	a.pend = a.pend[:0]
	a.put(newlineByte)
}

var newlineByte = []byte{'\n'}

func (a *Aligner) put(b []byte) {
	if !a.compare {
		a.out = append(a.out, b...)
		return
	}
	if a.failed {
		return
	}
	end := a.at + len(b)
	if end > len(a.want) || string(a.want[a.at:end]) != string(b) {
		a.failed = true
		return
	}
	a.at = end
}
