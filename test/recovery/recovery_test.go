package recovery_test

import (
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

func TestAGroupRaisesTheFirstPanicOfItsGoroutinesInTheWaiter(t *testing.T) {
	var g recovery.Group
	g.Spawn(func() { panic("in a group") })
	g.Spawn(func() {})
	defer func() {
		p, ok := recover().(recovery.Panic)
		if !ok || p.Value != "in a group" || p.Stack == "" {
			t.Fatalf("recovered %+v, want the group's panic with its stack", p)
		}
	}()
	g.Wait()
	t.Fatal("Wait returned after a goroutine panicked")
}

func TestAPanicWithNoSinkInTheContextIsNotSwallowed(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a panic recorded with no sink was swallowed")
		}
	}()
	recovery.Record(t.Context(), "orphan")
}
