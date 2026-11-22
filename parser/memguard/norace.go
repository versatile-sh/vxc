//go:build !race

package memguard

// Race reports whether the binary was built with -race.
const Race = false
