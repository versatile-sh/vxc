package probe

import "runtime/metrics"

// GC is a reading of the runtime's garbage collector accounting.
type GC struct {
	GCCPUSeconds   float64
	BusyCPUSeconds float64
	AllocBytes     uint64
	AllocObjects   uint64
	Cycles         uint64
}

// ReadGC samples the cumulative garbage collector CPU time, busy CPU time (total minus idle), heap allocations and cycles.
func ReadGC() GC {
	samples := []metrics.Sample{
		{Name: "/cpu/classes/gc/total:cpu-seconds"},
		{Name: "/cpu/classes/total:cpu-seconds"},
		{Name: "/cpu/classes/idle:cpu-seconds"},
		{Name: "/gc/heap/allocs:bytes"},
		{Name: "/gc/heap/allocs:objects"},
		{Name: "/gc/cycles/total:gc-cycles"},
	}
	metrics.Read(samples)
	return GC{
		GCCPUSeconds:   samples[0].Value.Float64(),
		BusyCPUSeconds: samples[1].Value.Float64() - samples[2].Value.Float64(),
		AllocBytes:     samples[3].Value.Uint64(),
		AllocObjects:   samples[4].Value.Uint64(),
		Cycles:         samples[5].Value.Uint64(),
	}
}

// Sub returns g minus before, the accounting of the interval between two readings.
func (g GC) Sub(before GC) GC {
	return GC{
		GCCPUSeconds:   g.GCCPUSeconds - before.GCCPUSeconds,
		BusyCPUSeconds: g.BusyCPUSeconds - before.BusyCPUSeconds,
		AllocBytes:     g.AllocBytes - before.AllocBytes,
		AllocObjects:   g.AllocObjects - before.AllocObjects,
		Cycles:         g.Cycles - before.Cycles,
	}
}

// Share returns the fraction of CPU time the collector used.
func (g GC) Share() float64 {
	if g.BusyCPUSeconds == 0 {
		return 0
	}
	return g.GCCPUSeconds / g.BusyCPUSeconds
}
