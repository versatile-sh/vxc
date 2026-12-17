package build

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/envx"
)

var toolSettings = []string{
	"CC", "CGO_ENABLED", "GO386", "GOAMD64", "GOARCH", "GOARM", "GOARM64", "GOEXPERIMENT", "GOFIPS140", "GOMIPS", "GOMIPS64", "GOOS", "GOPPC64", "GORISCV64", "GOWASM",
}

var cgoSettings = []string{
	"FC", "PKG_CONFIG", "CGO_CFLAGS_ALLOW", "CGO_CFLAGS_DISALLOW", "CGO_CPPFLAGS_ALLOW", "CGO_CPPFLAGS_DISALLOW", "CGO_CXXFLAGS_ALLOW", "CGO_CXXFLAGS_DISALLOW",
	"CGO_FFLAGS_ALLOW", "CGO_FFLAGS_DISALLOW", "CGO_LDFLAGS_ALLOW", "CGO_LDFLAGS_DISALLOW",
}

// CgoSettings lists the variables that change what cgo may do or asks, and that go env -w can set; go env answers for each.
func CgoSettings() []string { return slices.Clone(cgoSettings) }

// ToolEnviron is the environment go gives to a compiler, a linker, vet or cgo: environ with the answers of go env in vals, which also hold what go env -w has set.
// A go command gets environ itself: go tells a variable from a setting, for the build tags of GOAMD64 for one.
func ToolEnviron(environ []string, vals map[string]string) []string {
	out := slices.Clip(environ)
	for _, name := range toolSettings {
		if now, _ := envx.Lookup(environ, name); vals[name] != "" && vals[name] != now {
			out = append(out, name+"="+vals[name])
		}
	}
	return out
}

// AskToolTags adds load.ToolTags to vals, the answers of go env in dir, where the tags that this program was built with may be others.
func AskToolTags(ctx context.Context, dir string, environ []string, vals map[string]string) error {
	level, _ := envx.Lookup(environ, archEnv[vals["GOARCH"]])
	if vals["GOEXPERIMENT"] == "" && vals["GOARCH"] == runtime.GOARCH && level == "" {
		return nil
	}
	cmd := scopedCommand(ctx, environ, "go", "list", "-f", `{{join context.ToolTags ","}}`, "unsafe")
	cmd.Dir, cmd.Env = dir, environ
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("go list: %w", err)
	}
	vals[load.ToolTags] = strings.TrimSpace(string(out))
	return nil
}
