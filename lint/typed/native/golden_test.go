package native_test

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/lint/typed"
)

type edit struct {
	start, end int
	text       string
}

func applyEdits(src []byte, edits []edit) string {
	sorted := slices.Clone(edits)
	slices.SortStableFunc(sorted, func(a, b edit) int {
		if a.start != b.start {
			return a.start - b.start
		}
		return a.end - b.end
	})
	var out strings.Builder
	at := 0
	for _, e := range sorted {
		out.Write(src[at:e.start])
		out.WriteString(e.text)
		at = e.end
	}
	out.Write(src[at:])
	return out.String()
}

func goldenProblems(pass *analysis.Pass, ds []analysis.Diagnostic, label string, dest func(string) string) []string {
	byFile := map[string]map[string][]edit{}
	for _, d := range ds {
		for _, sf := range d.SuggestedFixes {
			for _, e := range sf.TextEdits {
				if !e.End.IsValid() {
					e.End = e.Pos
				}
				start, end := pass.Fset.PositionFor(e.Pos, false), pass.Fset.PositionFor(e.End, false)
				if byFile[start.Filename] == nil {
					byFile[start.Filename] = map[string][]edit{}
				}
				byFile[start.Filename][sf.Message] = append(byFile[start.Filename][sf.Message], edit{start.Offset, end.Offset, string(e.NewText)})
			}
		}
	}
	var problems []string
	for file, fixes := range byFile {
		src, err := os.ReadFile(file)
		if err != nil {
			problems = append(problems, err.Error())
			continue
		}
		ar, err := txtar.ParseFile(file + ".golden")
		if *update && label == "the hosted" && (err != nil || len(ar.Files) == 0) {
			var all []edit
			for _, es := range fixes {
				all = append(all, es...)
			}
			got, err := format.Source([]byte(applyEdits(src, all)))
			if err != nil {
				problems = append(problems, fmt.Sprintf("%s: the edited source does not format: %v", file, err))
			} else if err := os.WriteFile(dest(file)+".golden", got, 0o644); err != nil {
				problems = append(problems, err.Error())
			}
			continue
		}
		if err != nil {
			if goldens, _ := filepath.Glob(filepath.Join(filepath.Dir(file), "*.golden")); len(goldens) == 0 {
				continue
			}
			problems = append(problems, fmt.Sprintf("%s has fixes and no golden file: %v", file, err))
			continue
		}
		compare := func(label, want string, edits []edit) {
			got, err := format.Source([]byte(applyEdits(src, edits)))
			if err != nil {
				problems = append(problems, fmt.Sprintf("%s: the edited source does not format: %v", label, err))
				return
			}
			if formatted, err := format.Source([]byte(want)); err == nil {
				want = string(formatted)
			}
			if want != string(got) {
				problems = append(problems, fmt.Sprintf("%s: the fixes give\n%s\nbut the golden file holds\n%s", label, got, want))
			}
		}
		if len(ar.Files) == 0 {
			var all []edit
			for _, es := range fixes {
				all = append(all, es...)
			}
			compare(file, string(ar.Comment), all)
			continue
		}
		for msg, es := range fixes {
			i := slices.IndexFunc(ar.Files, func(f txtar.File) bool { return f.Name == msg })
			if i < 0 {
				problems = append(problems, fmt.Sprintf("%s has no section for the fix %q", file+".golden", msg))
				continue
			}
			compare(file+"["+msg+"]", string(bytes.TrimRight(ar.Files[i].Data, "\n"))+"\n", es)
		}
		for _, f := range ar.Files {
			if _, ok := fixes[f.Name]; !ok {
				problems = append(problems, fmt.Sprintf("%s has a section for the fix %q that was not produced", file+".golden", f.Name))
			}
		}
	}
	return problems
}

func goldenAnalyzer(a *analysis.Analyzer, label string, mu *sync.Mutex, problems *[]string, dest func(string) string) typed.Analyzer {
	return typed.Analyzer{Linter: "staticcheck", Analyzer: &analysis.Analyzer{
		Name:     a.Name,
		Doc:      "applies the fixes of " + label + " " + a.Name + " and compares them with the golden files of upstream",
		Requires: a.Requires,
		Run: func(pass *analysis.Pass) (any, error) {
			ds, err := diagnose(pass, a)
			if err != nil {
				return nil, err
			}
			ps := goldenProblems(pass, ds, label, dest)
			mu.Lock()
			*problems = append(*problems, ps...)
			mu.Unlock()
			return nil, nil
		},
	}}
}

func TestFixesOfPortedChecksAreTheGoldenFilesOfUpstream(t *testing.T) {
	t.Parallel()
	checked := map[string]int{}
	var cmu sync.Mutex
	for _, f := range fixtures(t) {
		if f.set != "upstream" || !selected(t, f.check) {
			continue
		}
		var goldens []string
		_ = filepath.WalkDir(f.dir, func(p string, d os.DirEntry, err error) error {
			if err == nil && strings.HasSuffix(p, ".golden") {
				goldens = append(goldens, p)
			}
			return nil
		})
		if len(goldens) == 0 {
			continue
		}
		t.Run(filepath.Join(f.check, f.version), func(t *testing.T) {
			t.Parallel()
			pairs := ported()
			if f.flags != "" {
				pairs = flagsetRuns(t, f.flags)[0].pairs(t)
			}
			for _, p := range pairs {
				if p.want.Name != f.check {
					continue
				}
				for label, a := range map[string]*analysis.Analyzer{"the hosted": p.want, "the port of": p.got} {
					if *update && label == "the port of" {
						continue
					}
					dir := f.module(t)
					var mu sync.Mutex
					var problems []string
					golden := goldenAnalyzer(a, label, &mu, &problems, func(p string) string { return filepath.Join(f.dir, strings.TrimPrefix(p, dir)) })
					if _, err := analyseAllowing(t, dir, typed.GoList{}, []typed.Analyzer{golden}, f.illTypedSample()); err != nil {
						t.Fatal(err)
					}
					for _, pr := range problems {
						t.Errorf("%s %s: %s", label, f.check, strings.ReplaceAll(pr, dir+string(filepath.Separator), ""))
					}
				}
				cmu.Lock()
				checked[f.check] += len(goldens)
				cmu.Unlock()
			}
		})
	}
	t.Cleanup(func() {
		for _, c := range []string{"tagalign", "QF1001", "QF1002", "QF1003", "QF1004", "QF1005", "QF1006", "QF1008", "QF1009", "QF1010", "QF1011", "QF1012", "S1001", "S1002", "S1003", "S1004", "S1010", "S1016", "S1018", "S1021", "S1024", "S1028", "S1033", "S1034", "S1035", "S1037", "S1039", "SA1004", "SA1008", "SA1012", "SA1013", "SA1016", "SA4013", "SA4026", "SA5004", "SA6005", "SA9004", "ST1013", "ST1017", "ST1023"} {
			if checked[c] == 0 && !t.Failed() && selected(t, c) {
				t.Errorf("no golden file of upstream was compared for %s", c)
			}
		}
	})
}
