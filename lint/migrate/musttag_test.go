package migrate

import (
	"slices"
	"strings"
	"testing"
)

func TestMusttagIsNotDelegated(t *testing.T) {
	res, _ := migrated(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [musttag]\n  settings:\n    musttag:\n      functions:\n        - name: example.com/m/enc.Encode\n          tag: yaml\n          arg-pos: 0\n")
	if slices.Contains(res.Delegate, "musttag") || slices.Contains(res.Lost(), "musttag") {
		t.Fatalf("musttag is native: delegate %v, lost %v", res.Delegate, res.Lost())
	}
	it, ok := item(res, "musttag")
	if !ok || it.Status != Migrated {
		t.Fatalf("musttag item %+v, want migrated", it)
	}
	if !strings.Contains(res.Config, "example.com/m/enc.Encode") {
		t.Fatalf("the functions setting must travel to the native analyzer:\n%s", res.Config)
	}
}
