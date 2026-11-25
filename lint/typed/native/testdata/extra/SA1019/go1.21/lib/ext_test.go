package lib_test

import (
	"testing"

	"example.com/lib"
	"example.com/old"
)

func TestExternal(t *testing.T) {
	lib.Old()
	var v lib.T
	_ = v.F
	old.F()
}
