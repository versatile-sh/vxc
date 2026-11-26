package service_test

import (
	"bytes"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/nolint"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/rules/clockseam"
	"github.com/versatile-sh/vxc/lint/rules/hotfmt"
	"github.com/versatile-sh/vxc/lint/rules/layout"
	"github.com/versatile-sh/vxc/lint/service"
)

func goFiles(tb testing.TB, roots ...string) []string {
	tb.Helper()
	var files []string
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(path, ".go") {
				files = append(files, path)
			}
			return err
		})
		if err != nil {
			tb.Fatal(err)
		}
	}
	return files
}

func thisModule() golang.Module {
	root, _ := filepath.Abs("..")
	return golang.Module{Root: root, Path: "github.com/versatile-sh/vxc"}
}

func layoutModule() golang.Module {
	root, _ := filepath.Abs("testdata/layout")
	return golang.Module{Root: root, Path: "example.com/m"}
}

func lint(files []string, rules []port.SyntaxRule, shallow bool) service.Result {
	return lintIn(thisModule(), files, rules, shallow)
}

func lintIn(m golang.Module, files []string, rules []port.SyntaxRule, shallow bool) service.Result {
	return service.Lint(files, service.Options{Rules: rules, Load: golang.Load, Shallow: shallow, Module: m})
}

func sameFindings(t *testing.T, name string, files []string, rules []port.SyntaxRule) service.Result {
	t.Helper()
	return sameFindingsIn(t, thisModule(), name, files, rules)
}

func sameFindingsIn(t *testing.T, m golang.Module, name string, files []string, rules []port.SyntaxRule) service.Result {
	t.Helper()
	full, shallow := lintIn(m, files, rules, false), lintIn(m, files, rules, true)
	if !slices.Equal(full.Findings, shallow.Findings) {
		t.Errorf("%s: %d findings with go/parser, %d with the shallow pass", name, len(full.Findings), len(shallow.Findings))
		for _, f := range full.Findings {
			if !slices.Contains(shallow.Findings, f) {
				t.Errorf("%s: only go/parser reports %v", name, f)
			}
		}
		for _, f := range shallow.Findings {
			if !slices.Contains(full.Findings, f) {
				t.Errorf("%s: only the shallow pass reports %v", name, f)
			}
		}
	}
	if len(full.Errors) != len(shallow.Errors) {
		t.Errorf("%s: %d errors with go/parser, %d with the shallow pass", name, len(full.Errors), len(shallow.Errors))
	}
	return shallow
}

func TestShallowPassFindsWhatGoParserFinds(t *testing.T) {
	files := goFiles(t, "testdata/shallow", "../golang/shallow/testdata", "../rules", "../service", "../app", "../golang", "../../kit/port")
	if len(files) < 60 {
		t.Fatalf("only %d files", len(files))
	}
	all := rules.DefaultRun()
	for _, rule := range all {
		res := sameFindings(t, rule.Name(), files, []port.SyntaxRule{rule})
		if rule.Name() == layout.Name {
			res = sameFindingsIn(t, layoutModule(), rule.Name(), goFiles(t, "testdata/layout"), []port.SyntaxRule{rule})
		}
		if len(res.Findings) == 0 {
			t.Errorf("%s: no finding in the corpus, the comparison proves nothing", rule.Name())
		}
		if res.Shallow == 0 {
			t.Errorf("%s: no file took the shallow path", rule.Name())
		}
	}
	res := sameFindings(t, "all rules", files, all)
	if res.Shallow == 0 || res.Shallow == res.Files {
		t.Errorf("shallow files = %d of %d, want some of each path", res.Shallow, res.Files)
	}
}

func TestParseAllBodiesFindsWhatGoParserFinds(t *testing.T) {
	files := goFiles(t, "testdata/shallow", "../golang/shallow/testdata", "../rules", "../service", "../app", "../golang", "../../kit/port")
	base := rules.DefaultRun()
	for _, set := range append([][]port.SyntaxRule{base}, slices.Collect(slices.Chunk(base, 1))...) {
		name := set[0].Name()
		if len(set) > 1 {
			name = "all rules"
		}
		oracle := lint(files, set, false)
		all := service.Lint(files, service.Options{Rules: set, Load: golang.Load, Shallow: true, ParseAllBodies: true, Module: thisModule()})
		if !slices.Equal(oracle.Findings, all.Findings) || len(oracle.Errors) != len(all.Errors) {
			t.Errorf("%s: go/parser gives %d findings and %d errors, ParseAllBodies %d and %d", name, len(oracle.Findings), len(oracle.Errors), len(all.Findings), len(all.Errors))
		}
		if all.Shallow != 0 {
			t.Errorf("%s: %d files skipped their bodies under ParseAllBodies", name, all.Shallow)
		}
		if len(set) > 1 && len(oracle.Findings) == 0 {
			t.Errorf("%s: no finding in the corpus, the comparison proves nothing", name)
		}
	}
}

func TestEveryPairOfRulesGivesTheSameFindings(t *testing.T) {
	files := goFiles(t, "testdata/shallow")
	all := rules.DefaultRun()
	for i, a := range all {
		for _, b := range all[i+1:] {
			sameFindings(t, a.Name()+"+"+b.Name(), files, []port.SyntaxRule{a, b})
		}
	}
}

type opaque struct{ port.SyntaxRule }

func TestARuleThatHidesItsNeedsGetsAFullTree(t *testing.T) {
	files := goFiles(t, "testdata/shallow")
	res := lint(files, []port.SyntaxRule{opaque{clockseam.Rule{}}}, true)
	if res.Shallow != 0 {
		t.Fatalf("%d files took the shallow path with a rule that does not declare its needs", res.Shallow)
	}
	if want := lint(files, []port.SyntaxRule{clockseam.Rule{}}, false); !slices.Equal(want.Findings, res.Findings) {
		t.Fatal("findings differ")
	}
}

func TestShallowPathSkipsBodiesNoRuleReads(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	files := []string{
		write("a.go", "package p\n\nfunc F() {}\n"),
		write("b.go", "package p\n\nimport \"time\"\n\nfunc F() { _ = time.Now() }\n"),
		write("c.go", "package p\n\nimport \"time\"\n\nfunc F() { _ = time.Second }\n"),
	}
	res := service.Lint(files, service.Options{Rules: []port.SyntaxRule{clockseam.Rule{}}, Load: golang.Load, Shallow: true})
	if res.Shallow != 2 || len(res.Findings) != 1 {
		t.Fatalf("shallow = %d, findings = %d, want 2 and 1", res.Shallow, len(res.Findings))
	}
}

func nolintFilter(f port.File, fset *token.FileSet, found []port.Finding) []port.Finding {
	if f.AST == nil {
		return found
	}
	return nolint.Parse(fset, f.AST).Suppress(found)
}

func mentionsNolint(src []byte) bool { return bytes.Contains(src, []byte("nolint")) }

func TestAFilterThatReadsBodiesGetsThemWhereItAsks(t *testing.T) {
	files := goFiles(t, "testdata/shallow")
	opts := func(shallow bool, bodies func([]byte) bool) service.Options {
		return service.Options{Rules: rules.DefaultRun(), Load: golang.Load, Shallow: shallow, Filter: nolintFilter, FilterBodies: bodies, Module: thisModule()}
	}
	full := service.Lint(files, opts(false, nil))
	got := service.Lint(files, opts(true, mentionsNolint))
	if !slices.Equal(full.Findings, got.Findings) {
		t.Fatalf("%d findings with go/parser, %d with the shallow pass", len(full.Findings), len(got.Findings))
	}
	if got.Shallow == 0 || got.Shallow == got.Files {
		t.Fatalf("shallow files = %d of %d, want some of each path", got.Shallow, got.Files)
	}
	if blind := service.Lint(files, opts(true, nil)); blind.Shallow != 0 || !slices.Equal(full.Findings, blind.Findings) {
		t.Fatalf("a filter that does not say what it reads must get full trees, shallow files = %d", blind.Shallow)
	}
}

func TestShallowPathReportsASyntaxErrorInsideAnUnreadBody(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.go")
	if err := os.WriteFile(p, []byte("package p\n\nfunc F() {\n\tx := \n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res := service.Lint([]string{p}, service.Options{Rules: []port.SyntaxRule{clockseam.Rule{}}, Load: golang.Load, Shallow: true})
	if len(res.Errors) != 1 {
		t.Fatalf("errors = %d, want 1", len(res.Errors))
	}
}

func BenchmarkStorePass(b *testing.B) {
	files := goFiles(b, "..", "../../kit", "../../parser")
	opts := service.Options{Rules: rules.DefaultRun(), Load: golang.Load, Shallow: true, Module: thisModule(), Workers: 1}
	for b.Loop() {
		service.Lint(files, opts)
	}
}

func TestTimingsNameEveryRuleAndKeepTheFindings(t *testing.T) {
	files := goFiles(t, "../rules", "../golang/shallow/testdata")
	var now time.Time
	clock := func() time.Time {
		now = now.Add(time.Microsecond)
		return now
	}
	opts := service.Options{Rules: rules.Default(), Load: golang.Load, Shallow: true, Module: thisModule(), Workers: 1}
	plain := service.Lint(files, opts)
	opts.Clock = clock
	timed := service.Lint(files, opts)
	if !slices.Equal(plain.Findings, timed.Findings) || len(plain.Timings) != 0 {
		t.Fatalf("timings changed the findings or ran without a clock: %d against %d, %d timings", len(plain.Findings), len(timed.Findings), len(plain.Timings))
	}
	var names []string
	phases := map[string]bool{}
	for _, tm := range timed.Timings {
		if tm.Calls == 0 || tm.Time <= 0 {
			t.Errorf("%s %s: calls=%d time=%s", tm.Kind, tm.Name, tm.Calls, tm.Time)
		}
		switch tm.Kind {
		case service.TimedRule:
			names = append(names, tm.Name)
		case service.TimedPhase:
			phases[tm.Name] = true
		}
	}
	if !phases["load"] || !phases["parse"] {
		t.Errorf("phases %v, want load and parse", phases)
	}
	slices.Sort(names)
	want := rules.Names()
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Fatalf("timed %v, want %v", names, want)
	}
}

func TestAFileLintedAfterAnotherOnTheSameWorkerKeepsItsFindings(t *testing.T) {
	files := goFiles(t, "testdata/shallow")
	opts := service.Options{Rules: rules.DefaultRun(), Load: golang.Load, Shallow: true, Module: thisModule(), Workers: 1}
	var alone []port.Finding
	for _, f := range files {
		alone = append(alone, service.Lint([]string{f}, opts).Findings...)
	}
	port.SortFindings(alone)
	together := service.Lint(files, opts).Findings
	if len(alone) == 0 || !slices.Equal(alone, together) {
		t.Fatalf("%d findings linting each file alone, %d linting them on one worker: a node id or list outlived its file", len(alone), len(together))
	}
}

func TestLineDirectivesMoveFindingsAlikeOnTheStoreAndGoParserPaths(t *testing.T) {
	dir := t.TempDir()
	src := "package p\n\n//line moved.go:100\nfunc Exported() {}\n\n/*line other.go:7:3*/ func Second() {}\n\nfunc Plain() {}\n"
	plain := "package p\n\nfunc Plain() {}\n"
	var files []string
	for name, body := range map[string]string{"a.go": src, "b.go": plain} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, p)
	}
	slices.Sort(files)
	for _, physical := range []bool{false, true} {
		base := service.Options{Rules: rules.DefaultRun(), Load: golang.Load, Workers: 1, Physical: physical}
		viaStore, viaParser := base, base
		viaStore.Shallow = true
		got, want := service.Lint(files, viaStore), service.Lint(files, viaParser)
		if len(got.Findings) < 3 || !slices.Equal(got.Findings, want.Findings) {
			t.Fatalf("physical=%v: store path %v, go/parser path %v", physical, got.Findings, want.Findings)
		}
		moved := false
		for _, f := range got.Findings {
			moved = moved || strings.HasSuffix(f.Pos.Filename, "moved.go") || strings.HasSuffix(f.Pos.Filename, "other.go")
		}
		if moved == physical {
			t.Fatalf("physical=%v: findings %v", physical, got.Findings)
		}
	}
}

func TestBodiesWithoutACandidateAreOnlyValidated(t *testing.T) {
	src := "package p\n\nimport (\n\t\"fmt\"\n\t\"time\"\n)\n\nvar top = time.Now()\n\nfunc A() { fmt.Sprint(1) }\n\nfunc B() time.Time {\n\tif true {\n\t\treturn time.Now()\n\t}\n\treturn time.Time{}\n}\n\nfunc C() { go func() { _ = time.Now() }() }\n\nfunc D() int { x := 1; return x }\n"
	p := filepath.Join(t.TempDir(), "f.go")
	if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	opts := func(shallow bool) service.Options {
		return service.Options{Rules: rules.DefaultRun(), Load: golang.Load, Shallow: shallow, Module: thisModule()}
	}
	full, got := service.Lint([]string{p}, opts(false)), service.Lint([]string{p}, opts(true))
	if len(full.Findings) < 3 || !slices.Equal(full.Findings, got.Findings) {
		t.Fatalf("go/parser %v, shallow %v", full.Findings, got.Findings)
	}
	broken := filepath.Join(t.TempDir(), "g.go")
	if err := os.WriteFile(broken, []byte(strings.Replace(src, "return x }", "return x +}", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if res := service.Lint([]string{broken}, opts(true)); len(res.Errors) != 1 {
		t.Fatalf("errors = %v, want the syntax error of a body no rule reads", res.Errors)
	}
}

func TestTimingsCountANodeRuleOnTheSecondPassWhenTheFileLacksItsKinds(t *testing.T) {
	p := filepath.Join(t.TempDir(), "p.go")
	if err := os.WriteFile(p, []byte("package p\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n\nfunc F() (n int) { return 1 }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var now time.Time
	clock := func() time.Time {
		now = now.Add(time.Microsecond)
		return now
	}
	res := service.Lint([]string{p}, service.Options{Rules: []port.SyntaxRule{hotfmt.Rule{}}, Load: golang.Load, Shallow: true, Module: thisModule(), Workers: 1, Clock: clock})
	for _, tm := range res.Timings {
		if tm.Kind == service.TimedRule && tm.Name == hotfmt.Name && tm.Calls != 2 {
			t.Errorf("%s timed %d calls, want 2: one per pass over the file", tm.Name, tm.Calls)
		}
	}
}
