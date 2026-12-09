package main

import (
	"os"
	"testing"

	"github.com/versatile-sh/vxc/kit/inittrace"
)

const (
	initAllocsBudget = 1650
	initAllocsMargin = 1650
)

func TestMain(m *testing.M) {
	if os.Getenv(inittrace.ProbeEnv) == "1" {
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestStartupInitWorkStaysInBudget(t *testing.T) {
	w, err := inittrace.Measure(t.Context(), os.Args[0], os.Environ())
	if err != nil {
		t.Fatal(err)
	}
	if w.Allocs > initAllocsBudget-initAllocsMargin {
		t.Errorf("package init made %d allocations (%d bytes), over the budget %d less its margin %d; heaviest: %+v", w.Allocs, w.Bytes, initAllocsBudget, initAllocsMargin, w.Heaviest(12))
	}
}
