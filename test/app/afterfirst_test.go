package app

import (
	"context"
	"sync/atomic"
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

func TestVetLoaderHoldsTheStandardCgoUntilTheGateOpensOrTheRunEnds(t *testing.T) {
	gate := newExportGate()
	hold := vetLoader(nil, gate).BeforeStandardCgo
	var opened atomic.Bool
	returned := make(chan bool)
	go func() {
		hold(context.Background())
		returned <- opened.Load()
	}()
	opened.Store(true)
	gate.open()
	gate.open()
	if !<-returned {
		t.Fatal("the hook returned before the gate opened")
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	vetLoader(nil, newExportGate()).BeforeStandardCgo(ctx)

	var none *exportGate
	none.open()
	vetLoader(nil, none).BeforeStandardCgo(context.Background())
}
