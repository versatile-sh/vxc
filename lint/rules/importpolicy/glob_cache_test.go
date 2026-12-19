package importpolicy

import (
	"fmt"
	"testing"
)

func TestCompileCacheIsBounded(t *testing.T) {
	for i := range 3 * maxCompiled {
		if _, err := compile(fmt.Sprintf("example.com/pkg%d/*", i)); err != nil {
			t.Fatalf("pattern %d did not compile: %v", i, err)
		}
	}
	if n := stored.Load(); n > maxCompiled {
		t.Fatalf("cache holds %d patterns, want at most %d", n, maxCompiled)
	}
}
