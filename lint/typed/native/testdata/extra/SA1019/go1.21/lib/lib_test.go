package lib

import "testing"

func TestOwn(t *testing.T) {
	Old()
	var v T
	_ = v.F
}
