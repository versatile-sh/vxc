package test2json

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func convert(in []byte, pkg string, mode Mode, chunk int) []byte {
	var out bytes.Buffer
	c := NewConverter(&out, pkg, mode)
	for len(in) > 0 {
		n := len(in)
		if chunk > 0 {
			n = min(chunk, n)
		}
		c.Write(in[:n])
		in = in[n:]
	}
	c.Close()
	return out.Bytes()
}

func inputs(t *testing.T) map[string][]byte {
	t.Helper()
	files, err := filepath.Glob("testdata/*.test")
	if err != nil || len(files) == 0 {
		t.Fatalf("no testdata: %v", err)
	}
	all := map[string][]byte{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		all[strings.TrimSuffix(filepath.Base(f), ".test")] = b
	}
	all["no-trailing-newline"] = []byte("\x16=== RUN   TestA\nlog without newline")
	all["fail-line-appended"] = []byte("\x16=== RUN   TestA\n\x16--- FAIL: TestA (0.00s)\n\x16FAIL\nFAIL\tp\t0.001s\n")
	all["ok-line-appended"] = []byte("\x16=== RUN   TestA\n\x16--- PASS: TestA (0.00s)\n\x16PASS\nok  \tp\t0.001s [no tests to run]\n")
	all["panic-after-run"] = []byte("\x16=== RUN   TestA\npanic: boom\n\ngoroutine 1 [running]:\nFAIL\tp\t0.002s\n")
	all["crash-no-newline"] = []byte("\x16=== RUN   TestA\nsignal: killed")
	return all
}

func canonical(t *testing.T, stream []byte, merge bool) string {
	t.Helper()
	var b strings.Builder
	var held map[string]any
	flush := func() {
		if held != nil {
			out, _ := json.Marshal(held)
			b.Write(out)
			b.WriteByte('\n')
			held = nil
		}
	}
	for line := range bytes.SplitSeq(stream, []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(line, &m); err != nil {
			t.Fatalf("bad event %q: %v", line, err)
		}
		if _, ok := m["Time"]; !ok {
			t.Fatalf("event without Time: %s", line)
		}
		delete(m, "Time")
		if _, wall := m["Elapsed"]; wall && m["Test"] == nil {
			m["Elapsed"] = true
		}
		if merge && m["Action"] == "output" && held != nil && held["Action"] == "output" && held["Test"] == m["Test"] && held["OutputType"] == m["OutputType"] {
			held["Output"] = held["Output"].(string) + m["Output"].(string)
			continue
		}
		flush()
		held = m
	}
	flush()
	return b.String()
}

func TestMatchesTheGoTool(t *testing.T) {
	path, err := exec.Command("go", "tool", "-n", "test2json").Output()
	if err != nil {
		t.Fatalf("go tool -n test2json: %v", err)
	}
	tool := strings.TrimSpace(string(path))
	all := inputs(t)
	if len(all) < 24 {
		t.Fatalf("only %d inputs, the parity claim needs the Go testdata and the edge cases", len(all))
	}
	for name, in := range all {
		cmd := exec.Command(tool, "-t", "-p", "example.com/p")
		cmd.Stdin = bytes.NewReader(in)
		want, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if g, w := canonical(t, convert(slices.Clone(in), "example.com/p", Timestamp, 0), false), canonical(t, want, false); g != w {
			t.Errorf("%s whole write differs from the go tool:\n got %s\nwant %s", name, g, w)
		}
		wantMerged := canonical(t, want, true)
		for _, chunk := range []int{1, 2, 3, 5, 7, 64, 1023, 1024, 1025, 4095, 4096, 4097} {
			if g := canonical(t, convert(slices.Clone(in), "example.com/p", Timestamp, chunk), true); g != wantMerged {
				t.Errorf("%s chunk %d differs from the go tool (adjacent output events of one test are merged here, because the real tool splits them at its own chunk boundaries too):\n got %s\nwant %s", name, chunk, g, wantMerged)
			}
		}
	}
}
