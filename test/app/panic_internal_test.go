package app

import (
	"context"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/recovery"
)

func runWithSeam(t *testing.T, seam func(ctx context.Context)) (int, string) {
	t.Helper()
	testSeam = seam
	t.Cleanup(func() { testSeam = nil })
	var out, errs strings.Builder
	code := Test(t.Context(), t.TempDir(), []string{"-all", "x"}, &out, &errs)
	return code, errs.String()
}

func TestAPanicInAWorkerGoroutineIsAnErrorAndNotACrash(t *testing.T) {
	code, errs := runWithSeam(t, func(ctx context.Context) {
		recovery.Go(ctx, func() { panic("injected in a worker") })
		<-ctx.Done()
	})
	if code != PanicExit || !strings.Contains(errs, "injected in a worker") {
		t.Fatalf("code %d, stderr %q: want %d and the panic named", code, errs, PanicExit)
	}
}

func TestAPanicInTheCallingGoroutineIsAnErrorAndNotACrash(t *testing.T) {
	code, errs := runWithSeam(t, func(context.Context) { panic("injected in the caller") })
	if code != PanicExit || !strings.Contains(errs, "injected in the caller") {
		t.Fatalf("code %d, stderr %q: want %d and the panic named", code, errs, PanicExit)
	}
}
