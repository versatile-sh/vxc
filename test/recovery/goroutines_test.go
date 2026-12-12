package recovery_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	started   = regexp.MustCompile(`(^|[^A-Za-z_.])go [A-Za-z_.]+\(|\.Go\(func\(`)
	recovered = regexp.MustCompile(`defer .*([Cc]atch|[Dd]one\(|recover)`)
	signalled = regexp.MustCompile(`defer .*[Dd]one\(`)
)

func engineSources(t *testing.T) []string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "list", "-deps", "-f", `{{if not .Standard}}{{range .GoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}{{end}}`, "github.com/versatile-sh/vxc/test/app")
	cmd.Dir = ".."
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -deps of the engine: %v", err)
	}
	var files []string
	for _, f := range strings.Fields(string(out)) {
		slash := filepath.ToSlash(f)
		if strings.HasPrefix(f, root+string(filepath.Separator)) && !strings.Contains(slash, "/test/recovery/") {
			files = append(files, f)
		}
	}
	if len(files) < 50 {
		t.Fatalf("only %d engine source files found, the dependency walk is broken", len(files))
	}
	return files
}

func TestEveryGoroutineReachableFromTheEngineRecoversItsPanic(t *testing.T) {
	for _, p := range engineSources(t) {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(raw), "\n")
		for i, l := range lines {
			trimmed := strings.TrimSpace(l)
			if strings.HasPrefix(trimmed, "//") || !started.MatchString(l) || strings.Contains(l, "recovery.Go") || strings.Contains(l, "startTracer") {
				continue
			}
			if i+1 >= len(lines) || !recovered.MatchString(lines[i+1]) {
				t.Errorf("%s:%d starts a goroutine that does not recover its panic: %s", p, i+1, trimmed)
				continue
			}
			if signalled.MatchString(lines[i+1]) {
				continue
			}
			if later := laterDefer(lines, i); later != 0 {
				t.Errorf("%s:%d defers after the recovery of the goroutine at line %d, so it runs before the panic is recorded; pass it to Done", p, later, i+1)
			}
		}
	}
}

func laterDefer(lines []string, start int) int {
	indent := len(lines[start]) - len(strings.TrimLeft(lines[start], "\t"))
	closing := strings.Repeat("\t", indent) + "}"
	body := strings.Repeat("\t", indent+1) + "defer "
	for j := start + 2; j < len(lines); j++ {
		if strings.HasPrefix(lines[j], closing) {
			return 0
		}
		if strings.HasPrefix(lines[j], body) {
			return j + 1
		}
	}
	return 0
}

func TestTheScanFindsADeferThatRunsBeforeThePanicIsRecorded(t *testing.T) {
	wrong := strings.Split("\tgo func() {\n\t\tdefer g.Catch()\n\t\tdefer wg.Done()\n\t}()\n", "\n")
	if laterDefer(wrong, 0) != 3 {
		t.Fatal("the scan misses a defer after the recovery")
	}
	right := strings.Split("\tgo func() {\n\t\tdefer g.Catch()\n\t\twork()\n\t}()\n\tdefer last()\n", "\n")
	if laterDefer(right, 0) != 0 {
		t.Fatal("the scan reads past the end of the goroutine")
	}
}
