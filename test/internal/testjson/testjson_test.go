package testjson_test

import (
	"bytes"
	"math/rand/v2"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/internal/testjson"
)

const frame, errBegin, errEnd = "\x16", "\x0f", "\x0e"

var named = map[string]string{
	"pass":             frame + "=== RUN   TestA\n    a_test.go:9: logging\n" + frame + "--- PASS: TestA (0.01s)\n" + frame + "PASS\nok  \tp\t0.012s\n",
	"fail with errors": frame + "=== RUN   TestA\n" + errBegin + "    a_test.go:3: first\n        second" + errEnd + "\n    a_test.go:4: after\n" + frame + "--- FAIL: TestA (1.50s)\n" + frame + "FAIL\n" + frame + "FAIL\tp\t1.523s\n",
	"subtests": frame + "=== RUN   TestA\n" + frame + "=== RUN   TestA/x\n" + frame + "=== RUN   TestA/x/deep#01\n" + errBegin + "    a_test.go:7: deep" + errEnd + "\n" + frame + "--- FAIL: TestA/x/deep#01 (0.00s)\n" +
		frame + "--- FAIL: TestA/x (0.00s)\n" + frame + "=== RUN   TestA/skip\n    a_test.go:9: not today\n" + frame + "--- SKIP: TestA/skip (0.00s)\n" + frame + "--- FAIL: TestA (0.00s)\n" + frame + "FAIL\n",
	"parallel": frame + "=== RUN   TestP\n" + frame + "=== RUN   TestP/x\n" + frame + "=== PAUSE TestP/x\n" + frame + "=== RUN   TestP/y\n" + frame + "=== PAUSE TestP/y\n" +
		frame + "=== CONT  TestP/x\n" + frame + "=== CONT  TestP/y\n    p_test.go:5: y logs\n" + frame + "=== NAME  TestP/x\n    p_test.go:5: x logs\n" +
		frame + "--- PASS: TestP/y (0.00s)\n" + frame + "--- PASS: TestP/x (0.00s)\n" + frame + "--- PASS: TestP (0.00s)\n" + frame + "PASS\n",
	"panic": frame + "=== RUN   TestPanic\n" + frame + "--- FAIL: TestPanic (0.00s)\npanic: boom [recovered, repanicked]\n\ngoroutine 7 [running]:\ntesting.tRunner.func1.2({0x5, 0x6})\n\t/go/src/testing/testing.go:1 +0x1\nexit status 2\n" + frame + "FAIL\tp\t0.003s\n",
	"benchmarks": "goos: linux\ngoarch: amd64\n" + frame + "=== RUN   BenchmarkLog\nBenchmarkLog\nBenchmarkLog-8   \t       1\t      5.0 ns/op\n" + frame + "--- BENCH: BenchmarkLog-8\n    b_test.go:5: bench log\n" +
		frame + "=== RUN   BenchmarkFail\n" + frame + "--- FAIL: BenchmarkFail\n" + errBegin + "    b_test.go:9: bench err" + errEnd + "\n" + frame + "FAIL\n",
	"partial lines":   frame + "=== RUN   TestB\nno newline at end" + frame + "--- PASS: TestB (0.00s)\nhalf" + errBegin + "    b_test.go:1: e" + errEnd + "\n" + frame + "PASS\nok  \tp\t0.001s\n",
	"non utf-8":       frame + "=== RUN   TestV\n    v_test.go:3: \xff\xfe bad \xe2\x9c\x93 <tag> & \x01\x7f\r\n\x1b[31mred\x1b[0m\n" + frame + "--- PASS: TestV (0.00s)\n" + frame + "PASS\n",
	"escaped markers": frame + "=== RUN   TestE\n    e_test.go:2: \x1b\x16 \x1b\x0f \x1b\x0e \x1b\x1b\n" + errBegin + "    e_test.go:3: \x1b\x0e still" + errEnd + "\n" + frame + "--- FAIL: TestE (0.00s)\n" + frame + "FAIL\n",
	"long lines":      frame + "=== RUN   TestL\n    l_test.go:1: " + strings.Repeat("x", 5000) + "\n" + errBegin + "    l_test.go:2: " + strings.Repeat("é", 1500) + errEnd + "\n" + strings.Repeat("✓", 2000) + "\n" + frame + "PASS\n",
	"plain -v":        "=== RUN   TestA\n=== RUN   TestA/b\n    a_test.go:3: log\n--- FAIL: TestA (0.00s)\n    --- FAIL: TestA/b (0.00s)\n        a_test.go:4: x\nFAIL\nFAIL\tp\t0.010s\n",
	"no tests":        "testing: warning: no tests to run\n" + frame + "PASS\nok  \tp\t0.001s [no tests to run]\n",
	"empty":           "",
	"cut short":       frame + "=== RUN   TestA\n" + errBegin + "    a_test.go:1: unfinished",
	"examples":        frame + "=== RUN   ExampleOK\n" + frame + "--- PASS: ExampleOK (0.00s)\n" + frame + "=== RUN   ExampleBad\n" + frame + "--- FAIL: ExampleBad (0.00s)\ngot:\nhi\nwant:\nbye\n" + frame + "FAIL\n",
	"marker inside a log": frame + "=== RUN   TestV\n" + frame + "=== PAUSE TestV\n" + frame + "=== CONT  TestV\n    v_test.go:10: " + frame + "weird\tbytes é\n" + errBegin + "    v_test.go:11: e\n" + frame + "zz\nq" + errEnd + "\n" +
		frame + "--- PASS: TestV (0.00s)\n" + frame + "PASS\nok  \tp\t0.002s\n",
	"unframed lookalikes": frame + "=== RUN   TestS\n=== RUN   fake\n--- FAIL: fake (0.00s)\nPASS\nFAIL\nok  \tfake\t0.1s\n" + frame + "--- PASS: TestS (0.00s)\n" + frame + "PASS\n",
}

func TestTheConverterMatchesGoToolTest2jsonOnTheNamedStreams(t *testing.T) {
	tool := toolPath(t)
	for name, stream := range named {
		t.Run(name, func(t *testing.T) {
			compare(t, tool, stream)
		})
	}
}

func TestTheConverterMatchesGoToolTest2jsonOnGeneratedStreams(t *testing.T) {
	tool := toolPath(t)
	n := 300
	if testing.Short() {
		n = 40
	}
	r := rand.New(rand.NewPCG(1516, 7))
	for i := range n {
		var b strings.Builder
		for range 1 + r.IntN(18) {
			b.WriteString(piece(r))
		}
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			compare(t, tool, b.String())
		})
	}
}

func FuzzTheConverterMatchesGoToolTest2json(f *testing.F) {
	for _, s := range named {
		f.Add(s)
	}
	tool := ""
	f.Fuzz(func(t *testing.T, stream string) {
		if tool == "" {
			tool = toolPath(t)
		}
		compare(t, tool, stream)
	})
}

func TestABenchmarkNameWaitingForItsResultIsWrittenAtOnce(t *testing.T) {
	var out bytes.Buffer
	c := testjson.New(&out, "p", fixed)
	if n, err := c.Write([]byte("BenchmarkAdd-8   \t")); err != nil || n != len("BenchmarkAdd-8   \t") {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if !strings.Contains(out.String(), `"Output":"BenchmarkAdd-8   \t"`) {
		t.Fatalf("the benchmark name was held back:\n%s", out.String())
	}
	if _, err := c.Write([]byte("100\t  10 ns/op\nhalf")); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "half") {
		t.Fatalf("an unfinished plain line was written before its end:\n%s", out.String())
	}
}

func TestConvertingAStreamAllocatesPerEventNotPerByte(t *testing.T) {
	stream := []byte(named["pass"] + named["subtests"])
	allocs := testing.AllocsPerRun(20, func() {
		c := testjson.New(discard{}, "p", fixed)
		_, _ = c.Write(stream)
		_ = c.Close()
	})
	if allocs > 200 {
		t.Fatalf("converting %d bytes allocated %.0f times; budget 200", len(stream), allocs)
	}
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

func fixed() time.Time { return time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC) }

var (
	eventTime   = regexp.MustCompile(`"Time":"[^"]*",`)
	lastElapsed = regexp.MustCompile(`"Elapsed":[0-9.e+-]+\}\n$`)
)

func normalize(b []byte) string {
	b = eventTime.ReplaceAll(b, nil)
	return string(lastElapsed.ReplaceAll(b, []byte("\"Elapsed\":E}\n")))
}

func compare(t *testing.T, tool, stream string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), tool, "-t", "-p", "p")
	cmd.Stdin = strings.NewReader(stream)
	want, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var got bytes.Buffer
	c := testjson.New(&got, "p", time.Now)
	if _, err := c.Write([]byte(stream)); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if w, g := normalize(want), normalize(got.Bytes()); w != g {
		t.Fatalf("stream %q\nconverter:\n%s\ngo tool test2json:\n%s", stream, g, w)
	}
}

func toolPath(t testing.TB) string {
	t.Helper()
	if !strings.HasPrefix(runtime.Version(), testjson.GoVersion+".") && runtime.Version() != testjson.GoVersion {
		t.Skipf("toolchain %s; the converter reproduces %s", runtime.Version(), testjson.GoVersion)
	}
	out, err := exec.CommandContext(t.Context(), "go", "tool", "-n", "test2json").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

var names = []string{"TestA", "TestA/sub", "TestA/sub/deep#01", "TestB", "TestPar/x", "Test_with_under", "BenchmarkX-8", "ExampleOK"}

func message(r *rand.Rand) string {
	return []string{"boom", "got 1, want 2", "héllo ✓", "bad \xff\xfe bytes", "<html>&amp;", "tab\there", "esc \x1b\x16 marker", "cr\rhere",
		strings.Repeat("x", 1500), strings.Repeat("é", 700)}[r.IntN(10)]
}

func escaped(s string) string {
	var b strings.Builder
	for i := range len(s) {
		switch s[i] {
		case 0x16, 0x0f, 0x0e, 0x1b:
			b.WriteByte(0x1b)
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func raw(r *rand.Rand) string {
	return []string{"plain text\n", "partial", " rest", "\n", "\x1b[31mred\x1b[0m\n", "\xff\xfe bad\n", "héllo ✓\n", "\xe2\x9c", "\x93\n",
		"<html>&amp;\n", "\t tabbed\n", "\r\n", "panic: boom [recovered]\n", "goroutine 7 [running]:\n", "exit status 2\n",
		"=== RUN   Fake\n", "--- FAIL: Fake (0.00s)\n", "PASS\n", "FAIL\n", "ok  \tfake\t0.1s\n", strings.Repeat("L", 900+r.IntN(2500)),
		strings.Repeat("✓", 300+r.IntN(900)) + "\n", "goos: linux\n", "BenchmarkX-8   \t   100\t  10 ns/op\n", "BenchmarkY\n", frame + "not a frame\n", "    log: " + frame + "mid\n"}[r.IntN(27)]
}

func piece(r *rand.Rand) string {
	n := names[r.IntN(len(names))]
	d := []string{"0.00s", "0.01s", "1.50s", "12.34s"}[r.IntN(4)]
	switch r.IntN(16) {
	case 0:
		return frame + "=== RUN   " + n + "\n"
	case 1:
		return frame + "=== PAUSE " + n + "\n"
	case 2:
		return frame + "=== CONT  " + n + "\n"
	case 3:
		return frame + "=== NAME  " + n + "\n"
	case 4:
		return frame + "--- " + []string{"PASS", "FAIL", "SKIP"}[r.IntN(3)] + ": " + n + " (" + d + ")\n"
	case 5:
		return frame + "--- BENCH: " + n + "\n"
	case 6:
		return "    f_test.go:" + strconv.Itoa(1+r.IntN(99)) + ": " + escaped(message(r)) + "\n"
	case 7:
		return errBegin + "    f_test.go:9: " + escaped(message(r)) + errEnd + "\n"
	case 8:
		return errBegin + "    f_test.go:9: " + escaped(message(r)) + "\n        " + escaped(message(r)) + errEnd + "\n"
	case 9:
		return frame + []string{"PASS", "FAIL"}[r.IntN(2)] + "\n"
	case 10:
		return []string{"ok  \tp\t0.123s\n", "ok  \tp\t0.001s [no tests to run]\n", frame + "FAIL\tp\t0.200s\n"}[r.IntN(3)]
	case 11:
		return "        " + escaped(message(r)) + "\n"
	}
	return raw(r)
}
