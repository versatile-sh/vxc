package errcheck_test

import (
	"slices"
	"testing"

	upstream "github.com/kisielk/errcheck/errcheck"

	"github.com/versatile-sh/vxc/lint/typed/native/errcheck"
)

// The default exclusions are a copy of upstream's list: a bump of errcheck that changes it fails here, and the
// differential oracle in lint/typed/native then shows what else changed.
func TestDefaultExclusionsAreUpstreams(t *testing.T) {
	t.Parallel()
	if !slices.Equal(errcheck.DefaultExcludedSymbols, upstream.DefaultExcludedSymbols) {
		t.Errorf("the default exclusions differ from upstream's\nnative:   %q\nupstream: %q", errcheck.DefaultExcludedSymbols, upstream.DefaultExcludedSymbols)
	}
}
