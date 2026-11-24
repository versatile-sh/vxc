// Package wallclock is the one place of kit that reads the system clock.
package wallclock

import "time"

// Now returns the current wall-clock time.
func Now() time.Time { return time.Now() }
