package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileLinesObserveWhatTheProfileFlagsWrote(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"c.out": "mode: set\n", "cpu.prof": "x", "mem.prof": "y"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	lines, err := profileLines(dir, []string{"-v", "-coverprofile=c.out", "-cpuprofile=cpu.prof", "-memprofile=mem.prof"})
	got := strings.Join(lines, "\n")
	for _, want := range []string{"-coverprofile=c.out sha256 ", "-cpuprofile=cpu.prof written", "-memprofile=mem.prof written"} {
		if err != nil || !strings.Contains(got, want) {
			t.Fatalf("lines lack %q: %q, %v", want, got, err)
		}
	}
}

func TestProfileLinesFailWhenAProfileIsMissingOrEmpty(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "empty.prof"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for flag, want := range map[string]string{"-cpuprofile=gone.prof": "was not written", "-memprofile=empty.prof": "is empty", "-coverprofile=empty.prof": "is empty"} {
		if _, err := profileLines(dir, []string{flag}); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: want an error containing %q, got %v", flag, want, err)
		}
	}
}
