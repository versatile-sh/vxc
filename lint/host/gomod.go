package host

import (
	"encoding/json"
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strconv"

	gomodguard "github.com/ryancurrah/gomodguard"
	"github.com/versatile-sh/vxc/lint/typedapi"
	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/analysis"
)

func loose[S any](name string, build func(S) (*analysis.Analyzer, error)) Linter {
	l := checked(name, build)
	l.Configure = func(m map[string]any) (*analysis.Analyzer, error) {
		s, err := typedapi.DecodeLoose[S](name, m)
		if err != nil {
			return nil, err
		}
		a, err := build(s)
		if err != nil {
			return nil, fmt.Errorf("%s settings: %w", name, err)
		}
		return a, nil
	}
	return l
}

func constraint[C any](version string, into **C) error {
	if version == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(strconv.Quote(version)), into); err != nil {
		return fmt.Errorf("invalid constraint: %w", err)
	}
	return nil
}

func guardAnalyzer(name string, idle bool, processor func(*modfile.File) func(string) []gomodguard.Issue) *analysis.Analyzer {
	return modAnalyzer(name, "reports imports of modules golangci-lint's "+name+" blocks", func(pass *analysis.Pass) error {
		if idle || len(pass.Files) == 0 {
			return nil
		}
		_, _, f, err := goMod(pass)
		if f == nil || err != nil {
			return err
		}
		process := processor(f)
		for _, file := range pass.Files {
			tf := pass.Fset.File(file.FileStart)
			for _, i := range process(tf.Name()) {
				pos := file.FileStart
				if i.Position.Filename != "" {
					pos = tf.Pos(i.Position.Offset)
				}
				pass.Report(analysis.Diagnostic{Pos: pos, Message: i.Reason})
			}
		}
		return nil
	})
}

func modAnalyzer(name, doc string, run func(*analysis.Pass) error) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:       name,
		Doc:        doc,
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			return struct{}{}, run(pass)
		},
	}
}

func goMod(pass *analysis.Pass) (string, []byte, *modfile.File, error) {
	tried := map[string]bool{}
	for _, file := range pass.Files {
		for dir := filepath.Dir(pass.Fset.File(file.FileStart).Name()); !tried[dir]; dir = filepath.Dir(dir) {
			tried[dir] = true
			name := filepath.Join(dir, "go.mod")
			src, err := os.ReadFile(name)
			if err != nil {
				continue
			}
			f, err := modfile.Parse("go.mod", src, nil)
			if err != nil {
				return "", nil, nil, fmt.Errorf("parse %s: %w", name, err)
			}
			absolute(f, dir)
			return name, src, f, nil
		}
	}
	return "", nil, nil, nil
}

func absolute(f *modfile.File, dir string) {
	for _, r := range f.Replace {
		if r.New.Version == "" && r.New.Path != "" && !filepath.IsAbs(r.New.Path) {
			r.New.Path = filepath.Join(dir, r.New.Path)
		}
	}
}

func modTokenFile(fset *token.FileSet, name string, src []byte, last int) *token.File {
	tf := fset.AddFile(name, -1, len(src))
	lines := []int{0}
	for i, c := range src {
		if len(lines) >= last {
			break
		}
		if c == '\n' && i+1 < len(src) {
			lines = append(lines, i+1)
		}
	}
	tf.SetLines(lines)
	return tf
}
