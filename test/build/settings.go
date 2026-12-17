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

// CgoSettings lists the variables that change what cgo may do or asks, and that go env -w can set; go env answers for each.
func CgoSettings() []string {
	out := []string{"FC", "PKG_CONFIG"}
	for _, flags := range []string{"CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_FFLAGS", "CGO_LDFLAGS"} {
		out = append(out, flags+"_ALLOW", flags+"_DISALLOW")
	}
	return out
}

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
