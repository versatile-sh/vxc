package app

import (
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/build"
)

func TestEveryVariableThatGoEnvWCanSetForABuildIsInTheKey(t *testing.T) {
	dir := t.TempDir()
	seen := map[cache.Key]string{cgoCacheKey(t, map[string]string{}, dir): "nothing set"}
	for _, name := range append(build.CgoSettings(), saltEnv...) {
		v := "one"
		switch {
		case name == "GOFLAGS":
			v = "-gcflags=-N"
		case strings.HasPrefix(name, "CGO_"):
			v = "-g"
		}
		k := cgoCacheKey(t, map[string]string{name: v}, dir)
		if other, ok := seen[k]; ok {
			t.Errorf("%s and %s have one key", name, other)
		}
		seen[k] = name
	}
}
