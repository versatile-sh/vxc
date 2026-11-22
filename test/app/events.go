package app

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/test/cost"
)

var test2json = sync.OnceValues(func() (string, error) {
	out, err := exec.CommandContext(context.Background(), "go", "tool", "-n", "test2json").Output()
	return strings.TrimSpace(string(out)), err
})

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

func recordTests(book *cost.Book, pkg string, evs []event) {
	for _, e := range evs {
		if e.Test != "" && (e.Action == "pass" || e.Action == "fail") {
			book.RecordTest(pkg, e.Test, e.Elapsed, e.Action == "pass")
		}
	}
}

func text(evs []event, verbose bool) []byte {
	failed := map[string]bool{}
	for _, e := range evs {
		if e.Action == "fail" && e.Test != "" {
			failed[e.Test] = true
		}
	}
	var b bytes.Buffer
	for _, e := range evs {
		if e.Action == "build-output" {
			b.WriteString(e.Output)
			continue
		}
		if e.Action != "output" {
			continue
		}
		top, _, _ := strings.Cut(e.Test, "/")
		switch {
		case verbose:
		case e.Test == "" && (e.Output == "PASS\n" || strings.HasPrefix(e.Output, "=== ") || strings.HasPrefix(e.Output, "ok  \t") || strings.HasPrefix(e.Output, "FAIL\t")):
			continue
		case e.Test != "" && !failed[e.Test] && !failed[top]:
			continue
		case strings.HasPrefix(e.Output, "=== "):
			continue
		}
		b.WriteString(e.Output)
	}
	return b.Bytes()
}
