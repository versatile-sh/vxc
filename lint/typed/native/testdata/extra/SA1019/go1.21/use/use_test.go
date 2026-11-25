package use

import (
	"testing"

	"example.com/lib"
)

func TestInternal(t *testing.T) {
	lib.Old()
	deprecatedUser()
}
