// Package debug is vxc's opt-in debug bundle: VXC_DEBUG selects profiles, a trace and counters, written on exit with a
// report, the run's decisions and a manifest; while it is off every recording call costs one atomic load.
package debug

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"slices"
	"strings"
	"time"
)

var modeNames = map[string]bool{"cpu": true, "heap": true, "allocs": true, "trace": true, "counters": true, "live": true, "watchdog": true, "mutex": true, "block": true}

const parentEnv = "VXC_DEBUG_PARENT"

// Begin starts the modes VXC_DEBUG of environ names and returns the function that stops them and writes the bundle.
// VXC_DEBUG_DIR, VXC_DEBUG_ADDR and VXC_DEBUG_STALL (watchdog, default 30s) set the output, live and stall settings.
func Begin(environ []string, w io.Writer) (stop func()) {
	getenv := lookup(environ)
	modes := parseModes(getenv("VXC_DEBUG"), w)
	if len(modes) == 0 {
		return noop
	}
	dir, err := bundleDir(getenv)
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		fmt.Fprintf(w, "vxc debug: %v\n", err)
		return noop
	}
	reset()
	fail := func(what string, err error) { fmt.Fprintf(w, "vxc debug: %s: %v\n", what, err) }
	manifest := newManifest(environ, os.ReadFile)
	if err := writeJSON(filepath.Join(dir, "manifest.json"), manifest); err != nil {
		fail("manifest", err)
	}
	restoreParent := setParent(dir, getenv(parentEnv))
	began = now()
	on.Store(true)
	var closers []func()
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
	if modes["watchdog"] {
		stall := 30 * time.Second
		if v := getenv("VXC_DEBUG_STALL"); v != "" {
			if d, err := time.ParseDuration(v); err != nil || d <= 0 {
				fail("watchdog", fmt.Errorf("VXC_DEBUG_STALL %q is not a positive duration", v))
			} else {
				stall = d
			}
		}
		tick := time.NewTicker(max(stall/4, time.Millisecond))
		closers = append(closers, startWatchdog(stall, w, tick.C, now), tick.Stop)
	}
	if modes["mutex"] {
		runtime.SetMutexProfileFraction(1)
	}
	if modes["block"] {
		runtime.SetBlockProfileRate(1)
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
		if modes["mutex"] {
			profile(dir, "mutex", w)
			runtime.SetMutexProfileFraction(0)
		}
		if modes["block"] {
			profile(dir, "block", w)
			runtime.SetBlockProfileRate(0)
		}
		r := snapshot()
		if err := writeJSON(filepath.Join(dir, "report.json"), r); err != nil {
			fail("report", err)
		}
		if err := writeEvents(filepath.Join(dir, "events.jsonl")); err != nil {
			fail("events", err)
		}
		r.print(w)
		manifest.complete()
		if err := writeJSON(filepath.Join(dir, "manifest.json"), manifest); err != nil {
			fail("manifest", err)
		}
		restoreParent()
	}
}

func bundleDir(getenv func(string) string) (string, error) {
	if parent := getenv(parentEnv); parent != "" {
		return filepath.Join(parent, "children", fmt.Sprintf("%s-%d", filepath.Base(os.Args[0]), os.Getpid())), nil
	}
	dir := getenv("VXC_DEBUG_DIR")
	if dir == "" {
		dir = "vxc-debug"
	}
	return filepath.Abs(dir)
}

func setParent(dir, prev string) (restore func()) {
	_ = os.Setenv(parentEnv, dir)
	return func() {
		if prev != "" {
			_ = os.Setenv(parentEnv, prev)
		} else {
			_ = os.Unsetenv(parentEnv)
		}
	}
}

func lookup(environ []string) func(string) string {
	return func(key string) string {
		for _, kv := range slices.Backward(environ) {
			if k, v, ok := strings.Cut(kv, "="); ok && k == key {
				return v
			}
		}
		return ""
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
