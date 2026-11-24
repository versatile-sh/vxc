package golang

import (
	"bytes"
	"fmt"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// Build is the build context file constraints are evaluated under: GOOS, GOARCH, cgo and the build tags.
type Build struct {
	ctx build.Context
}

var defaultBuild = sync.OnceValue(func() *Build { return NewBuild(nil, nil) })

// NewBuild derives GOOS, GOARCH, CGO_ENABLED and the -tags of GOFLAGS from environ as go env does, without running it.
// A non-empty tags list replaces the -tags of GOFLAGS.
func NewBuild(tags, environ []string) *Build {
	ctx := build.Default
	env := goEnv(lookup(environ))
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

// Load reads a file once and reports false when the build constraints of an empty environment exclude it.
func Load(path string) ([]byte, bool, error) {
	return defaultBuild().Load(path)
}

// Load reads a file once and reports false when the build constraints exclude it, or when it imports "C" with cgo disabled.
func (b *Build) Load(path string) ([]byte, bool, error) { return b.LoadInto(path, nil) }

// LoadInto is Load reading into buf when its capacity holds the file; the bytes are valid until buf is reused.
func (b *Build) LoadInto(path string, buf []byte) ([]byte, bool, error) {
	name := filepath.Base(path)
	if ignoredName(name) || !strings.HasSuffix(name, ".go") || !goodName(&b.ctx, name) {
		return nil, false, nil
	}
	src, err := readInto(path, buf)
	if err != nil {
		return nil, false, err
	}
	ok, err := goodHeader(&b.ctx, src)
	if err != nil {
		return nil, false, err
	}
	return src, ok && (b.ctx.CgoEnabled || !importsC(src)), nil
}

func readInto(path string, buf []byte) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	size := 0
	if info, err := f.Stat(); err == nil && info.Size() < math.MaxInt32 {
		size = int(info.Size())
	}
	if cap(buf) < size+1 {
		buf = make([]byte, 0, max(size+1, 512))
	}
	data := buf[:0]
	for {
		n, err := f.Read(data[len(data):cap(data)])
		data = data[:len(data)+n]
		if err != nil {
			if err == io.EOF {
				err = nil
			}
			return data, err
		}
		if len(data) == cap(data) {
			data = append(data, 0)[:len(data)]
		}
	}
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

func lookup(environ []string) func(string) string {
	m := map[string]string{}
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok {
			m[k] = v
		}
	}
	return func(key string) string { return m[key] }
}

func goEnv(getenv func(string) string) map[string]string {
	file := envFile(getenv)
	get := func(key string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return file[key]
	}
	goos, goarch := get("GOOS"), get("GOARCH")
	if goos == "" {
		goos = runtime.GOOS
	}
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	cgo := goos == runtime.GOOS && goarch == runtime.GOARCH && nativeCgo(getenv)
	if v := get("CGO_ENABLED"); v == "0" || v == "1" {
		cgo = v == "1"
	}
	enabled := "0"
	if cgo {
		enabled = "1"
	}
	return map[string]string{"GOOS": goos, "GOARCH": goarch, "CGO_ENABLED": enabled, "GOFLAGS": get("GOFLAGS")}
}

func nativeCgo(getenv func(string) string) bool {
	if !cgoPorts[runtime.GOOS+"/"+runtime.GOARCH] {
		return false
	}
	if getenv("CC") != "" {
		return true
	}
	_, err := exec.LookPath(defaultCC(runtime.GOOS))
	return err == nil
}

func defaultCC(goos string) string {
	switch goos {
	case "darwin", "ios", "freebsd", "openbsd":
		return "clang"
	}
	return "gcc"
}

var cgoPorts = set("aix/ppc64", "android/386", "android/amd64", "android/arm", "android/arm64", "darwin/amd64",
	"darwin/arm64", "dragonfly/amd64", "freebsd/386", "freebsd/amd64", "freebsd/arm", "freebsd/arm64", "freebsd/riscv64",
	"illumos/amd64", "ios/amd64", "ios/arm64", "linux/386", "linux/amd64", "linux/arm", "linux/arm64", "linux/loong64",
	"linux/mips", "linux/mips64", "linux/mips64le", "linux/mipsle", "linux/ppc64", "linux/ppc64le", "linux/riscv64",
	"linux/s390x", "linux/sparc64", "netbsd/386", "netbsd/amd64", "netbsd/arm", "netbsd/arm64", "openbsd/386",
	"openbsd/amd64", "openbsd/arm", "openbsd/arm64", "openbsd/riscv64", "solaris/amd64", "windows/386", "windows/amd64",
	"windows/arm64")

func envFile(getenv func(string) string) map[string]string {
	m := map[string]string{}
	if file := getenv("GOENV"); file != "off" {
		if file == "" {
			if dir, err := os.UserConfigDir(); err == nil && dir != "" {
				file = filepath.Join(dir, "go", "env")
			}
		}
		readEnvFile(m, file, false)
	}
	if root := goroot(getenv, m); root != "" {
		readEnvFile(m, filepath.Join(root, "go.env"), true)
	}
	return m
}

func goroot(getenv func(string) string, file map[string]string) string {
	if v := getenv("GOROOT"); v != "" {
		return v
	}
	if v := file["GOROOT"]; v != "" {
		return v
	}
	bin, err := exec.LookPath("go")
	if err != nil {
		return ""
	}
	if bin, err = filepath.EvalSymlinks(bin); err != nil {
		return ""
	}
	return filepath.Dir(filepath.Dir(bin))
}

func readEnvFile(m map[string]string, file string, keep bool) {
	data, err := os.ReadFile(file)
	if err != nil {
		return
	}
	for line := range bytes.Lines(data) {
		line = bytes.TrimSuffix(line, []byte("\n"))
		i := bytes.IndexByte(line, '=')
		if i < 0 || line[0] < 'A' || 'Z' < line[0] {
			continue
		}
		if _, ok := m[string(line[:i])]; keep && ok {
			continue
		}
		m[string(line[:i])] = string(line[i+1:])
	}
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
