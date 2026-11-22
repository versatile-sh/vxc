package engine_test

import (
	"go/token"
	"slices"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/kit/engine"
	"github.com/versatile-sh/vxc/kit/port"
)

func TestEveryScheduleVisitsEveryFileOnce(t *testing.T) {
	files := []string{"a/1.go", "a/2.go", "b/3.go", "c/4.go", "c/5.go"}
	for name, s := range engine.Schedules {
		t.Run(name, func(t *testing.T) {
			var mu sync.Mutex
			var seen []string
			engine.Run(files, 3, s, func() int { return 0 }, func(_ int, path string) {
				mu.Lock()
				seen = append(seen, path)
				mu.Unlock()
			})
			slices.Sort(seen)
			if !slices.Equal(seen, files) {
				t.Fatalf("visited %v, want %v", seen, files)
			}
		})
	}
}

func TestOncePerPackageKeepsTheNonTestFileFinding(t *testing.T) {
	at := func(file string) port.Finding {
		return port.Finding{Pos: token.Position{Filename: file}, Rule: "r", Message: "m", Package: "p"}
	}
	got := engine.OncePerPackage([]port.Finding{at("d/a_test.go"), at("d/b.go"), at("d/c.go")})
	if len(got) != 1 || got[0].Pos.Filename != "d/b.go" {
		t.Fatalf("got %v, want the finding on d/b.go only", got)
	}
}
