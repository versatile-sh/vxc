// Package debug is vxc's opt-in cost layer: VXC_DEBUG selects profiles, a trace, counters and a report written on exit.
// It is off by default and every recording call then costs one atomic load.
package debug

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"strings"
)

var modeNames = map[string]bool{"cpu": true, "heap": true, "allocs": true, "trace": true, "counters": true, "live": true}

// Begin starts the modes named by VXC_DEBUG and returns the function that stops them and writes the files and report.
// VXC_DEBUG_DIR sets the output directory and VXC_DEBUG_ADDR the live address.
func Begin(getenv func(string) string, w io.Writer) (stop func()) {
	modes := parseModes(getenv("VXC_DEBUG"), w)
	if len(modes) == 0 {
		return noop
	}
	dir := getenv("VXC_DEBUG_DIR")
	if dir == "" {
		dir = "vxc-debug"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintf(w, "vxc debug: %v\n", err)
		return noop
	}
	reset()
	began = now()
	on.Store(true)
	var closers []func()
	fail := func(what string, err error) { fmt.Fprintf(w, "vxc debug: %s: %v\n", what, err) }
	if modes["cpu"] {
		if f, err := os.Create(filepath.Join(dir, "cpu.pprof")); err != nil {
			fail("cpu", err)
		} else if err := pprof.StartCPUProfile(f); err != nil {
			fail("cpu", err)
			_ = f.Close()
		} else {
			closers = append(closers, func() { pprof.StopCPUProfile(); _ = f.Close() })
		}
	}
	if modes["trace"] {
		if f, err := os.Create(filepath.Join(dir, "trace.out")); err != nil {
			fail("trace", err)
		} else if err := trace.Start(f); err != nil {
			fail("trace", err)
			_ = f.Close()
		} else {
			closers = append(closers, func() { trace.Stop(); _ = f.Close() })
		}
	}
	if modes["live"] {
		addr := getenv("VXC_DEBUG_ADDR")
		if addr == "" {
			addr = "127.0.0.1:6060"
		}
		if shut, err := startLive(addr); err != nil {
			fail("live", err)
		} else {
			closers = append(closers, shut)
		}
	}
	return func() {
		for _, c := range closers {
			c()
		}
		on.Store(false)
		if modes["heap"] {
			runtime.GC()
			profile(dir, "heap", w)
		}
		if modes["allocs"] {
			profile(dir, "allocs", w)
		}
		r := snapshot()
		if b, err := json.MarshalIndent(r, "", "  "); err != nil {
			fail("report", err)
		} else if err := os.WriteFile(filepath.Join(dir, "report.json"), b, 0o644); err != nil {
			fail("report", err)
		}
		r.print(w)
	}
}

func parseModes(list string, w io.Writer) map[string]bool {
	modes := map[string]bool{}
	for _, m := range strings.Split(list, ",") {
		m = strings.TrimSpace(m)
		switch {
		case m == "":
		case modeNames[m]:
			modes[m] = true
		default:
			fmt.Fprintf(w, "vxc debug: unknown mode %q\n", m)
		}
	}
	return modes
}

func profile(dir, name string, w io.Writer) {
	f, err := os.Create(filepath.Join(dir, name+".pprof"))
	if err == nil {
		err = pprof.Lookup(name).WriteTo(f, 0)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		fmt.Fprintf(w, "vxc debug: %s: %v\n", name, err)
	}
}
