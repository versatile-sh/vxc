package app

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

func TestAfterFirstStartsNothingUntilCalledAndOnlyOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var ran atomic.Int32
		f := afterFirst(func() { ran.Add(1) })
		synctest.Wait()
		if ran.Load() != 0 {
			t.Fatal("the tool build must not start before the first test binary is ready")
		}
		f()
		f()
		f()
		synctest.Wait()
		if ran.Load() != 1 {
			t.Fatalf("the tool build ran %d times, want once", ran.Load())
		}
	})
}

func TestVetLoaderHoldsTheStandardCgoUntilTheGateOpensOrTheRunEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newExportGate()
		var released atomic.Bool
		go func() {
			vetLoader(nil, gate).BeforeStandardCgo(t.Context())
			released.Store(true)
		}()
		synctest.Wait()
		if released.Load() {
			t.Fatal("the hook returned before the gate opened")
		}
		gate.open()
		gate.open()
		synctest.Wait()
		if !released.Load() {
			t.Fatal("open must release the hook")
		}

		ctx, cancel := context.WithCancel(t.Context())
		var cancelled atomic.Bool
		go func() {
			vetLoader(nil, newExportGate()).BeforeStandardCgo(ctx)
			cancelled.Store(true)
		}()
		synctest.Wait()
		if cancelled.Load() {
			t.Fatal("a closed gate must hold the hook until the run ends")
		}
		cancel()
		synctest.Wait()
		if !cancelled.Load() {
			t.Fatal("cancelling the run must release the hook")
		}

		var none *exportGate
		none.open()
		vetLoader(nil, none).BeforeStandardCgo(t.Context())
	})
}
