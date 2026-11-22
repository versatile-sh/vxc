package source

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// Build is the build context file constraints are evaluated under: GOOS, GOARCH, cgo and the build tags.
type Build struct {
	ctx build.Context
}

var defaultBuild = sync.OnceValue(func() *Build { return NewBuild(nil) })

// NewBuild reads GOOS, GOARCH, CGO_ENABLED and the -tags of GOFLAGS the way the go command does, through go env,
// so values set with go env -w count. A non-empty tags list replaces the -tags of GOFLAGS, as a command-line flag does.
func NewBuild(tags []string) *Build {
	ctx := build.Default
	env := goEnv()
	if v := env["GOOS"]; v != "" {
		ctx.GOOS = v
	}
	if v := env["GOARCH"]; v != "" {
		ctx.GOARCH = v
	}
	if v := env["CGO_ENABLED"]; v != "" {
		ctx.CgoEnabled = v == "1"
	}
	ctx.BuildTags = flagTags(env["GOFLAGS"])
	if len(tags) > 0 {
		ctx.BuildTags = tags
	}
	return &Build{ctx: ctx}
}

// Load reads a file once and reports false when the build constraints of the go command's environment exclude it.
func Load(path string) ([]byte, bool, error) {
	return defaultBuild().Load(path)
}

// Load reads a file once and reports false when the build constraints exclude it, or when it imports "C" with cgo disabled.
func (b *Build) Load(path string) ([]byte, bool, error) {
	name := filepath.Base(path)
	if ignoredName(name) || !strings.HasSuffix(name, ".go") || !goodName(&b.ctx, name) {
		return nil, false, nil
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	ok, err := goodHeader(&b.ctx, src)
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", name, err)
	}
	return src, ok && (b.ctx.CgoEnabled || !importsC(src)), nil
}

func importsC(src []byte) bool {
	if !bytes.Contains(src, []byte(`"C"`)) {
		return false
	}
	f, _ := parser.ParseFile(token.NewFileSet(), "", src, parser.ImportsOnly)
	if f == nil {
		return false
	}
	for _, spec := range f.Imports {
		if spec.Path.Value == `"C"` {
			return true
		}
	}
	return false
}

func goEnv() map[string]string {
	env := map[string]string{"GOFLAGS": os.Getenv("GOFLAGS"), "CGO_ENABLED": os.Getenv("CGO_ENABLED")}
	raw, err := exec.Command("go", "env", "-json", "GOFLAGS", "CGO_ENABLED", "GOOS", "GOARCH").Output()
	if err != nil {
		return env
	}
	got := map[string]string{}
	if json.Unmarshal(raw, &got) != nil {
		return env
	}
	return got
}

func flagTags(goflags string) []string {
	var tags []string
	for _, f := range strings.Fields(goflags) {
		if v, ok := strings.CutPrefix(strings.TrimLeft(f, "-"), "tags="); ok && strings.HasPrefix(f, "-") {
			tags = tags[:0]
			for t := range strings.SplitSeq(v, ",") {
				if t != "" {
					tags = append(tags, t)
				}
			}
		}
	}
	return tags
}
