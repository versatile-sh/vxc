package host_test

import "testing"

func TestParalleltest(t *testing.T) {
	runHosted(t, "paralleltest", "paralleltest", map[string]any{})
	runHosted(t, "paralleltest", "paralleltestignore", map[string]any{"ignore-missing": true})
}
