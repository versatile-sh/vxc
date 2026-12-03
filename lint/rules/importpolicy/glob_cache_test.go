package importpolicy

import (
	"fmt"
	"testing"
)

func TestCompileCacheIsBounded(t *testing.T) {
	for i := range 3 * maxCompiled {
		if g := compile(fmt.Sprintf("example.com/pkg%d/*", i)); g == nil {
			t.Fatalf("pattern %d did not compile", i)
		}
	}
	if n := stored.Load(); n > maxCompiled {
		t.Fatalf("cache holds %d patterns, want at most %d", n, maxCompiled)
	}
}
