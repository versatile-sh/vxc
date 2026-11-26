package host_test

import "testing"

func TestRowserrcheck(t *testing.T) {
	runHosted(t, "rowserrcheck", "rowserrcheck", map[string]any{})
	runHosted(t, "rowserrcheck", "rowserrcheckpkg", map[string]any{"packages": []any{"rowserrcheckpkg/db"}})
}
