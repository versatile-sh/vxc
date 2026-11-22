package p

import (
	"time"
	t2 "time"
)

// Stamp reads the wall clock.
func Stamp() time.Time {
	return time.Now()
}

// Alias reads it through an alias.
func Alias() time.Duration {
	return t2.Since(t2.Time{})
}

// Shadow declares a local that hides the import.
func Shadow() {
	time := struct{ Now func() int }{}
	_ = time.Now()
}

// Spelled puts comments inside the selector.
func Spelled() {
	_ = time. /* a */ /* b */ Until(time.Time{})
}

// Quiet only names the package.
func Quiet() time.Duration {
	return time.Second
}
