// Package memory sets the Go runtime's collector target and soft memory limit with one precedence for every vxc tool:
// the GOGC and GOMEMLIMIT environment, then the tool's memory: section, then the top-level one of vxc.yml, then the default.
package memory

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"strconv"
	"strings"
	"sync/atomic"
)

// Config is a memory: section. GCPercent is the collector target (GOGC) and Limit the soft memory limit, in GOMEMLIMIT's
// syntax (512MiB, 2GiB), off, or auto (0.75 of the machine's ceiling, Fallback when unreadable); zero values leave the setting to the next source.
type Config struct {
	GCPercent int    `yaml:"gc_percent,omitempty"`
	Limit     string `yaml:"limit,omitempty"`
	Fallback  string `yaml:"-"`
}

// Over returns c with the settings it leaves unset taken from base.
func (c Config) Over(base Config) Config {
	if c.GCPercent == 0 {
		c.GCPercent = base.GCPercent
	}
	if c.Limit == "" {
		c.Limit = base.Limit
	}
	if c.Fallback == "" {
		c.Fallback = base.Fallback
	}
	return c
}

// Validate reports a gc_percent below 1 or a limit GOMEMLIMIT would not accept; the collector cannot be turned off.
func (c Config) Validate() error {
	if c.GCPercent < 0 {
		return fmt.Errorf("memory.gc_percent: %d is not a positive percentage", c.GCPercent)
	}
	if c.Limit != "" && c.Limit != "auto" {
		if _, err := ParseLimit(c.Limit); err != nil {
			return fmt.Errorf("memory.limit: %w", err)
		}
	}
	return nil
}

var units = []struct {
	suffix string
	shift  uint
}{{"KiB", 10}, {"MiB", 20}, {"GiB", 30}, {"TiB", 40}, {"B", 0}, {"", 0}}

// ParseLimit reads a limit in GOMEMLIMIT's syntax: bytes with an optional B, KiB, MiB, GiB or TiB suffix, or off for none.
func ParseLimit(s string) (int64, error) {
	if s == "off" {
		return math.MaxInt64, nil
	}
	for _, u := range units {
		num, ok := strings.CutSuffix(s, u.suffix)
		if !ok {
			continue
		}
		n, err := strconv.ParseInt(num, 10, 64)
		if err != nil || n < 0 || n > math.MaxInt64>>u.shift {
			break
		}
		return n << u.shift, nil
	}
	return 0, fmt.Errorf("%q is not a size such as 512MiB or 2GiB, nor off", s)
}

// Apply sets the collector target and the memory limit from cfg, falling back to def, except where getenv has GOGC or
// GOMEMLIMIT, which the runtime already applied; it returns the settings it left to the environment and those it set.
func Apply(getenv func(string) string, cfg, def Config) (Config, error) {
	chosen.Store(getenv("GOGC") != "" || cfg.GCPercent != 0)
	cfg = cfg.Over(def)
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	if getenv("GOGC") != "" {
		cfg.GCPercent = 0
	} else if cfg.GCPercent > 0 {
		debug.SetGCPercent(cfg.GCPercent)
	}
	if getenv("GOMEMLIMIT") != "" {
		cfg.Limit = ""
	} else if cfg.Limit != "" {
		if n, ok := resolve(cfg); ok {
			debug.SetMemoryLimit(n)
		}
	}
	return cfg, nil
}

func resolve(cfg Config) (int64, bool) {
	if cfg.Limit != "auto" {
		n, err := ParseLimit(cfg.Limit)
		return n, err == nil
	}
	if n, ok := Auto(os.ReadFile); ok {
		return n, true
	}
	if cfg.Fallback == "" {
		return 0, false
	}
	n, err := ParseLimit(cfg.Fallback)
	return n, err == nil
}

var chosen atomic.Bool

// Phase sets the collector target to percent for one phase of a run, unless GOGC or a memory: section chose the target;
// the function it returns restores the previous one.
func Phase(percent int) func() {
	if chosen.Load() {
		return func() {}
	}
	prev := debug.SetGCPercent(percent)
	return func() { debug.SetGCPercent(prev) }
}

// HeapGoalCap bounds the heap goal of a memory-heavy phase, whatever the soft limit.
const HeapGoalCap = 2560 << 20

// HeapGoal returns the heap size a memory-heavy phase may grow to under a soft limit: a quarter of it, at most HeapGoalCap.
func HeapGoal(limit int64) int64 {
	return min(limit/4, HeapGoalCap)
}

// PercentToward returns the collector target that puts the next heap goal at goal bytes for a live heap, within floor and ceil.
func PercentToward(goal, live int64, floor, ceil int) int {
	if live <= 0 {
		return ceil
	}
	return int(min(max(100*(goal-live)/live, int64(floor)), int64(ceil)))
}

// Tune keeps the collector target between floor and ceil so each cycle's heap goal stays near the soft limit's HeapGoal,
// re-read after every cycle, until stop is called. It does nothing when GOGC or a memory: section chose the target.
func Tune(floor, ceil int) (stop func()) {
	if chosen.Load() {
		return func() {}
	}
	t := &tuner{goal: HeapGoal(debug.SetMemoryLimit(-1)), floor: floor, ceil: ceil, prev: debug.SetGCPercent(floor)}
	t.sample = []metrics.Sample{{Name: "/gc/heap/live:bytes"}}
	t.arm()
	return func() {
		t.done.Store(true)
		debug.SetGCPercent(t.prev)
	}
}

type tuner struct {
	goal          int64
	floor, ceil   int
	prev, current int
	sample        []metrics.Sample
	done          atomic.Bool
}

type sentinel struct{ next *sentinel }

func (t *tuner) arm() {
	runtime.SetFinalizer(&sentinel{}, func(*sentinel) {
		if t.done.Load() {
			return
		}
		metrics.Read(t.sample)
		if t.sample[0].Value.Kind() == metrics.KindUint64 {
			if p := PercentToward(t.goal, int64(t.sample[0].Value.Uint64()), t.floor, t.ceil); p != t.current {
				t.current = p
				debug.SetGCPercent(p)
			}
		}
		t.arm()
	})
}
