package tparallel

import "testing"

func TestTop(t *testing.T) { // want "TestTop should call t.Parallel on the top level as well as its subtests"
	t.Run("sub", func(t *testing.T) {
		t.Parallel()
	})
}

func TestSubs(t *testing.T) { // want "TestSubs's subtests should call t.Parallel"
	t.Parallel()
	t.Run("sub", func(t *testing.T) {})
}
