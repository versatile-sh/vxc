package app

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

func TestTheSizeOfAPackageIsThatOfItsTestFilesWhateverTheLineEndings(t *testing.T) {
	sizes := func(end string) map[string]int64 {
		dir := t.TempDir()
		for name, lines := range map[string][]string{"a.go": {"package a", "var A = 1"}, "a_test.go": {"package a", "var B = 1"}, "x_test.go": {"package a_test"}} {
			body := ""
			for _, l := range lines {
				body += l + end
			}
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return testSizes([]*load.Package{
			{ImportPath: "a", Dir: dir, GoFiles: []string{"a.go"}, TestGoFiles: []string{"a_test.go"}, XTestGoFiles: []string{"x_test.go"}},
			{ImportPath: "untested", Dir: dir, GoFiles: []string{"a.go"}},
		})
	}
	unix, windows := sizes("\n"), sizes("\r\n")
	want := map[string]int64{"a": untestedSize + 20 + 15, "untested": untestedSize}
	if !maps.Equal(unix, want) || !maps.Equal(windows, want) {
		t.Errorf("sizes %v and with CRLF %v, want %v", unix, windows, want)
	}
}
