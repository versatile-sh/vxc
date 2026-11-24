//go:build unix

package app_test

import (
	"os"
	"os/signal"
	"strings"
	"testing"
)

var interrupted = map[string]string{
	"go.mod":      "module example.com/s\n\ngo 1.22\n",
	"s/s.go":      "package s\n",
	"s/s_test.go": "package s\n\nimport (\n\t\"os\"\n\t\"os/signal\"\n\t\"testing\"\n)\n\nfunc TestInterruptNotIgnored(t *testing.T) {\n\tif testing.Short() || signal.Ignored(os.Interrupt) {\n\t\tt.Fatal(\"SIGINT ignored\")\n\t}\n}\n",
}

func TestTestBinaryKeepsDefaultInterrupt(t *testing.T) {
	if testing.Short() || signal.Ignored(os.Interrupt) {
		t.Skip("this process already ignores SIGINT")
	}
	env(t)
	dir := t.TempDir()
	write(t, dir, interrupted)
	cache := t.TempDir()
	code, out, errOut := run(t, dir, "-all", "-cache", cache)
	if code != 0 || !strings.Contains(out, "ok  \texample.com/s/s\t") {
		t.Fatalf("a test binary must start with SIGINT at its default, as under go test: code %d out %q err %q", code, out, errOut)
	}
	code, out, _ = run(t, dir, "-all", "-cache", cache)
	if code != 0 || !strings.Contains(out, "ok  \texample.com/s/s\t(cached)") {
		t.Fatalf("its passing result must be cached: code %d out %q", code, out)
	}
}
