// Package memory sets the Go runtime's collector target and soft memory limit with one precedence for every vxc tool:
// the GOGC and GOMEMLIMIT environment, then the tool's memory: section, then the top-level one of vxc.yml, then the default.
package memory

import (
	"fmt"
	"math"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
)

// Config is a memory: section. GCPercent is the collector target (GOGC) and Limit the soft memory limit, in GOMEMLIMIT's
// syntax (512MiB, 2GiB) or off; zero values leave the setting to the next source.
type Config struct {
	GCPercent int    `yaml:"gc_percent,omitempty"`
	Limit     string `yaml:"limit,omitempty"`
}

// Over returns c with the settings it leaves unset taken from base.
func (c Config) Over(base Config) Config {
	if c.GCPercent == 0 {
		c.GCPercent = base.GCPercent
	}
	if c.Limit == "" {
		c.Limit = base.Limit
	}
	return c
}

// Validate reports a gc_percent below 1 or a limit GOMEMLIMIT would not accept; the collector cannot be turned off.
func (c Config) Validate() error {
	if c.GCPercent < 0 {
		return fmt.Errorf("memory.gc_percent: %d is not a positive percentage", c.GCPercent)
	}
	if c.Limit != "" {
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
		n, _ := ParseLimit(cfg.Limit)
		debug.SetMemoryLimit(n)
	}
	return cfg, nil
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
