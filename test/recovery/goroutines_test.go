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
	recovered = regexp.MustCompile(`defer .*([Cc]atch|recover)`)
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
			}
		}
	}
}
