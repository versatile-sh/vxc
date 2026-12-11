package test2json

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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
	all["panic"] = []byte("\x16=== RUN   TestA\npanic: boom\n\ngoroutine 1 [running]:\nFAIL\tp\t0.002s\n")
	all["crash-no-newline"] = []byte("\x16=== RUN   TestA\nsignal: killed")
	return all
}

func normalize(t *testing.T, stream []byte) string {
	t.Helper()
	var b strings.Builder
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
		if _, ok := m["Elapsed"]; ok {
			m["Elapsed"] = true
		}
		out, _ := json.Marshal(m)
		b.Write(out)
		b.WriteByte('\n')
	}
	return b.String()
}

func TestMatchesTheGoTool(t *testing.T) {
	path, err := exec.Command("go", "tool", "-n", "test2json").Output()
	if err != nil {
		t.Fatalf("go tool -n test2json: %v", err)
	}
	tool := strings.TrimSpace(string(path))
	for name, in := range inputs(t) {
		cmd := exec.Command(tool, "-t", "-p", "example.com/p")
		cmd.Stdin = bytes.NewReader(in)
		want, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := convert(in, "example.com/p", Timestamp, 0)
		if g, w := normalize(t, got), normalize(t, want); g != w {
			t.Errorf("%s differs from the go tool:\n got %s\nwant %s", name, g, w)
		}
	}
}
