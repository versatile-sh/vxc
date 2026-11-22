package golang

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

// NewBuild reads GOOS, GOARCH, CGO_ENABLED and the -tags of GOFLAGS through go env, so go env -w values count;
// without a go command it keeps the go/build defaults. A non-empty tags list replaces the -tags of GOFLAGS.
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

// Key names the build context: GOOS, GOARCH, cgo, the build tags and the release tags of the toolchain.
func (b *Build) Key() string {
	return fmt.Sprint(b.ctx.GOOS, b.ctx.GOARCH, b.ctx.CgoEnabled, b.ctx.BuildTags, b.ctx.ReleaseTags)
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
		return nil, false, err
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
	goBin, err := exec.LookPath("go")
	if err != nil {
		return map[string]string{}
	}
	cmd := &exec.Cmd{Path: goBin, Args: []string{"go", "env", "-json", "GOFLAGS", "CGO_ENABLED", "GOOS", "GOARCH"}}
	raw, err := cmd.Output()
	got := map[string]string{}
	if err != nil || json.Unmarshal(raw, &got) != nil {
		return map[string]string{}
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
