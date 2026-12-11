// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package test2json converts test binary output to the test2json event stream in process.
// It is a port of cmd/internal/test2json from go1.27.3; see NOTICE.
package test2json

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Mode selects optional parts of the conversion.
type Mode int

const (
	// Timestamp includes Time and Elapsed in events.
	Timestamp Mode = 1 << iota
)

type event struct {
	Time       *time.Time `json:",omitempty"`
	Action     string
	Package    string     `json:",omitempty"`
	Test       string     `json:",omitempty"`
	Elapsed    *float64   `json:",omitempty"`
	Output     *textBytes `json:",omitempty"`
	OutputType string     `json:",omitempty"`
	Key        string     `json:",omitempty"`
	Value      string     `json:",omitempty"`
	Path       string     `json:",omitempty"`
}

type textBytes []byte

func (b textBytes) MarshalText() ([]byte, error) { return b, nil }

// Converter turns test binary output written to it into JSON events on its writer.
// Close flushes pending output and emits the package result.
type Converter struct {
	w           io.Writer
	pkg         string
	mode        Mode
	start       time.Time
	testName    string
	report      []*event
	result      string
	input       lineBuffer
	output      lineBuffer
	markFraming bool
	markErrEnd  bool
	markEscape  bool
	isFraming   bool
	buf         []byte
}

var (
	inBuffer  = 4096
	outBuffer = 1024
)

// NewConverter returns a converter that writes events for pkg to w, one whole event per write.
func NewConverter(w io.Writer, pkg string, mode Mode) *Converter {
	c := new(Converter)
	*c = Converter{
		w:     w,
		pkg:   pkg,
		mode:  mode,
		start: time.Now(),
		input: lineBuffer{
			b:    make([]byte, 0, inBuffer),
			line: c.handleInputLine,
			part: c.output.write,
		},
		output: lineBuffer{
			b:    make([]byte, 0, outBuffer),
			line: c.writeOutputEvent,
			part: c.writeOutputEvent,
		},
	}
	c.writeEvent(&event{Action: "start"})
	return c
}

// Write feeds test output to the converter.
func (c *Converter) Write(b []byte) (int, error) {
	c.input.write(b)
	return len(b), nil
}

const (
	markFraming  byte = 'V' &^ '@'
	markErrBegin byte = 'O' &^ '@'
	markErrEnd   byte = 'N' &^ '@'
	markEscape   byte = '[' &^ '@'
)

var (
	bigPass = []byte("PASS")

	bigFail = []byte("FAIL")

	bigFailErrorPrefix = []byte("FAIL\t")

	emptyName     = []byte("=== NAME")
	emptyNameLine = []byte("=== NAME  \n")

	updates = [][]byte{
		[]byte("=== RUN   "),
		[]byte("=== PAUSE "),
		[]byte("=== CONT  "),
		[]byte("=== NAME  "),
		[]byte("=== PASS  "),
		[]byte("=== FAIL  "),
		[]byte("=== SKIP  "),
		[]byte("=== ATTR  "),
		[]byte("=== ARTIFACTS "),
	}

	reports = [][]byte{
		[]byte("--- PASS: "),
		[]byte("--- FAIL: "),
		[]byte("--- SKIP: "),
		[]byte("--- BENCH: "),
	}

	fourSpace = []byte("    ")

	skipLinePrefix = []byte("?   \t")
	skipLineSuffix = []byte("\t[no test files]")
)

func (c *Converter) handleInputLine(line []byte) {
	if len(line) == 0 {
		return
	}
	sawMarker := false
	if c.markFraming && line[0] != markFraming {
		c.output.write(line)
		return
	}
	if line[0] == markFraming {
		c.output.flush()
		sawMarker = true
		line = line[1:]
	}

	trim := line
	if len(trim) > 0 && trim[len(trim)-1] == '\n' {
		trim = trim[:len(trim)-1]
		if len(trim) > 0 && trim[len(trim)-1] == '\r' {
			trim = trim[:len(trim)-1]
		}
	}

	if bytes.Equal(trim, emptyName) {
		line = emptyNameLine
		trim = line[:len(line)-1]
	}

	if bytes.Equal(trim, bigPass) || bytes.Equal(trim, bigFail) || bytes.HasPrefix(trim, bigFailErrorPrefix) {
		c.flushReport(0)
		c.testName = ""
		c.markFraming = sawMarker
		c.writeFraming(line)
		if bytes.Equal(trim, bigPass) {
			c.result = "pass"
		} else {
			c.result = "fail"
		}
		return
	}

	if bytes.HasPrefix(line, skipLinePrefix) && bytes.HasSuffix(trim, skipLineSuffix) && len(c.report) == 0 {
		c.result = "skip"
	}

	origLine := line
	ok := false
	indent := 0
	for _, magic := range updates {
		if bytes.HasPrefix(line, magic) {
			ok = true
			break
		}
	}
	if !ok {

		for bytes.HasPrefix(line, fourSpace) {
			line = line[4:]
			indent++
		}
		for _, magic := range reports {
			if bytes.HasPrefix(line, magic) {
				ok = true
				break
			}
		}
	}

	if !ok {

		if indent > 0 && indent <= len(c.report) {
			c.testName = c.report[indent-1].Test
		}
		c.output.write(origLine)
		return
	}

	action, name, _ := strings.Cut(string(line[len("=== "):]), " ")
	action = strings.TrimSuffix(action, ":")
	action = strings.ToLower(action)
	name = strings.TrimSpace(name)

	e := &event{Action: action}
	if line[0] == '-' {

		if i := strings.Index(name, " ("); i >= 0 {
			if strings.HasSuffix(name, "s)") {
				t, err := strconv.ParseFloat(name[i+2:len(name)-2], 64)
				if err == nil {
					if c.mode&Timestamp != 0 {
						e.Elapsed = &t
					}
				}
			}
			name = name[:i]
		}
		if len(c.report) < indent {

			c.output.write(origLine)
			return
		}

		c.markFraming = sawMarker
		c.flushReport(indent)
		e.Test = name
		c.testName = name
		c.report = append(c.report, e)
		c.writeFraming(origLine)
		return
	}
	switch action {
	case "artifacts":
		name, e.Path, _ = strings.Cut(name, " ")
	case "attr":
		var rest string
		name, rest, _ = strings.Cut(name, " ")
		e.Key, e.Value, _ = strings.Cut(rest, " ")
	}

	c.markFraming = sawMarker
	c.flushReport(0)
	c.testName = name

	if action == "name" {

		return
	}

	if action == "pause" {

		c.writeFraming(origLine)
	}
	c.writeEvent(e)
	if action != "pause" {
		c.writeFraming(origLine)
	}
}

func (c *Converter) writeFraming(line []byte) {

	c.isFraming = true
	defer func() { c.isFraming = false }()
	c.output.write(line)
}

func (c *Converter) flushReport(depth int) {
	c.testName = ""
	for len(c.report) > depth {
		e := c.report[len(c.report)-1]
		c.report = c.report[:len(c.report)-1]
		c.writeEvent(e)
	}
}

// Close flushes pending output and emits the final package event.
func (c *Converter) Close() error {
	c.input.flush()
	c.output.flush()
	if c.result != "" {
		e := &event{Action: c.result}
		if c.mode&Timestamp != 0 {
			dt := time.Since(c.start).Round(1 * time.Millisecond).Seconds()
			e.Elapsed = &dt
		}
		c.writeEvent(e)
	}
	return nil
}

func (c *Converter) writeOutputEvent(out []byte) {
	var typ string
	if c.isFraming {
		typ = "frame"
	} else if c.markErrEnd {
		typ = "error-continue"
	}

	for i := 0; i < len(out); i++ {
		if c.markEscape {
			c.markEscape = false
			continue
		}

		switch out[i] {
		case markEscape:

			out = without(out, i)
			i--

			c.markEscape = true

		case markErrBegin:

			if i > 0 {
				out2 := out[:i]
				c.writeEvent(&event{
					Action:     "output",
					Output:     (*textBytes)(&out2),
					OutputType: typ,
				})
			}

			c.markErrEnd = true
			typ = "error"
			out = out[i+1:]
			i = 0

		case markErrEnd:

			out = without(out, i)

			if i < len(out) && out[i] == '\n' {
				i++
			}

			out2 := out[:i]
			c.writeEvent(&event{
				Action:     "output",
				Output:     (*textBytes)(&out2),
				OutputType: typ,
			})

			c.markErrEnd = false
			typ = ""
			out = out[i:]
			i = 0
		}
	}

	if len(out) > 0 {
		c.writeEvent(&event{
			Action:     "output",
			Output:     (*textBytes)(&out),
			OutputType: typ,
		})
	}
}

func (c *Converter) writeEvent(e *event) {
	e.Package = c.pkg
	if c.mode&Timestamp != 0 {
		t := time.Now()
		e.Time = &t
	}
	if e.Test == "" {
		e.Test = c.testName
	}
	js, ok := appendEvent(c.buf[:0], e)
	if !ok {
		var err error
		if js, err = json.Marshal(e); err != nil {
			fmt.Fprintf(c.w, "testjson internal error: %v\n", err)
			return
		}
	}
	js = append(js, '\n')
	c.buf = js[:0]
	_, _ = c.w.Write(js)
}

type lineBuffer struct {
	b       []byte
	mid     bool
	line    func([]byte)
	part    func([]byte)
	escaped bool
}

func (l *lineBuffer) write(b []byte) {
	for len(b) > 0 {

		m := copy(l.b[len(l.b):cap(l.b)], b)
		l.b = l.b[:len(l.b)+m]
		b = b[m:]

		i := 0
		for i < len(l.b) {
			j, w := l.indexEOL(l.b[i:])
			if j < 0 {
				if !l.mid {
					if j := bytes.IndexByte(l.b[i:], '\t'); j >= 0 {
						if isBenchmarkName(bytes.TrimRight(l.b[i:i+j], " ")) {
							l.part(l.b[i : i+j+1])
							l.mid = true
							i += j + 1
						}
					}
				}
				break
			}
			e := i + j + w
			if l.mid {

				l.part(l.b[i:e])
				l.mid = false
			} else {

				l.line(l.b[i:e])
			}
			i = e
		}

		if i == 0 && len(l.b) == cap(l.b) {

			t := trimUTF8(l.b)
			l.part(l.b[:t])
			l.b = l.b[:copy(l.b, l.b[t:])]
			l.mid = true
		}

		if i > 0 {
			l.b = l.b[:copy(l.b, l.b[i:])]
		}
	}
}

func (l *lineBuffer) indexEOL(b []byte) (pos, wid int) {
	for i, c := range b {

		if c == '\n' {
			return i, 1
		}

		if l.escaped {
			l.escaped = false
			continue
		}

		if c == markEscape {
			l.escaped = true
			continue
		}

		if c == markFraming && i > 0 {
			return i, 0
		}
	}
	return -1, 0
}

func (l *lineBuffer) flush() {
	if len(l.b) > 0 {

		l.part(l.b)
		l.b = l.b[:0]
	}
}

var benchmark = []byte("Benchmark")

func isBenchmarkName(b []byte) bool {
	if !bytes.HasPrefix(b, benchmark) {
		return false
	}
	if len(b) == len(benchmark) {
		return true
	}
	r, _ := utf8.DecodeRune(b[len(benchmark):])
	return !unicode.IsLower(r)
}

func trimUTF8(b []byte) int {

	for i := 1; i < utf8.UTFMax && i <= len(b); i++ {
		if c := b[len(b)-i]; c&0xc0 != 0x80 {
			switch {
			case c&0xe0 == 0xc0:
				if i < 2 {
					return len(b) - i
				}
			case c&0xf0 == 0xe0:
				if i < 3 {
					return len(b) - i
				}
			case c&0xf8 == 0xf0:
				if i < 4 {
					return len(b) - i
				}
			}
			break
		}
	}
	return len(b)
}

func without(b []byte, i int) []byte { return b[:i+copy(b[i:], b[i+1:])] }
