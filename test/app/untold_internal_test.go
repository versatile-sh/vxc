package app

import (
	"bytes"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
)

func TestAFailureWithoutAResultLineIsCountedAndPrintsNothing(t *testing.T) {
	pkgs := []*load.Package{{ImportPath: "example.com/a"}, {ImportPath: "example.com/b"}}
	for _, asJSON := range []bool{false, true} {
		var out bytes.Buffer
		pr := &printer{w: &out, rf: goFlags{json: asJSON}, pkgs: pkgs, outs: make([]outcome, 2), ready: make([]bool, 2), order: []int{0, 1}}
		pr.done(0, outcome{failed: true})
		pr.done(1, outcome{})
		if !pr.untold || pr.failed || out.Len() > 0 {
			t.Errorf("json %t: untold %t, failed %t, printed %q", asJSON, pr.untold, pr.failed, out.String())
		}
	}
}
