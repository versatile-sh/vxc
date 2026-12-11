// Package build compiles and links a go test binary without go test: it generates the test main,
// compiles the test variants with go tool compile and links them with go tool link.
package build

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// ErrUnsupported marks a package the native build does not handle yet; the caller builds it another way.
var ErrUnsupported = errors.New("native build: unsupported")

// Package is the package under test: its import path, directory, module and Go files by role.
type Package struct {
	ImportPath, Dir, ModulePath, GoVersion string
	GoFiles, TestGoFiles, XTestGoFiles     []string
	OtherFiles                             []string
}

// Request builds the test binary of Package at Binary, with Work as scratch space and Env for every tool.
type Request struct {
	Package Package
	Binary  string
	Work    string
	Env     []string
}

type listed struct {
	ImportPath     string
	Export         string
	Deps           []string
	DefaultGODEBUG string
	Error          *struct{ Err string }
}

// Build writes the test binary of r.Package to r.Binary; ErrUnsupported names what it cannot build yet.
func Build(ctx context.Context, r Request) error {
	p := r.Package
	if len(p.OtherFiles) > 0 {
		return fmt.Errorf("%w: non-Go source files", ErrUnsupported)
	}
	fset := token.NewFileSet()
	variant, err := parseAll(fset, p.Dir, slices.Concat(p.GoFiles, p.TestGoFiles))
	if err != nil {
		return err
	}
	xtest, err := parseAll(fset, p.Dir, p.XTestGoFiles)
	if err != nil {
		return err
	}
	funcs := &testFuncs{}
	for i, f := range variant {
		if i < len(p.GoFiles) {
			continue
		}
		if err := funcs.load(fset, f, "_test", &funcs.importTest, &funcs.needTest); err != nil {
			return err
		}
	}
	for _, f := range xtest {
		if err := funcs.load(fset, f, "_xtest", &funcs.importXtest, &funcs.needXtest); err != nil {
			return err
		}
	}
	funcs.importTest = len(variant) > 0
	funcs.importXtest = len(xtest) > 0
	vImports, err := imports(variant)
	if err != nil {
		return err
	}
	xImports, err := imports(xtest)
	if err != nil {
		return err
	}
	roots := slices.Concat(vImports, xImports, []string{"os", "reflect", "testing", "testing/internal/testdeps"})
	roots = slices.DeleteFunc(slices.Compact(sorted(roots)), func(s string) bool { return s == p.ImportPath })
	env, err := goEnv(ctx, p.Dir, r.Env, "GOTOOLDIR", "CC")
	if err != nil {
		return err
	}
	deps, err := list(ctx, p.Dir, r.Env, append([]string{"-export", "-deps"}, roots...))
	if err != nil {
		return err
	}
	cfg := importcfg{}
	for _, d := range deps {
		switch {
		case d.ImportPath == "unsafe":
			continue
		case d.Error != nil || d.Export == "":
			return fmt.Errorf("%w: dependency %s did not build", ErrUnsupported, d.ImportPath)
		case slices.Contains(d.Deps, p.ImportPath):
			return fmt.Errorf("%w: %s imports the package under test", ErrUnsupported, d.ImportPath)
		case strings.Contains(d.ImportPath, "/vendor/"):
			return fmt.Errorf("%w: vendored dependency %s", ErrUnsupported, d.ImportPath)
		}
		cfg[d.ImportPath] = d.Export
	}
	main, err := list(ctx, p.Dir, r.Env, []string{"-test", p.ImportPath})
	if err != nil {
		return err
	}
	godebug := ""
	for _, m := range main {
		if m.ImportPath == p.ImportPath+".test" {
			godebug = m.DefaultGODEBUG
		}
	}
	if err := os.MkdirAll(r.Work, 0o750); err != nil {
		return err
	}
	c := compiler{tools: env[0], work: r.Work, env: r.Env, lang: lang(p.GoVersion)}
	if _, ok := cfg["runtime/cgo"]; ok {
		c.extld = env[1]
	}
	if len(variant) > 0 {
		out, err := c.compile(ctx, p.ImportPath, cfg, abs(p.Dir, slices.Concat(p.GoFiles, p.TestGoFiles)))
		if err != nil {
			return err
		}
		cfg[p.ImportPath] = out
	}
	if len(xtest) > 0 {
		out, err := c.compile(ctx, p.ImportPath+"_test", cfg, abs(p.Dir, p.XTestGoFiles))
		if err != nil {
			return err
		}
		cfg[p.ImportPath+"_test"] = out
	}
	src := filepath.Join(r.Work, "_testmain.go")
	if err := os.WriteFile(src, testmain(funcs, p.ImportPath, p.ModulePath), 0o600); err != nil {
		return err
	}
	mainA, err := c.compile(ctx, "main", cfg, []string{src})
	if err != nil {
		return err
	}
	return c.link(ctx, cfg, mainA, r.Binary, godebug)
}

func parseAll(fset *token.FileSet, dir string, names []string) ([]*ast.File, error) {
	out := make([]*ast.File, 0, len(names))
	for _, n := range names {
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

func imports(files []*ast.File) ([]string, error) {
	var out []string
	for _, f := range files {
		for _, s := range f.Imports {
			path, err := strconv.Unquote(s.Path.Value)
			if err != nil {
				return nil, err
			}
			if path == "C" || path == "embed" {
				return nil, fmt.Errorf("%w: import %q", ErrUnsupported, path)
			}
			out = append(out, path)
		}
	}
	return out, nil
}

func sorted(s []string) []string {
	slices.Sort(s)
	return s
}

func abs(dir string, names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = filepath.Join(dir, n)
	}
	return out
}

func lang(goVersion string) string {
	parts := strings.SplitN(goVersion, ".", 3)
	if len(parts) < 2 {
		return ""
	}
	return "go" + parts[0] + "." + parts[1]
}

func goEnv(ctx context.Context, dir string, env []string, keys ...string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "go", append([]string{"env"}, keys...)...)
	cmd.Dir, cmd.Env = dir, env
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go env: %w", err)
	}
	vals := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(vals) != len(keys) {
		return nil, fmt.Errorf("go env: %d values for %d keys", len(vals), len(keys))
	}
	return vals, nil
}

func list(ctx context.Context, dir string, env []string, args []string) ([]listed, error) {
	cmd := exec.CommandContext(ctx, "go", slices.Concat([]string{"list", "-e", "-json=ImportPath,Export,Deps,DefaultGODEBUG,Error"}, args)...)
	cmd.Dir, cmd.Env = dir, env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: go list: %v: %s", ErrUnsupported, err, strings.TrimSpace(stderr.String()))
	}
	var all []listed
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var l listed
		if err := dec.Decode(&l); errors.Is(err, io.EOF) {
			return all, nil
		} else if err != nil {
			return nil, err
		}
		all = append(all, l)
	}
}

type importcfg map[string]string

func (c importcfg) write(path string) error {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "packagefile %s=%s\n", k, c[k])
	}
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

type compiler struct {
	tools, work, lang, extld string
	env                      []string
}

// CompileError is a compile or link failure with the tool's output.
type CompileError struct {
	Package string
	Output  string
}

// Error prints the package header go prints and the tool's output.
// Error prints the package header go prints and the tool's output.
func (e *CompileError) Error() string { return "# " + e.Package + "\n" + e.Output }

func (c compiler) run(ctx context.Context, pkg, tool string, args []string) error {
	cmd := exec.CommandContext(ctx, filepath.Join(c.tools, tool), args...)
	cmd.Dir, cmd.Env = c.work, c.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		return &CompileError{Package: pkg, Output: string(out)}
	}
	return nil
}

func (c compiler) compile(ctx context.Context, pkg string, cfg importcfg, files []string) (string, error) {
	name := strings.NewReplacer("/", "_", ".", "_").Replace(pkg)
	out := filepath.Join(c.work, name+".a")
	cf := filepath.Join(c.work, name+".importcfg")
	if err := cfg.write(cf); err != nil {
		return "", err
	}
	args := []string{"-o", out, "-p", pkg, "-complete", "-nolocalimports", "-importcfg", cf, "-pack"}
	if c.lang != "" && pkg != "main" {
		args = append(args, "-lang="+c.lang)
	}
	return out, c.run(ctx, pkg, "compile", append(args, files...))
}

func (c compiler) link(ctx context.Context, cfg importcfg, mainA, binary, godebug string) error {
	cf := filepath.Join(c.work, "link.importcfg")
	if err := cfg.write(cf); err != nil {
		return err
	}
	args := []string{"-o", binary, "-importcfg", cf, "-buildmode=exe", "-s", "-w"}
	if godebug != "" {
		args = append(args, "-X=runtime.godebugDefault="+godebug)
	}
	if c.extld != "" {
		args = append(args, "-extld="+c.extld)
	}
	return c.run(ctx, "link", "link", append(args, mainA))
}
