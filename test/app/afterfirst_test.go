package app

import (
	"context"
	"testing"
)

func TestStartingSpawnsNothingUntilCalledAndOnlyOnce(t *testing.T) {
	spawned, ran := 0, 0
	f := starting(func(g func()) { spawned++; g() }, func() { ran++ })
	if spawned != 0 || ran != 0 {
		t.Fatalf("spawned %d ran %d: the tool build must not start before the first test binary is ready", spawned, ran)
	}
	f()
	f()
	f()
	if spawned != 1 || ran != 1 {
		t.Fatalf("spawned %d ran %d: the tool build must start once", spawned, ran)
	}
}

func TestExportGateHoldsTheVetCgoUntilTheBatchExportedOrTheRunEnds(t *testing.T) {
	g := newExportGate()
	select {
	case <-g.c:
		t.Fatal("the gate must start closed to waiters")
	default:
	}
	g.open()
	g.open()
	select {
	case <-g.c:
	default:
		t.Fatal("open must release the waiters")
	}
	g.wait(context.Background())

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	newExportGate().wait(ctx)
	var none *exportGate
	none.open()
	none.wait(context.Background())
}
