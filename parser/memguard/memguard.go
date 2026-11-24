// Package memguard checks allocation ceilings in plain tests: allocations and bytes per operation, and the live heap an
// operation keeps, each row naming the pull request that set its ceiling.
package memguard

import (
	_ "embed"
	"runtime"
	"runtime/metrics"
	"slices"
	"testing"
)

// Fixture is a fixed, gofmt-clean Go file of about 12 KB that every guard parses, so ceilings move only with the code.
//
//go:embed fixture.go.txt
var Fixture []byte

const runs = 100

const liveTrials = 5

// RaceSlack is the factor on the Allocs ceilings under -race, where the pools of the standard library refill more often.
const RaceSlack = 1.5

// Row is one guarded operation: Allocs caps allocations per call (RaceAllocs under -race when set, else Allocs times RaceSlack),
// Bytes the bytes per call when above zero, Live the bytes Keep's result holds, and PR names the pull request that set them.
type Row struct {
	Name       string
	Op         func()
	Allocs     float64
	RaceAllocs float64
	Bytes      int64
	Keep       func() any
	Live       uint64
	PR         string
}

// Check runs each row warm and fails the ones above a ceiling; under -race, where sync.Pool drops items at random, Allocs
// gets RaceSlack and Bytes is not checked. It must not run beside a parallel test.
func Check(t *testing.T, rows []Row) {
	t.Helper()
	for _, r := range rows {
		if r.Op != nil {
			r.Op()
			n, ceiling := testing.AllocsPerRun(runs, r.Op), r.Allocs
			if Race {
				ceiling *= RaceSlack
				if r.RaceAllocs > 0 {
					ceiling = r.RaceAllocs
				}
			}
			t.Logf("%s: %v allocations per call", r.Name, n)
			if n > ceiling {
				t.Errorf("%s: %v allocations per call, ceiling %v set by %s", r.Name, n, ceiling, r.PR)
			}
			if r.Bytes > 0 && !Race {
				b := BytesPerOp(r.Op)
				t.Logf("%s: %d bytes per call", r.Name, b)
				if b > r.Bytes {
					t.Errorf("%s: %d bytes per call, ceiling %d set by %s", r.Name, b, r.Bytes, r.PR)
				}
			}
		}
		if r.Keep != nil {
			b := LiveBytes(r.Keep)
			t.Logf("%s: keeps %d live bytes", r.Name, b)
			if b > r.Live {
				t.Errorf("%s: keeps %d live bytes, ceiling %d set by %s", r.Name, b, r.Live, r.PR)
			}
		}
	}
}

// BytesPerOp returns the bytes op allocates per call, measured by testing.Benchmark.
func BytesPerOp(op func()) int64 {
	return testing.Benchmark(func(b *testing.B) {
		b.Helper()
		b.ReportAllocs()
		for b.Loop() {
			op()
		}
	}).AllocedBytesPerOp()
}

var live = []metrics.Sample{{Name: "/gc/heap/live:bytes"}}

// LiveBytes returns the growth of the live heap, after a collection, while the value build returns is reachable. It is the
// median of liveTrials measurements, because the first collections after a build still count floating garbage.
func LiveBytes(build func() any) uint64 {
	var grew [liveTrials]uint64
	for i := range grew {
		liveHeap()
		before := liveHeap()
		v := build()
		after := liveHeap()
		runtime.KeepAlive(v)
		if after > before {
			grew[i] = after - before
		}
	}
	slices.Sort(grew[:])
	return grew[liveTrials/2]
}

func liveHeap() uint64 {
	runtime.GC()
	metrics.Read(live)
	return live[0].Value.Uint64()
}
