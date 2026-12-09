//go:build parity

package paritytest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

var (
	govetAnalyzers = []string{"copylocks", "errorsas", "lostcancel", "nilness", "printf", "unusedresult"}
	goVetAnalyzers = []string{"copylocks", "errorsas", "lostcancel", "printf", "unusedresult"}
)

const typedGolangciConfig = `version: "2"
run:
  timeout: 60m
linters:
  default: none
  enable: [%s]
  settings:
%s
  exclusions:
    generated: disable
issues:
  max-issues-per-linter: 0
  max-same-issues: 0
  uniq-by-line: false
`

const seedBase = `package %s

import (
	vxscontext "context"
	vxserrors "errors"
	vxsfmt "fmt"
	vxslog "log"
	vxsregexp "regexp"
	vxsstrings "strings"
	vxssync "sync"
	vxstime "time"
)

type vxSeedLock struct{ mu vxssync.Mutex }

func vxSeedLogf(format string, args ...interface{}) { vxslog.Printf(format, args...) }

func vxSeedAll(l vxSeedLock, err error) {
	vxsfmt.Printf("%%d\n", "x")
	vxSeedLogf("%%s\n", 1)
	var p *vxSeedLock
	if p == nil {
		_ = p.mu
	}
	vxsfmt.Sprintf("x")
	var e *vxSeedLock
	vxserrors.As(err, e)
	ctx, _ := vxscontext.WithCancel(vxscontext.Background())
	_ = ctx
}

func vxSeedSA() {
	vxsregexp.MustCompile("(")
	_ = vxsstrings.Replace("a", "b", "c", 0)
	vxstime.Sleep(1)
	var m map[string]int
	m["a"] = 1
}
`

const seedTest = `package %s

import vxstesting "testing"

func TestVxSeed(t *vxstesting.T) { t.Errorf("%%d", "x") }
`

const seedWrap = `package %s

import vxsfmt "fmt"

// VxSeedLogf%d wraps fmt.Printf for the parity seeds.
func VxSeedLogf%d(format string, args ...interface{}) { vxsfmt.Printf(format, args...) }
`

const seedCall = `package %s

import vxseeda %q

func vxSeedCall%d() { vxseeda.VxSeedLogf%d("%%d", "x") }
`

type listed struct {
	ImportPath, Name, Dir string
	Imports               []string
	Module                *struct{ Path string }
}

// seed writes violations of every govet analyzer into a sample of the corpus packages, plus a printf wrapper in one
// package called from a package that already imports it, so findings depend on facts across packages; it returns the
// number of seeded files.
func seed(t *testing.T, dir string) int {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "list", "-e", "-json=ImportPath,Name,Dir,Imports,Module", "./...")
	cmd.Dir = dir
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	var pkgs []listed
	byPath := map[string]listed{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		var p listed
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if p.Name == "" || strings.Contains(p.Dir, "testdata") || strings.Contains(p.Dir, "vendor") {
			continue
		}
		pkgs = append(pkgs, p)
		byPath[p.ImportPath] = p
	}
	var written []string
	put := func(p listed, name, body string) {
		path := filepath.Join(p.Dir, name)
		if _, err := os.Stat(path); err == nil {
			t.Fatalf("%s exists; remove the seeds of an earlier run", path)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		written = append(written, path)
	}
	t.Cleanup(func() {
		for _, f := range written {
			_ = os.Remove(f)
		}
	})
	step := max(1, len(pkgs)/12)
	for i := 0; i < len(pkgs); i += step {
		put(pkgs[i], "zz_vxseed.go", fmt.Sprintf(seedBase, pkgs[i].Name))
		if pkgs[i].Name != "main" {
			put(pkgs[i], "zz_vxseed_test.go", fmt.Sprintf(seedTest, pkgs[i].Name))
		}
	}
	pairs := 0
	for _, b := range pkgs {
		for _, imp := range b.Imports {
			a, ok := byPath[imp]
			if !ok || a.Name == "main" || pairs == 4 {
				continue
			}
			put(a, fmt.Sprintf("zz_vxseed_wrap%d.go", pairs), fmt.Sprintf(seedWrap, a.Name, pairs, pairs))
			put(b, fmt.Sprintf("zz_vxseed_call%d.go", pairs), fmt.Sprintf(seedCall, b.Name, a.ImportPath, pairs, pairs))
			pairs++
			break
		}
	}
	return len(written)
}

func vxlintTyped(t *testing.T, dir, names string, extra ...string) []string {
	t.Helper()
	var out, errOut bytes.Buffer
	args := append([]string{"-rules", "none", "-typed", names, "-no-config", "-uniq-by-line=false"}, append(extra, dir)...)
	err := app.Tool{Host: typedhost.Host{}}.Lint(args, &out, &errOut)
	if err != nil && !errors.Is(err, app.ErrFindings) {
		t.Fatalf("vxlint: %v\n%s", err, errOut.String())
	}
	return normalize(t, dir, out.Bytes())
}

func golangci(t *testing.T, dir, linter, settings string) []string {
	t.Helper()
	cfg := filepath.Join(t.TempDir(), "golangci.yml")
	if err := os.WriteFile(cfg, []byte(fmt.Sprintf(typedGolangciConfig, linter, settings)), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "golangci-lint", "run", "-c", cfg, "--allow-parallel-runners", "--enable-only", linter, "--output.text.path", "stdout",
		"--output.text.print-issued-lines=false", "--output.text.colors=false", "--path-mode", "abs", "./...")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	exitCode(t, "golangci-lint", 1, cmd.Run())
	failOnErrors(t, "golangci-lint", stderr.Bytes())
	var kept []byte
	for _, line := range strings.Split(stdout.String(), "\n") {
		if !findingLine.MatchString(line) {
			continue
		}
		msg, ok := strings.CutSuffix(line, " ("+linter+")")
		if !ok {
			t.Fatalf("golangci-lint reported a diagnostic of another linter: %s", line)
		}
		pos, rest, _ := strings.Cut(msg, ": ")
		rest = rest[strings.Index(rest, ": ")+2:]
		kept = append(kept, pos+": "+rest+"\n"...)
	}
	return normalize(t, dir, kept)
}

func engine(t *testing.T, dir string, names []string) []string {
	t.Helper()
	as, err := full.Select(names)
	if err != nil {
		t.Fatal(err)
	}
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Levers: typed.AllLevers()})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("vxlint: %d errors, first: %v", len(res.Errors), res.Errors[0])
	}
	var raw []byte
	for _, f := range res.Findings {
		raw = append(raw, f.String()+"\n"...)
	}
	return normalize(t, dir, raw)
}

func seeded(t *testing.T) (string, int) {
	t.Helper()
	dir := corpusDir(t)
	if os.Getenv("VX_PARITY_SEED") == "0" {
		return dir, 0
	}
	return dir, seed(t, dir)
}

func same(t *testing.T, what, tool string, ours, theirs []string, seeds int) {
	t.Helper()
	if !slices.Equal(ours, theirs) {
		t.Fatalf("%s parity broken: vxlint=%d %s=%d\nonly vxlint: %v\nonly %s: %v", what, len(ours), tool, len(theirs), minus(ours, theirs), tool, minus(theirs, ours))
	}
	if seeds > 0 && len(ours) < seeds {
		t.Fatalf("%d seeded files gave only %d findings", seeds, len(ours))
	}
	t.Logf("%s parity: vxlint=%d %s=%d, identical, %d seeded files", what, len(ours), tool, len(theirs), seeds)
}

func TestTypedGovetMatchesGolangciLint(t *testing.T) {
	dir, seeds := seeded(t)
	theirs := golangci(t, dir, "govet", "    govet:\n      disable-all: true\n      enable: ["+strings.Join(govetAnalyzers, ", ")+"]")
	names := strings.Join(govetAnalyzers, ",")
	ours := vxlintTyped(t, dir, names, "-no-cache")
	cache := t.TempDir()
	cold := vxlintTyped(t, dir, names, "-cache-dir", cache)
	warm := vxlintTyped(t, dir, names, "-cache-dir", cache)
	same(t, "govet", "golangci-lint", ours, theirs, seeds)
	if !slices.Equal(cold, ours) || !slices.Equal(warm, ours) {
		t.Fatalf("the cache changed the findings: uncached=%d cold=%d warm=%d", len(ours), len(cold), len(warm))
	}
}

func TestTypedGoVetAnalyzersMatchGoVet(t *testing.T) {
	dir, seeds := seeded(t)
	args := []string{"vet"}
	for _, a := range goVetAnalyzers {
		args = append(args, "-"+a)
	}
	cmd := exec.CommandContext(t.Context(), "go", append(args, "./...")...)
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	exitCode(t, "go vet", 1, err)
	var kept []byte
	for _, line := range strings.Split(string(raw), "\n") {
		if findingLine.MatchString(line) {
			kept = append(kept, line+"\n"...)
		} else if line != "" && !strings.HasPrefix(line, "# ") {
			t.Fatalf("go vet reported an error instead of a verdict: %s", line)
		}
	}
	same(t, "go vet", "go vet", engine(t, dir, goVetAnalyzers), normalize(t, dir, kept), seeds)
}

func TestTypedStaticcheckMatchesStaticcheckAndGolangciLint(t *testing.T) {
	dir, seeds := seeded(t)
	cmd := exec.CommandContext(t.Context(), "staticcheck", "-checks", "SA*", "-f", "text", "./...")
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	exitCode(t, "staticcheck", 1, err)
	var kept []byte
	for _, line := range strings.Split(string(raw), "\n") {
		if !findingLine.MatchString(line) {
			if line != "" {
				t.Fatalf("staticcheck reported an error instead of a verdict: %s", line)
			}
			continue
		}
		kept = append(kept, line[:strings.LastIndex(line, " (SA")]+"\n"...)
	}
	same(t, "staticcheck SA", "staticcheck", engine(t, dir, saChecks()), normalize(t, dir, kept), seeds)
	theirs := golangci(t, dir, "staticcheck", "    staticcheck:\n      checks: [\"SA*\"]")
	same(t, "staticcheck SA", "golangci-lint", vxlintTyped(t, dir, strings.Join(saChecks(), ","), "-no-cache"), theirs, seeds)
}

func TestTypedVlintAnalyzersMatchVlint(t *testing.T) {
	dir := corpusDir(t)
	cmd := exec.CommandContext(t.Context(), "vlint", "-errstring", "-noskipenv", "./...")
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	exit := exitCode(t, "vlint", 3, err)
	theirs := normalize(t, dir, raw)
	ours := vxlintTyped(t, dir, "errstring,noskipenv", "-no-cache")
	if !slices.Equal(ours, theirs) {
		t.Fatalf("parity broken: ours=%d vlint=%d\nonly ours: %v\nonly vlint: %v", len(ours), len(theirs), minus(ours, theirs), minus(theirs, ours))
	}
	if exit != 0 && len(theirs) == 0 {
		t.Fatalf("vlint exited %d without a finding", exit)
	}
	t.Logf("vlint parity (errstring, noskipenv): vxlint=%d vlint=%d, identical", len(ours), len(theirs))
}

func saChecks() []string {
	return slices.DeleteFunc(slices.Clone(full.Members["staticcheck"]), func(n string) bool { return !strings.HasPrefix(n, "SA") })
}
