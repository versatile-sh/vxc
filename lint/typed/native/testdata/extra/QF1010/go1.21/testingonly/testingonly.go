package testingonly

import "testing"

func helper(t *testing.T, b []byte) {
	t.Errorf("%s", b)
	t.Logf("%s", []byte("x"))
}
