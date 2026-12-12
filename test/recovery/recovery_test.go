package recovery_test

import (
	"context"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/test/recovery"
)

func TestAPanicInAGoroutineIsReportedAndCancelsTheContext(t *testing.T) {
	ctx, sink := recovery.With(t.Context())
	done := make(chan struct{})
	recovery.Go(ctx, func() {
		defer close(done)
		panic("boom")
	})
	<-done
	<-ctx.Done()
	if got := sink.Report(); !strings.Contains(got, "panic: boom") {
		t.Fatalf("report %q does not name the panic", got)
	}
	if got := sink.Report(); got != "" {
		t.Fatalf("a second report is %q, want none", got)
	}
}

func TestADetachedPanicReachesTheNextReportOfAnySink(t *testing.T) {
	func() {
		defer recovery.CatchDetached()
		panic("detached")
	}()
	_, sink := recovery.With(t.Context())
	if got := sink.Report(); !strings.Contains(got, "panic: detached") {
		t.Fatalf("report %q lost the detached panic", got)
	}
}
