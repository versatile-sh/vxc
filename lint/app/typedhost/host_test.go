package typedhost

import (
	"maps"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestLeversAreTheSwitches(t *testing.T) {
	if got := slices.Sorted(maps.Keys(leverSwitches)); !slices.Equal(got, typedapi.Levers) {
		t.Fatalf("switches %v, typedapi.Levers %v", got, typedapi.Levers)
	}
}
