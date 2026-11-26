package paralleltestignore

import "testing"

func TestNoParallel(t *testing.T) {}

func TestParallel(t *testing.T) { t.Parallel() }
