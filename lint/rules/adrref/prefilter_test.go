package adrref

import (
	"go/build"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/parser/scan"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func TestPrefilterKeepsEveryMatch(t *testing.T) {
	alphabet := []string{"a", "A", "d", "D", "r", "R", "-", "/", "s", "1", " ", "_", "K", "ſ", "0"}
	var walk func(prefix string, depth int)
	walk = func(prefix string, depth int) {
		if matches([]byte(prefix)) != pattern().MatchString(prefix) {
			t.Fatalf("matches(%q) differs from the pattern", prefix)
		}
		if depth == 0 {
			return
		}
		for _, a := range alphabet {
			walk(prefix+a, depth-1)
		}
	}
	walk("", 5)
}

func TestMatchesEqualsThePatternOnEveryTokenOfTheStandardLibrary(t *testing.T) {
	checked := 0
	for _, dir := range []string{"net/http", "go/types", "runtime", "cmd/go/internal/work"} {
		files, _ := filepath.Glob(filepath.Join(build.Default.GOROOT, "src", dir, "*.go"))
		for _, path := range files {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var p syntax.Parser
			s, _ := p.Parse(src)
			if s == nil {
				continue
			}
			for i, k := range s.TokKind {
				if k != scan.Comment && k != scan.String {
					continue
				}
				text := s.TokText(uint32(i))
				got := matches(text)
				if want := pattern().Match(text); got != want {
					t.Fatalf("%s: matches(%.80q) = %v, pattern %v", path, text, got, want)
				}
				checked++
			}
		}
	}
	if checked < 50000 {
		t.Fatalf("checked %d tokens", checked)
	}
}
