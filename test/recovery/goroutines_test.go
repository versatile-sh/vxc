package recovery_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var started = regexp.MustCompile(`(^|[^A-Za-z_.])go [A-Za-z_.]+\(|\.Go\(func\(`)

func TestEveryGoroutineOfTheEngineRecoversItsPanic(t *testing.T) {
	err := filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || strings.Contains(filepath.ToSlash(p), "/recovery/") {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		lines := strings.Split(string(raw), "\n")
		for i, l := range lines {
			trimmed := strings.TrimSpace(l)
			if strings.HasPrefix(trimmed, "//") || !started.MatchString(l) || strings.Contains(l, "recovery.Go") || strings.Contains(l, "startTracer") {
				continue
			}
			if i+1 >= len(lines) || !regexp.MustCompile(`defer .*([Cc]atch|recover)`).MatchString(lines[i+1]) {
				t.Errorf("%s:%d starts a goroutine that does not recover its panic: %s", p, i+1, trimmed)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
