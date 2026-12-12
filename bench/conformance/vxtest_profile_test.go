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

func TestACgoScenarioIsSkippedWithoutCgoAndNeverEqual(t *testing.T) {
	t.Setenv("CGO_ENABLED", "0")
	s := &Scenario{Name: "race", Peers: []string{"go-test"}, Tags: []string{"cgo"}}
	tool := Tool{Peers: []Side{{Name: "go-test"}}}
	cells := runScenario(t.Context(), tool, s, map[string]string{"go-test": "1"}, nil)
	if len(cells) != 1 || cells[0].Status != Skip || !strings.Contains(cells[0].Detail, "needs cgo") {
		t.Fatalf("want one skipped cell naming cgo, got %+v", cells)
	}
}
