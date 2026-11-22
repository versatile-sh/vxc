//go:build parity

package paritytest

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/rules/doccomment"
	"github.com/versatile-sh/vxc/lint/service"
)

const reviveConfig = `ignoreGeneratedHeader = false
severity = "warning"
confidence = 0.0
errorCode = 1
warningCode = 1

[rule.exported]
arguments = ["disableChecksOnConstants", "disableChecksOnVariables", "disableStutteringCheck"]
`

const golangciReviveConfig = `version: "2"
run:
  timeout: 30m
linters:
  default: none
  enable: [revive]
  settings:
    revive:
      rules:
        - name: exported
          arguments: [disableChecksOnConstants, disableChecksOnVariables, disableStutteringCheck]
  exclusions:
    generated: strict
issues:
  max-issues-per-linter: 0
  max-same-issues: 0
`

var (
	reviveMissing = regexp.MustCompile(`^(\S+\.go):(\d+):\d+: (?:exported: )?exported (function|method|type) (\S+) should have comment or be unexported$`)
	vxlintMissing = regexp.MustCompile(`^exported (\S+) has no doc comment$`)
	reviveExempt  = map[string]bool{"Error": true, "Read": true, "ServeHTTP": true, "String": true, "Write": true, "Unwrap": true, "Len": true, "Less": true, "Swap": true}
)

type missingDoc struct {
	file string
	line int
	name string
}

type declInfo struct {
	kind       string
	main       bool
	gen        bool
	deprecated bool
}

func TestDocCommentMatchesRevive(t *testing.T) {
	dir := corpusDir(t)
	cfg := filepath.Join(t.TempDir(), "revive.toml")
	if err := os.WriteFile(cfg, []byte(reviveConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"-config", cfg, "-exclude", "vendor/..."}
	for _, m := range nestedModules(t, dir) {
		args = append(args, "-exclude", m+"/...")
	}
	cmd := exec.CommandContext(t.Context(), "revive", append(args, "./...")...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	exit := exitCode(t, "revive", 1, cmd.Run())
	failOnErrors(t, "revive", stderr.Bytes())
	docParity(t, dir, "revive", exit, reviveLines(t, dir, stdout.Bytes()))
}

func TestDocCommentMatchesGolangciRevive(t *testing.T) {
	dir := corpusDir(t)
	cfg := filepath.Join(t.TempDir(), "golangci.yml")
	if err := os.WriteFile(cfg, []byte(golangciReviveConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "golangci-lint", "run", "-c", cfg, "--allow-parallel-runners", "--max-issues-per-linter=0", "--max-same-issues=0",
		"--output.text.path", "stdout", "--output.text.print-issued-lines=false", "--output.text.colors=false", "--path-mode", "abs", "./...")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	exit := exitCode(t, "golangci-lint", 1, cmd.Run())
	failOnErrors(t, "golangci-lint", stderr.Bytes())
	lines := golangciFindings(t, dir, "revive", stdout.Bytes())
	docParity(t, dir, "golangci-lint revive", exit, reviveLines(t, dir, []byte(strings.Join(lines, "\n"))))
}

func reviveLines(t *testing.T, dir string, raw []byte) []missingDoc {
	t.Helper()
	var out []missingDoc
	for _, line := range strings.Split(string(raw), "\n") {
		m := reviveMissing.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[2])
		if err != nil {
			t.Fatal(err)
		}
		name := m[4]
		if i := strings.LastIndexByte(name, '.'); i >= 0 {
			name = name[i+1:]
		}
		file, _, _ := strings.Cut(relLine(t, dir, m[1]+":"), ":")
		out = append(out, missingDoc{file: file, line: n, name: name})
	}
	return out
}

func docParity(t *testing.T, dir, tool string, exit int, theirs []missingDoc) {
	t.Helper()
	files, err := golang.Files(dir)
	if err != nil {
		t.Fatal(err)
	}
	mod, err := golang.ModulePath(dir)
	if err != nil {
		t.Fatal(err)
	}
	res := service.Lint(files, service.Options{Rules: []port.SyntaxRule{doccomment.Rule{}}, Load: golang.Load, Module: golang.Module{Root: dir, Path: mod}})
	if len(res.Errors) > 0 {
		t.Fatalf("vxlint failed to load %d files, first: %v", len(res.Errors), res.Errors[0])
	}
	var ours []missingDoc
	for _, f := range res.Findings {
		m := vxlintMissing.FindStringSubmatch(f.Message)
		if m == nil {
			continue
		}
		file, _, _ := strings.Cut(relLine(t, dir, f.Pos.Filename+":"), ":")
		ours = append(ours, missingDoc{file: file, line: f.Pos.Line, name: m[1]})
	}
	linted := map[string]bool{}
	for _, f := range files {
		if _, ok, err := golang.Load(f); err == nil && ok {
			r, err := filepath.Rel(dir, f)
			if err != nil {
				t.Fatal(err)
			}
			linted[r] = true
		}
	}
	idx := map[string]map[string]declInfo{}
	a, droppedA := commonSubset(t, dir, ours, linted, idx)
	b, droppedB := commonSubset(t, dir, theirs, linted, idx)
	if len(a) == 0 && len(b) == 0 && exit != 0 && len(theirs) == 0 {
		t.Fatalf("%s exited %d without a finding vxlint could compare", tool, exit)
	}
	if !slices.Equal(a, b) {
		t.Fatalf("parity broken: ours=%d %s=%d\nonly ours: %v\nonly %s: %v", len(a), tool, len(b), minus(a, b), tool, minus(b, a))
	}
	t.Logf("doc-comment missing-doc subset parity: vxlint=%d (of %d, dropped %v) %s=%d (of %d, dropped %v), identical", len(a), len(ours), droppedA, tool, len(b), len(theirs), droppedB)
}

func commonSubset(t *testing.T, dir string, in []missingDoc, linted map[string]bool, idx map[string]map[string]declInfo) ([]string, map[string]int) {
	t.Helper()
	var out []string
	dropped := map[string]int{}
	for _, d := range in {
		if !linted[d.file] {
			dropped["not-built"]++
			continue
		}
		decls, ok := idx[d.file]
		if !ok {
			decls = declIndex(t, filepath.Join(dir, d.file))
			idx[d.file] = decls
		}
		info, ok := decls[fmt.Sprintf("%d:%s", d.line, d.name)]
		if reason := dropReason(ok, info, d.name); reason != "" {
			dropped[reason]++
			continue
		}
		out = append(out, fmt.Sprintf("%s:%d: %s", d.file, d.line, d.name))
	}
	slices.Sort(out)
	return out, dropped
}

func dropReason(found bool, info declInfo, name string) string {
	switch {
	case !found:
		return ""
	case info.gen:
		return "generated"
	case info.main:
		return "package-main"
	case info.deprecated:
		return "deprecated-doc"
	case info.kind == "value":
		return "var-const"
	case info.kind == "method" && reviveExempt[name]:
		return "exempt-method"
	}
	return ""
}

func declIndex(t *testing.T, path string) map[string]declInfo {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	base := declInfo{main: f.Name.Name == "main", gen: ast.IsGenerated(f)}
	out := map[string]declInfo{}
	add := func(id *ast.Ident, kind string, doc *ast.CommentGroup) {
		info := base
		info.kind = kind
		info.deprecated = deprecatedOnly(doc)
		out[fmt.Sprintf("%d:%s", fset.Position(id.Pos()).Line, id.Name)] = info
	}
	for _, d := range f.Decls {
		switch x := d.(type) {
		case *ast.FuncDecl:
			kind := "function"
			if x.Recv != nil && len(x.Recv.List) > 0 {
				kind = "method"
			}
			add(x.Name, kind, x.Doc)
		case *ast.GenDecl:
			for _, s := range x.Specs {
				switch sp := s.(type) {
				case *ast.TypeSpec:
					doc := sp.Doc
					if doc == nil {
						doc = x.Doc
					}
					add(sp.Name, "type", doc)
				case *ast.ValueSpec:
					for _, n := range sp.Names {
						add(n, "value", sp.Doc)
					}
				}
			}
		}
	}
	return out
}

func deprecatedOnly(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, line := range strings.Split(doc.Text(), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return strings.HasPrefix(line, "Deprecated: ")
		}
	}
	return false
}

func nestedModules(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != dir && (d.Name() == "vendor" || d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_")) {
			return filepath.SkipDir
		}
		if !d.IsDir() && d.Name() == "go.mod" && filepath.Dir(p) != dir {
			r, err := filepath.Rel(dir, filepath.Dir(p))
			if err != nil {
				return err
			}
			out = append(out, r)
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
