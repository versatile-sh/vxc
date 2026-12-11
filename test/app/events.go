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
		var e event
		if json.Unmarshal(line, &e) == nil && e.Test != "" {
			out = append(out, e)
		}
	}
	return out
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

func text(evs []event, verbose bool) []byte {
	var b bytes.Buffer
	held, open := map[string]*bytes.Buffer{}, map[string]*bytes.Buffer{}
	hold := func(test string) *bytes.Buffer {
		if held[test] == nil {
			held[test] = &bytes.Buffer{}
		}
		return held[test]
	}
	last, logging := "", map[string]bool{}
	for _, e := range evs {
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
			if !verbose && (out == "PASS\n" || strings.HasPrefix(out, "=== ")) {
				continue
			}
		case strings.HasPrefix(out, "=== NAME"):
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
