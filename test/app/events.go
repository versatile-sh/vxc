package app

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/test/cost"
	"github.com/versatile-sh/vxc/test/trace"
)

func events(stream []byte) []event {
	var out []event
	for line := range bytes.SplitSeq(stream, []byte("\n")) {
		var e event
		if json.Unmarshal(line, &e) == nil && e.Action != "" {
			out = append(out, e)
		}
	}
	return out
}

var outcomeActions = [][]byte{[]byte(`"Action":"pass"`), []byte(`"Action":"fail"`), []byte(`"Action":"skip"`)}

func testOutcomes(stream []byte) []event {
	var out []event
	for line := range bytes.SplitSeq(stream, []byte("\n")) {
		if !bytes.Contains(line, []byte(`"Test":"`)) || !slices.ContainsFunc(outcomeActions, func(a []byte) bool { return bytes.Contains(line, a) }) {
			continue
		}
		if e, ok := scanOutcome(line); ok {
			out = append(out, e)
		}
	}
	return out
}

func scanOutcome(line []byte) (event, bool) {
	if len(line) < 2 || line[0] != '{' || line[len(line)-1] != '}' {
		return event{}, false
	}
	action, ok := stringAfter(line, `"Action":"`)
	if !ok {
		return event{}, false
	}
	test, ok := stringAfter(line, `"Test":"`)
	if !ok || test == "" {
		return event{}, false
	}
	e := event{Action: action, Test: test}
	if i := bytes.Index(line, []byte(`"Elapsed":`)); i >= 0 {
		rest := line[i+len(`"Elapsed":`):]
		n := bytes.IndexAny(rest, ",}")
		if n < 0 {
			return event{}, false
		}
		v, err := strconv.ParseFloat(string(rest[:n]), 64)
		if err != nil {
			return event{}, false
		}
		e.Elapsed = v
	}
	return e, true
}

func stringAfter(line []byte, key string) (string, bool) {
	i := bytes.Index(line, []byte(key))
	if i < 0 {
		return "", false
	}
	rest := line[i+len(key):]
	for j := 0; j < len(rest); j++ {
		switch rest[j] {
		case '"':
			return string(rest[:j]), true
		case '\\':
			var s string
			end := j
			for end < len(rest) && rest[end] != '"' {
				if rest[end] == '\\' {
					end++
				}
				end++
			}
			if end >= len(rest) || json.Unmarshal(append(append([]byte{'"'}, rest[:end]...), '"'), &s) != nil {
				return "", false
			}
			return s, true
		}
	}
	return "", false
}

func recordTests(book *cost.Book, tr *trace.Trace, pkg string, evs []event) {
	run, skipped := 0, 0
	for _, e := range evs {
		switch {
		case e.Test == "":
		case e.Action == "pass" || e.Action == "fail":
			book.RecordTest(pkg, e.Test, e.Elapsed, e.Action == "pass")
			run++
		case e.Action == "skip":
			skipped++
		}
	}
	tr.Tests(pkg, run, skipped)
}

func text(evs []event, verbose, keepPass bool) []byte {
	var b bytes.Buffer
	held, open := map[string]*bytes.Buffer{}, map[string]*bytes.Buffer{}
	hold := func(test string) *bytes.Buffer {
		if held[test] == nil {
			held[test] = &bytes.Buffer{}
		}
		return held[test]
	}
	last, logging := "", map[string]bool{}
	packageFailed := slices.ContainsFunc(evs, func(e event) bool { return e.Action == "fail" && e.Test == "" })
	headerless := keepPass && packageFailed && !slices.ContainsFunc(evs, func(e event) bool {
		return e.Action == "output" && strings.Contains(e.Output, "ns/op")
	})
	for _, e := range evs {
		if headerless && e.Test == "" && benchHeader(e.Output) {
			continue
		}
		if e.Action == "build-output" {
			b.WriteString(e.Output)
			continue
		}
		if e.Action != "output" {
			continue
		}
		out, dst := e.Output, &b
		isLog := e.Test != "" && open[e.Test] == nil && logLine(out, logging[e.Test])
		if open[e.Test] == nil {
			logging[e.Test] = isLog
		}
		switch {
		case open[e.Test] != nil:
			dst = open[e.Test]
		case e.Test == "" && (strings.HasPrefix(out, "ok  \t") || strings.HasPrefix(out, "FAIL\t")):
			continue
		case e.Test == "":
			if !verbose && !packageFailed && (out == "PASS\n" && !keepPass || strings.HasPrefix(out, "=== ")) {
				continue
			}
		case strings.HasPrefix(out, "=== NAME"):
			continue
		case !verbose && keepPass && e.Test != "" && out == e.Test+"\n":
			continue
		case strings.HasPrefix(out, "=== "):
			if !verbose {
				continue
			}
			last = e.Test
		case strings.HasPrefix(out, "--- "):
			body := held[e.Test]
			delete(held, e.Test)
			if !verbose && !strings.HasPrefix(out, "--- FAIL: ") {
				continue
			}
			if body != nil {
				out += body.String()
			}
			if i := strings.LastIndexByte(e.Test, '/'); i >= 0 {
				dst, out = hold(e.Test[:i]), indent(out)
			} else {
				last = e.Test
			}
		case isLog:
			switch {
			case !verbose:
				dst = hold(e.Test)
			case last != "" && last != e.Test:
				b.WriteString("=== NAME  " + e.Test + "\n")
			}
			if verbose {
				last = e.Test
			}
		}
		delete(open, e.Test)
		if e.Test != "" && !strings.HasSuffix(out, "\n") {
			open[e.Test] = dst
		}
		dst.WriteString(out)
	}
	return b.Bytes()
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(strings.TrimSuffix(s, "\n"), "\n", "\n    ") + "\n"
}

func logLine(s string, inLog bool) bool {
	if inLog && strings.HasPrefix(s, "        ") && !strings.HasPrefix(strings.TrimLeft(s, " "), "--- ") {
		return true
	}
	rest, indented := strings.CutPrefix(s, "    ")
	head, _, found := strings.Cut(rest, ": ")
	i := strings.LastIndexByte(head, ':')
	if !indented || !found || i <= 0 || strings.ContainsAny(head, " \t") {
		return false
	}
	_, err := strconv.Atoi(head[i+1:])
	return err == nil
}

func benchHeader(out string) bool {
	for _, p := range []string{"goos: ", "goarch: ", "pkg: ", "cpu: "} {
		if strings.HasPrefix(out, p) {
			return true
		}
	}
	return false
}
