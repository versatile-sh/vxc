package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileLinesObserveWhatTheProfileFlagsWrote(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"c.out": "mode: set\n", "cpu.prof": "x", "mem.prof": ""} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got := strings.Join(profileLines(dir, []string{"-v", "-coverprofile=c.out", "-cpuprofile=cpu.prof", "-memprofile=mem.prof", "-cpuprofile=gone.prof"}), "\n")
	for _, want := range []string{"-coverprofile=c.out sha256 ", "-cpuprofile=cpu.prof written true", "-memprofile=mem.prof written false", "-cpuprofile=gone.prof missing"} {
		if !strings.Contains(got, want) {
			t.Fatalf("lines lack %q: %q", want, got)
		}
	}
}
