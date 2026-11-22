package corpus

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type listedPkg struct {
	ImportPath                                               string
	Dir                                                      string
	GoFiles, TestGoFiles, XTestGoFiles, Imports, TestImports []string
	XTestImports                                             []string
	Error                                                    *struct{ Err string }
}

func run(ctx context.Context, dir string, env []string, name string, args ...string) ([]byte, []byte, int, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		return out.Bytes(), errb.Bytes(), ee.ExitCode(), nil
	}
	return out.Bytes(), errb.Bytes(), 0, err
}

var offline = []string{"GOPROXY=off", "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local", "GOWORK=off"}

func listModule(ctx context.Context, dir string) ([]listedPkg, error) {
	out, errb, code, err := run(ctx, dir, offline, "go", "list", "-e", "-json=ImportPath,Dir,GoFiles,TestGoFiles,XTestGoFiles,Imports,TestImports,XTestImports,Error", "./...")
	if err != nil || code != 0 {
		return nil, fmt.Errorf("go list: exit %d %v %.200s", code, err, errb)
	}
	var pkgs []listedPkg
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p listedPkg
		if err := dec.Decode(&p); err != nil {
			return nil, err
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

// closure returns the packages with tests that must run when a file of edited changes: edited itself and every
// package that imports it, directly, through other packages of the module, or from its tests.
func closure(pkgs []listedPkg, edited string, testFile bool) []string {
	imports := map[string][]string{}
	for _, p := range pkgs {
		imports[p.ImportPath] = p.Imports
	}
	var out []string
	for _, p := range pkgs {
		if len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 {
			continue
		}
		if p.ImportPath == edited {
			out = append(out, p.ImportPath)
			continue
		}
		if testFile {
			continue
		}
		seen := map[string]bool{}
		var visit func(string) bool
		visit = func(q string) bool {
			if q == edited {
				return true
			}
			if seen[q] {
				return false
			}
			seen[q] = true
			return slices.ContainsFunc(imports[q], visit)
		}
		roots := slices.Concat(p.Imports, p.TestImports, p.XTestImports)
		if slices.ContainsFunc(roots, visit) {
			out = append(out, p.ImportPath)
		}
	}
	slices.Sort(out)
	return out
}

var gitEnv = []string{"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=c", "GIT_AUTHOR_EMAIL=c@example.com", "GIT_COMMITTER_NAME=c", "GIT_COMMITTER_EMAIL=c@example.com"}

func initGit(ctx context.Context, dir string) error {
	_ = os.RemoveAll(filepath.Join(dir, ".git"))
	for _, a := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-q", "-m", "base"}} {
		if _, e, code, err := run(ctx, dir, gitEnv, "git", a...); err != nil || code != 0 {
			return fmt.Errorf("git %v: %d %v %.200s", a, code, err, e)
		}
	}
	return nil
}

func selectedBy(ctx context.Context, dir, bin string) ([]string, error) {
	out, errb, code, err := run(ctx, dir, append(slices.Clone(offline), gitEnv...), bin, "-since", "HEAD", "-dry-run", "-no-cache", "-format", "json", "./...")
	if err != nil || code != 0 {
		return nil, fmt.Errorf("vxtest: exit %d %v %.200s", code, err, errb)
	}
	var res struct {
		Result struct {
			All      bool
			Selected []struct{ Package string }
		}
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return nil, err
	}
	var sel []string
	for _, s := range res.Result.Selected {
		sel = append(sel, s.Package)
	}
	slices.Sort(sel)
	return sel, nil
}

// StageSelect applies up to five synthetic edits, one at a time, and compares vxtest -dry-run with an independent
// reverse-import closure computed from go list.
func StageSelect(ctx context.Context, dir, bin string, r *Result) error {
	pkgs, err := listModule(ctx, dir)
	if err != nil {
		r.Status, r.Detail = Skip, err.Error()
		return nil
	}
	if err := initGit(ctx, dir); err != nil {
		return err
	}
	type edit struct {
		file, pkg string
		test      bool
	}
	var edits []edit
	h := fnv.New64a()
	h.Write([]byte(dir))
	rng := rand.New(rand.NewPCG(h.Sum64(), 7))
	for _, p := range pkgs {
		if p.Error != nil {
			continue
		}
		for _, f := range p.GoFiles {
			edits = append(edits, edit{filepath.Join(p.Dir, f), p.ImportPath, false})
		}
		for _, f := range slices.Concat(p.TestGoFiles, p.XTestGoFiles) {
			edits = append(edits, edit{filepath.Join(p.Dir, f), p.ImportPath, true})
		}
	}
	rng.Shuffle(len(edits), func(i, j int) { edits[i], edits[j] = edits[j], edits[i] })
	var chosen []edit
	nt := 0
	for _, e := range edits {
		if e.test && nt >= 1 || len(chosen) >= 5 {
			continue
		}
		nt += map[bool]int{true: 1}[e.test]
		chosen = append(chosen, e)
	}
	for _, e := range chosen {
		orig, err := os.ReadFile(e.file)
		if err != nil {
			continue
		}
		if err := os.WriteFile(e.file, append(slices.Clone(orig), "\n// vxc corpus edit\n"...), 0o600); err != nil {
			return err
		}
		got, gerr := selectedBy(ctx, dir, bin)
		_ = os.WriteFile(e.file, orig, 0o600)
		r.Files++
		rel, _ := filepath.Rel(dir, e.file)
		want := closure(pkgs, e.pkg, e.test)
		switch {
		case gerr != nil:
			r.Crashes++
			r.Diffs = appendCapped(r.Diffs, rel+": "+gerr.Error())
		case !slices.Equal(got, want):
			r.Divergent++
			r.Diffs = appendCapped(r.Diffs, fmt.Sprintf("%s: vxtest %s | closure %s", rel, abbreviate(got), abbreviate(want)))
		default:
			r.Equal++
		}
	}
	return nil
}

func abbreviate(l []string) string {
	s := strings.Join(l, ",")
	if len(s) > 180 {
		return s[:180] + "..."
	}
	return s
}

// StageExec runs go test and vxtest -all on a small module and compares the exit code and the failing packages.
func StageExec(ctx context.Context, dir, bin string, r *Result) error {
	pkgs, err := listModule(ctx, dir)
	if err != nil {
		r.Status, r.Detail = Skip, err.Error()
		return nil
	}
	tested := 0
	for _, p := range pkgs {
		if len(p.TestGoFiles)+len(p.XTestGoFiles) > 0 {
			tested++
		}
	}
	if tested == 0 || tested > 15 {
		r.Status, r.Detail = Skip, fmt.Sprintf("%d packages with tests, run only for 1 to 15", tested)
		return nil
	}
	flags := []string{"-json", "-count=1", "-short", "-timeout=90s"}
	failing := func(out []byte) []string {
		var fails []string
		dec := json.NewDecoder(bytes.NewReader(out))
		for dec.More() {
			var e struct{ Action, Package, ImportPath, Test string }
			if dec.Decode(&e) != nil {
				break
			}
			if e.Test == "" && (e.Action == "fail" && e.Package != "" || e.Action == "build-fail" && e.ImportPath != "") {
				fails = append(fails, e.Action+" "+e.Package+e.ImportPath)
			}
		}
		slices.Sort(fails)
		return slices.Compact(fails)
	}
	env := slices.Concat(offline, gitEnv)
	gOut, _, gCode, gerr := run(ctx, dir, env, "go", append([]string{"test"}, append(flags, "./...")...)...)
	vOut, vErr, vCode, verr := run(ctx, dir, env, bin, append([]string{"-all", "-no-cache", "./...", "--"}, flags...)...)
	r.Files = tested
	switch {
	case gerr != nil || verr != nil:
		r.Crashes++
		r.Detail = fmt.Sprintf("go test: %v; vxtest: %v", gerr, verr)
	case gCode != vCode || !slices.Equal(failing(gOut), failing(vOut)):
		r.Divergent = 1
		r.Diffs = append(r.Diffs, fmt.Sprintf("exit go test %d, vxtest %d; failing go test %s | vxtest %s; vxtest stderr %.200s", gCode, vCode, abbreviate(failing(gOut)), abbreviate(failing(vOut)), vErr))
	default:
		r.Equal = tested
		r.Detail = fmt.Sprintf("exit %d, %d failing packages", gCode, len(failing(gOut)))
	}
	return nil
}
