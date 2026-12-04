package sa1019

import (
	"testing"

	"github.com/versatile-sh/vxc/tools/staticcheck/knowledge"
)

func TestTheStandardLibraryTableIsUpstreams(t *testing.T) {
	if len(stdlib) != len(knowledge.StdlibDeprecations) {
		t.Fatalf("%d entries, upstream has %d", len(stdlib), len(knowledge.StdlibDeprecations))
	}
	for name, want := range knowledge.StdlibDeprecations {
		if got := stdlib[name]; got.since != want.DeprecatedSince || got.alternative != want.AlternativeAvailableSince {
			t.Errorf("%s: %+v, upstream has %+v", name, got, want)
		}
	}
}
