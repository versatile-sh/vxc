// Package testjson turns the output of a test binary run with -test.v=test2json into the JSON events of go test
// -json, the same bytes as go tool test2json -t for the streams the testing package writes.
package testjson

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// GoVersion is the Go release whose go tool test2json this converter reproduces, checked by its oracle test.
const GoVersion = "go1.27"

const (
	markFrame    = 0x16
	markErrBegin = 0x0f
	markErrEnd   = 0x0e
	markEscape   = 0x1b
	pieceSize    = 1024
	readSize     = 4096
)

type segment uint8

const (
	partial segment = iota
	line
	closing
)

type pendingResult struct {
	action  string
	test    string
	elapsed *float64
	depth   int
}

type event struct {
	Time       string   `json:",omitempty"`
	Action     string   `json:"Action"`
	Package    string   `json:",omitempty"`
	Test       string   `json:",omitempty"`
	Elapsed    *float64 `json:",omitempty"`
	Output     *string  `json:",omitempty"`
	OutputType string   `json:",omitempty"`
}

// Converter receives test output through Write and writes one JSON event per line to its writer.
type Converter struct {
	enc     *json.Encoder
	pkg     string
	now     func() time.Time
	start   time.Time
	raw     []byte
	text    []byte
	inError bool
	marked  bool
	test    string
	pending []pendingResult
	outcome string
	err     error
}

// New returns a converter for package pkg that stamps each event with now and writes the start event at once.
func New(w io.Writer, pkg string, now func() time.Time) *Converter {
	c := &Converter{enc: json.NewEncoder(w), pkg: pkg, now: now, start: now()}
	c.emit(event{Action: "start"})
	return c
}

// Write converts p, holding back an unfinished line until its end arrives.
func (c *Converter) Write(p []byte) (int, error) {
	for rest := p; len(rest) > 0; {
		n := min(len(rest), max(1, readSize-len(c.raw)))
		c.take(rest[:n])
		rest = rest[n:]
	}
	return len(p), c.err
}

func (c *Converter) take(p []byte) {
	c.raw = append(c.raw, p...)
	for {
		n, complete := c.next()
		if n == 0 {
			break
		}
		n = c.split(c.raw[:n], complete, partial)
		c.raw = c.raw[:copy(c.raw, c.raw[n:])]
	}
	if bytes.HasPrefix(c.raw, []byte("Benchmark")) {
		if i := bytes.IndexByte(c.raw, '\t'); i >= 0 {
			c.handle(c.raw[:i+1], partial)
			c.raw = c.raw[:copy(c.raw, c.raw[i+1:])]
		}
	}
}

// Close flushes the unfinished line and writes the package result.
func (c *Converter) Close() error {
	if len(c.raw) > 0 {
		c.split(c.raw, false, closing)
		c.raw = c.raw[:0]
	}
	if c.outcome != "" {
		e := c.now().Sub(c.start).Round(time.Millisecond).Seconds()
		c.emit(event{Action: c.outcome, Test: c.test, Elapsed: &e})
	}
	return c.err
}

func (c *Converter) next() (int, bool) {
	window := c.raw[:min(len(c.raw), pieceSize)]
	if i := bytes.IndexByte(window, '\n'); i >= 0 {
		return i + 1, true
	}
	if len(c.raw) < pieceSize {
		return 0, false
	}
	if bytes.HasPrefix(window, []byte("Benchmark")) {
		if i := bytes.IndexByte(window, '\t'); i >= 0 {
			return i + 1, false
		}
	}
	cut := pieceSize
	for i := cut - 1; i > 0 && i > cut-utf8.UTFMax; i-- {
		if utf8.RuneStart(c.raw[i]) {
			if !utf8.FullRune(c.raw[i:cut]) {
				cut = i
			}
			break
		}
	}
	return cut, false
}

func (c *Converter) split(chunk []byte, complete bool, last segment) int {
	start := 0
	for i := 0; i < len(chunk); i++ {
		switch chunk[i] {
		case markEscape:
			i++
		case markFrame, markErrBegin:
			if i > start {
				c.cutBenchmarks(chunk[start:i])
				start = i
			}
		case markErrEnd:
			if i+1 < len(chunk) && chunk[i+1] != '\n' {
				c.cutBenchmarks(chunk[start : i+1])
				start = i + 1
			}
		}
	}
	if start == len(chunk) {
		return start
	}
	if !complete && last == partial && start > 0 && chunk[start] == markFrame {
		return start
	}
	kind := last
	if complete {
		kind = line
	}
	c.handle(chunk[start:], kind)
	return len(chunk)
}

func (c *Converter) cutBenchmarks(seg []byte) {
	for bytes.HasPrefix(seg, []byte("Benchmark")) {
		i := bytes.IndexByte(seg, '\t')
		if i < 0 || i+1 == len(seg) {
			break
		}
		c.handle(seg[:i+1], partial)
		seg = seg[i+1:]
	}
	c.handle(seg, partial)
}

func (c *Converter) handle(seg []byte, kind segment) {
	framed, errBegin := false, false
	body := seg
	switch {
	case seg[0] == markFrame && kind != closing:
		framed = true
		body = seg[1:]
	case seg[0] == markErrBegin:
		errBegin = true
		c.inError = true
		body = seg[1:]
	}
	var ended bool
	c.text, ended = unescape(c.text[:0], body)
	text := string(c.text)
	switch {
	case kind == line && (framed || (!c.marked && !c.inError)) && c.frame(strings.TrimSuffix(string(body), "\n"), text, framed):
		c.marked = c.marked || framed
	case kind == closing && text == "" && !ended:
	default:
		c.output(text, c.outputType(framed && kind != line, errBegin))
	}
	if ended {
		c.inError = false
	}
}

func unescape(dst, src []byte) ([]byte, bool) {
	ended := false
	for i := 0; i < len(src); i++ {
		switch src[i] {
		case markEscape:
			if i+1 < len(src) {
				i++
				dst = append(dst, src[i])
			}
		case markErrEnd:
			ended = true
		default:
			dst = append(dst, src[i])
		}
	}
	return dst, ended
}

func (c *Converter) outputType(framed, errBegin bool) string {
	switch {
	case framed:
		return "frame"
	case errBegin:
		return "error"
	case c.inError:
		return "error-continue"
	}
	return ""
}

var reports = []struct{ prefix, action string }{
	{"--- PASS: ", "pass"},
	{"--- FAIL: ", "fail"},
	{"--- SKIP: ", "skip"},
	{"--- BENCH: ", "bench"},
}

func (c *Converter) frame(body, text string, framed bool) bool {
	switch {
	case strings.HasPrefix(body, "=== RUN   "):
		c.flush(0)
		c.test = body[len("=== RUN   "):]
		c.emit(event{Action: "run", Test: c.test})
		c.output(text, "frame")
		return true
	case strings.HasPrefix(body, "=== PAUSE "):
		c.flush(0)
		c.test = body[len("=== PAUSE "):]
		c.output(text, "frame")
		c.emit(event{Action: "pause", Test: c.test})
		return true
	case strings.HasPrefix(body, "=== CONT  "):
		c.flush(0)
		c.test = body[len("=== CONT  "):]
		c.emit(event{Action: "cont", Test: c.test})
		c.output(text, "frame")
		return true
	case strings.HasPrefix(body, "=== NAME  "):
		c.flush(0)
		c.test = body[len("=== NAME  "):]
		return true
	case body == "PASS" || body == "FAIL" || strings.HasPrefix(body, "FAIL\t"):
		c.flush(0)
		c.test = ""
		c.output(text, "frame")
		c.outcome = "fail"
		if body == "PASS" {
			c.outcome = "pass"
		}
		return true
	}
	depth := 0
	rest := body
	if !framed {
		for strings.HasPrefix(rest, "    ") {
			rest = rest[4:]
			depth++
		}
	}
	for _, r := range reports {
		if !strings.HasPrefix(rest, r.prefix) {
			continue
		}
		name, elapsed := report(rest[len(r.prefix):])
		c.flush(depth)
		c.test = name
		c.output(text, "frame")
		c.pending = append(c.pending, pendingResult{action: r.action, test: name, elapsed: elapsed, depth: depth})
		return true
	}
	return false
}

func report(s string) (string, *float64) {
	s = strings.TrimLeft(s, " ")
	i := strings.LastIndex(s, " (")
	if i < 0 || !strings.HasSuffix(s, ")") {
		return s, nil
	}
	name, inner := s[:i], s[i+2:len(s)-1]
	if !strings.HasSuffix(inner, "s") {
		return name, nil
	}
	v, err := strconv.ParseFloat(inner[:len(inner)-1], 64)
	if err != nil {
		return name, nil
	}
	return name, &v
}

func (c *Converter) flush(depth int) {
	for len(c.pending) > 0 && c.pending[len(c.pending)-1].depth >= depth {
		r := c.pending[len(c.pending)-1]
		c.pending = c.pending[:len(c.pending)-1]
		c.emit(event{Action: r.action, Test: r.test, Elapsed: r.elapsed})
	}
}

func (c *Converter) output(text, kind string) {
	c.emit(event{Action: "output", Test: c.test, Output: &text, OutputType: kind})
}

func (c *Converter) emit(e event) {
	if c.err != nil {
		return
	}
	e.Time = c.now().Format(time.RFC3339Nano)
	e.Package = c.pkg
	c.err = c.enc.Encode(e)
}
