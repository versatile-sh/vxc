package typed

import (
	"context"
	"testing"
)

func TestAKitLoadWithAStandardCgoHookIsGoBackedAndRunsTheHookFirst(t *testing.T) {
	called := 0
	k := KitLoad{BeforeStandardCgo: func(context.Context) { called++ }}
	if !goBackedCompiler(k) || !goBackedCompiler(CachedList{List: k}) {
		t.Fatal("a hooked KitLoad must stay go-backed, or foreign cgo test variants lose their compiled files")
	}
	if _, ok := standardCompiler(k); !ok {
		t.Fatal("a hooked KitLoad must stay a standard cgo compiler")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, _ = k.CompileStandard(ctx, t.TempDir(), nil, false)
	if called != 1 {
		t.Fatalf("hook ran %d times, want once before the go list", called)
	}
}
