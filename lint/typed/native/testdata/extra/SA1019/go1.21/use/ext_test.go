package use_test

import (
	"testing"

	"example.com/lib"
	_ "example.com/old"
	_ "example.com/use"
)

// Deprecated: a deprecated test.
func TestDeprecated(t *testing.T) {
	lib.Old()
}

func TestExternal(t *testing.T) {
	lib.Old()
	_ = lib.T{F: 1}
}
