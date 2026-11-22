// Package quiet shows where a nolint directive can go.
package quiet

import (
	"fmt"
	"os"
	"time"
)

// Stamp reads the wall clock on purpose.
func Stamp() time.Time {
	return time.Now() //nolint:clock-seam // benchmarks need wall time
}

// Dump prints debug output.
//
//nolint:forbid-call // debug helper, never called in production
func Dump() {
	fmt.Println("a")
	fmt.Println("b")
}

// Home reads one variable and prints it.
func Home() {
	//nolint:env-root // read once at start-up
	home := os.Getenv("HOME")
	fmt.Println(home)
}

func init() { //nolint:gochecknoinits // registers the driver
}

// Log silences a rule that reports nothing on this line.
func Log() {
	_ = time.Now() //nolint:env-root
}
