package unused

import (
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/expect"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

type expectation uint8

const (
	shouldBeUsed = iota
	shouldBeUnused
	shouldBeQuiet
)

func (exp expectation) String() string {
	switch exp {
	case shouldBeUsed:
		return "used"
	case shouldBeUnused:
		return "unused"
	case shouldBeQuiet:
		return "quiet"
	default:
		panic("unreachable")
	}
}

type key struct {
	ident string
	file  string
	line  int
}

type object struct {
	shortName string
	position  token.Position
}

type result struct {
	used, unused, quiet []object
}

var resultAnalyzer = &analysis.Analyzer{
	Name:       "U1000",
	Doc:        "Unused code",
	ResultType: reflect.TypeFor[result](),
	Run: func(pass *analysis.Pass) (any, error) {
		g := analyse(pass, optionsOf(typedapi.UnusedSettings{}))
		states := g.colorAndQuieten()
		var res result
		for _, n := range g.nodes[1:] {
			o := object{n.obj.Name(), pass.Fset.PositionFor(n.obj.Pos(), false)}
			switch state := states[n.id]; {
			case state.seen():
				res.used = append(res.used, o)
			case state.quiet():
				res.quiet = append(res.quiet, o)
			default:
				res.unused = append(res.unused, o)
			}
		}
		return res, nil
	},
}

func relativePath(s string, root string) string {
	s, err := filepath.Rel(root, s)
	if err != nil {
		panic(err)
	}
	return s
}

func checkResult(t *testing.T, root string, res *analysistest.Result) {
	t.Helper()
	want := map[key]expectation{}
	files := map[string]struct{}{}

	isTest := false
	for _, f := range res.Pass.Files {
		filename := res.Pass.Fset.Position(f.Pos()).Filename
		if strings.HasSuffix(filename, "_test.go") {
			isTest = true
			break
		}
	}
	for _, f := range res.Pass.Files {
		filename := res.Pass.Fset.Position(f.Pos()).Filename
		if !strings.HasSuffix(filename, ".go") {
			continue
		}
		files[filename] = struct{}{}
		notes, err := expect.ExtractGo(res.Pass.Fset, f)
		if err != nil {
			t.Fatal(err)
		}
		for _, note := range notes {
			posn := res.Pass.Fset.PositionFor(note.Pos, false)
			switch note.Name {
			case "quiet":
				if len(note.Args) != 1 {
					t.Fatalf("malformed directive at %s", posn)
				}
				if !isTest {
					want[key{note.Args[0].(string), posn.Filename, posn.Line}] = expectation(shouldBeQuiet)
				}
			case "quiet_test":
				if len(note.Args) != 1 {
					t.Fatalf("malformed directive at %s", posn)
				}
				if isTest {
					want[key{note.Args[0].(string), posn.Filename, posn.Line}] = expectation(shouldBeQuiet)
				}
			case "used":
				if len(note.Args) != 2 {
					t.Fatalf("malformed directive at %s", posn)
				}
				if !isTest {
					var e expectation
					if note.Args[1].(bool) {
						e = shouldBeUsed
					} else {
						e = shouldBeUnused
					}
					want[key{note.Args[0].(string), posn.Filename, posn.Line}] = e
				}
			case "used_test":
				if len(note.Args) != 2 {
					t.Fatalf("malformed directive at %s", posn)
				}
				if isTest {
					var e expectation
					if note.Args[1].(bool) {
						e = shouldBeUsed
					} else {
						e = shouldBeUnused
					}
					want[key{note.Args[0].(string), posn.Filename, posn.Line}] = e
				}
			}
		}
	}

	checkObjs := func(objs []object, state expectation) {
		for _, obj := range objs {
			posn := obj.position
			if _, ok := files[posn.Filename]; !ok {
				continue
			}
			k := key{obj.shortName, posn.Filename, posn.Line}
			exp, ok := want[k]
			if !ok {
				t.Errorf("object at %s:%d (%s) shouldn't exist but is %s (tests = %t)", relativePath(posn.Filename, root), posn.Line, obj.shortName, state, isTest)
				continue
			}
			delete(want, k)
			if state != exp {
				t.Errorf("object at %s:%d (%s) should be %s but is %s (tests = %t)", relativePath(posn.Filename, root), posn.Line, obj.shortName, exp, state, isTest)
			}
		}
	}
	ures := res.Result.(result)
	checkObjs(ures.used, shouldBeUsed)
	checkObjs(ures.unused, shouldBeUnused)
	checkObjs(ures.quiet, shouldBeQuiet)

	for key, e := range want {
		t.Errorf("object at %s:%d should be %s but wasn't seen", relativePath(key.file, root), key.line, e)
	}
}

func gopath(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "src", "example.com"), os.DirFS(filepath.Join("..", "testdata", "upstream", "unused", "go1.26"))); err != nil {
		t.Fatal(err)
	}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".go.unsimplified") {
			return err
		}
		return os.Rename(path, strings.TrimSuffix(path, ".unsimplified"))
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestAll(t *testing.T) {
	root := gopath(t)
	dirs, err := filepath.Glob(filepath.Join(root, "src", "example.com", "*"))
	if err != nil {
		t.Fatal(err)
	}
	for i, dir := range dirs {
		dirs[i] = filepath.Join("example.com", filepath.Base(dir))
	}
	results := analysistest.Run(t, root, resultAnalyzer, dirs...)
	for _, res := range results {
		checkResult(t, root, res)
	}
}

func TestSettingsReachTheOptions(t *testing.T) {
	off, on := false, true
	cases := []struct {
		settings typedapi.UnusedSettings
		want     options
	}{
		{typedapi.UnusedSettings{}, options{FieldWritesAreUses: true, ExportedIsUsed: true, ExportedFieldsAreUsed: true, ParametersAreUsed: true, LocalVariablesAreUsed: true, GeneratedIsUsed: true}},
		{typedapi.UnusedSettings{FieldWritesAreUses: &off, PostStatementsAreReads: true, ExportedFieldsAreUsed: &off, ParametersAreUsed: &off, LocalVariablesAreUsed: &off, GeneratedIsUsed: &off}, options{PostStatementsAreReads: true, ExportedIsUsed: true}},
		{typedapi.UnusedSettings{FieldWritesAreUses: &on, GeneratedIsUsed: &on}, options{FieldWritesAreUses: true, ExportedIsUsed: true, ExportedFieldsAreUsed: true, ParametersAreUsed: true, LocalVariablesAreUsed: true, GeneratedIsUsed: true}},
	}
	for _, c := range cases {
		if got := optionsOf(c.settings); got != c.want {
			t.Errorf("%+v: options %+v, want %+v", c.settings, got, c.want)
		}
	}
	if _, err := Configure(map[string]any{"exported-is-used": true}); err == nil {
		t.Error("a key golangci-lint 2 no longer reads was accepted")
	}
}
