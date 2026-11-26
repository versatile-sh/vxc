package paralleltest

import "testing"

func TestNoParallel(t *testing.T) {} // want `Function TestNoParallel missing the call to method parallel`

func TestParallel(t *testing.T) { t.Parallel() }
