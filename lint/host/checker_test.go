package host_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/versatile-sh/vxc/lint/host"
)

type fileLine struct {
	file string
	line int
}

var wantComment = regexp.MustCompile(`// want (.*)$`)

func analyzeTestdata(t *testing.T, a *analysis.Analyzer, pkg string) ([]*packages.Package, map[fileLine][]string) {
	t.Helper()
	dir := analysistest.TestData()
	cfg := &packages.Config{
		Mode: packages.LoadAllSyntax, Dir: filepath.Join(dir, "src", pkg), Tests: true,
		Env: append(os.Environ(), "GOPATH="+dir, "GO111MODULE=off", "GOPROXY=off"),
	}
	pkgs, err := packages.Load(cfg, pkg)
	if err != nil {
		t.Fatal(err)
	}
	g, err := checker.Analyze([]*analysis.Analyzer{a}, pkgs, &checker.Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[fileLine][]string{}
	for _, act := range g.Roots {
		if act.Err != nil {
			t.Fatal(act.Err)
		}
		for _, d := range act.Diagnostics {
			p := act.Package.Fset.Position(d.Pos)
			got[fileLine{p.Filename, p.Line}] = append(got[fileLine{p.Filename, p.Line}], d.Message)
		}
	}
	return pkgs, got
}

func runWithoutSanityCheck(t *testing.T, a *analysis.Analyzer, pkg string) {
	t.Helper()
	pkgs, got := analyzeTestdata(t, a, pkg)
	for _, p := range pkgs {
		for _, f := range p.CompiledGoFiles {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for n, line := range strings.Split(string(src), "\n") {
				m := wantComment.FindStringSubmatch(line)
				if m == nil {
					continue
				}
				want, err := strconv.Unquote(m[1])
				if err != nil {
					t.Fatal(err)
				}
				k := fileLine{f, n + 1}
				j := slices.IndexFunc(got[k], regexp.MustCompile(want).MatchString)
				if j < 0 {
					t.Errorf("%s:%d: no diagnostic matching %q", f, n+1, want)
					continue
				}
				got[k] = slices.Delete(got[k], j, j+1)
			}
		}
	}
	for k, msgs := range got {
		for _, msg := range msgs {
			t.Errorf("%s:%d: unexpected diagnostic %q", k.file, k.line, msg)
		}
	}
}

func diagnosticsOf(t *testing.T, a *analysis.Analyzer, pkg string) []string {
	t.Helper()
	_, got := analyzeTestdata(t, a, pkg)
	var out []string
	for k, msgs := range got {
		for _, m := range msgs {
			out = append(out, fmt.Sprintf("%s:%d: %s", filepath.Base(k.file), k.line, m))
		}
	}
	slices.Sort(out)
	return out
}

// TestDumpDiagnostics prints the findings of each linter<TAB>package<TAB>settings line of the file VXC_HOST_DUMP names,
// as file:line:col: message, to compare with golangci-lint; without the variable it does nothing.
func TestDumpDiagnostics(t *testing.T) {
	cases := os.Getenv("VXC_HOST_DUMP")
	if cases == "" {
		return
	}
	raw, err := os.ReadFile(cases)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(line, "\t")
		var settings map[string]any
		if err := json.Unmarshal([]byte(f[2]), &settings); err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == f[0] })
		a := host.Linters[i].Analyzer
		if host.Linters[i].Configure != nil {
			if a, err = host.Linters[i].Configure(settings); err != nil {
				t.Fatal(err)
			}
		}
		pkgs, err := packages.Load(&packages.Config{
			Mode: packages.LoadAllSyntax, Dir: filepath.Join(analysistest.TestData(), "src", f[1]), Tests: true,
			Env: append(os.Environ(), "GOPATH="+analysistest.TestData(), "GO111MODULE=off", "GOPROXY=off"),
		}, f[1]+"/...")
		if err != nil {
			t.Fatal(err)
		}
		g, err := checker.Analyze([]*analysis.Analyzer{a}, pkgs, &checker.Options{})
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		var out []string
		for _, act := range g.Roots {
			for _, d := range act.Diagnostics {
				p := act.Package.Fset.Position(d.Pos)
				rel, _ := filepath.Rel(filepath.Join(analysistest.TestData(), "src", f[1]), p.Filename)
				s := fmt.Sprintf("%s %s %s:%d:%d: %s", f[0], f[1], rel, p.Line, p.Column, d.Message)
				if !seen[s] {
					seen[s] = true
					out = append(out, s)
				}
			}
		}
		slices.Sort(out)
		fmt.Println(strings.Join(out, "\n"))
	}
}
