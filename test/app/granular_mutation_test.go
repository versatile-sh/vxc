package app_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

var mutationModule = map[string]string{
	"lib/lib.go": `package lib

var table = map[string]int{"a": 1}

var ready = false

func init() { ready = true }

func Add(a, b int) int { return a + b }

func Mul(a, b int) int { return Scale(a) * b }

func Scale(a int) int { return a }

func Lookup(k string) int { return table[k] }

func Ready() bool { return ready }

type Shape interface{ Area() int }

type Sq struct{ N int }

func (s Sq) Area() int { return s.N * s.N }

type Rect struct{ W, H int }

func (r Rect) Area() int { return r.W * r.H }

func Total(shapes ...Shape) int {
	sum := 0
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}

func Unused() int { return 7 }
`,
	"lib/lib_test.go": `package lib

import "testing"

func TestAdd(t *testing.T) {
	if Add(1, 2) != 3 {
		t.Fatal("add")
	}
}

func TestMul(t *testing.T) {
	if Mul(2, 3) != 6 {
		t.Fatal("mul")
	}
}

func TestScale(t *testing.T) {
	if Scale(4) != 4 {
		t.Fatal("scale")
	}
}

func TestLookup(t *testing.T) {
	if Lookup("a") != 1 {
		t.Fatal("lookup")
	}
}

func TestReady(t *testing.T) {
	if !Ready() {
		t.Fatal("ready")
	}
}

func TestShape(t *testing.T) {
	if Total(Sq{2}, Rect{2, 3}) != 10 {
		t.Fatal("shape")
	}
}
`,
	"other/other.go":      "package other\n\nfunc One() int { return 1 }\n",
	"other/other_test.go": "package other\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 1 {\n\t\tt.Fatal(\"one\")\n\t}\n}\n",
}

var allLibTests = []string{"TestAdd", "TestLookup", "TestMul", "TestReady", "TestScale", "TestShape"}

type mutation struct {
	name     string
	file     string
	from, to string
	exactly  []string
	whole    bool
}

var mutations = []mutation{
	{name: "function used by one test", file: "lib/lib.go", from: "return a + b", to: "return a + b + 1", exactly: []string{"TestAdd"}},
	{name: "function used by one test through a helper", file: "lib/lib.go", from: "func Mul(a, b int) int { return Scale(a) * b }", to: "func Mul(a, b int) int { return Scale(a) * b * 2 }", exactly: []string{"TestMul"}},
	{name: "helper shared by two tests", file: "lib/lib.go", from: "func Scale(a int) int { return a }", to: "func Scale(a int) int { return a + 1 }", exactly: []string{"TestMul", "TestScale"}},
	{name: "map read by one test", file: "lib/lib.go", from: "return table[k]", to: "return table[k] + 1", exactly: []string{"TestLookup"}},
	{name: "interface method reached through the interface", file: "lib/lib.go", from: "return s.N * s.N", to: "return s.N + s.N + 1", exactly: []string{"TestShape"}},
	{name: "function no test calls", file: "lib/lib.go", from: "return 7", to: "return 8", exactly: []string{}},
	{name: "test body", file: "lib/lib_test.go", from: "Add(1, 2) != 3", to: "Add(1, 2) != 4", exactly: []string{"TestAdd"}},
	{name: "package variable read by one test", file: "lib/lib.go", from: `{"a": 1}`, to: `{"a": 2}`, exactly: []string{"TestLookup"}},
	{name: "init function", file: "lib/lib.go", from: "func init() { ready = true }", to: "func init() { ready = false }", whole: true},
	{name: "variable the init writes", file: "lib/lib.go", from: "var ready = false", to: "var ready = true", whole: true},
}

func failedTests(out string) []string {
	var failed []string
	for _, l := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(l), "--- FAIL: "); ok {
			if name, _, _ := strings.Cut(rest, " "); !strings.Contains(name, "/") {
				failed = append(failed, name)
			}
		}
	}
	slices.Sort(failed)
	return failed
}

func TestTestGranularityNeverMissesAMutationThatGoTestFails(t *testing.T) {
	dir := repo(t)
	write(t, dir, mutationModule)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "mutation module")
	for _, m := range mutations {
		t.Run(m.name, func(t *testing.T) {
			defer git(t, dir, "checkout", "-q", "--", ".")
			src := mutationModule[m.file]
			if !strings.Contains(src, m.from) {
				t.Fatalf("%q not in %s", m.from, m.file)
			}
			write(t, dir, map[string]string{m.file: strings.Replace(src, m.from, m.to, 1)})
			oracle := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-v", "./...")
			oracle.Dir = dir
			want, _ := oracle.CombinedOutput()
			_, got, errOut := run(t, dir, "-since", "HEAD", "-granularity", "test", "-no-cache", "./...", "--", "-v", "-count=1")
			ran, failed, wantFailed := ranTests(got), failedTests(got), failedTests(string(want))
			for _, f := range wantFailed {
				if !slices.Contains(failed, f) {
					t.Errorf("go test fails %s and vxtest does not: oracle %v, vxtest failed %v ran %v\n%s", f, wantFailed, failed, ran, errOut)
				}
			}
			if len(wantFailed) == 0 && m.exactly != nil && len(m.exactly) > 0 {
				t.Errorf("the mutation %q fails no test under go test", m.name)
			}
			libRan := slices.DeleteFunc(slices.Clone(ran), func(n string) bool { return n == "TestOne" })
			switch {
			case m.whole:
				if !slices.Equal(libRan, allLibTests) {
					t.Errorf("an unmapped change must run the whole package: ran %v want %v", libRan, allLibTests)
				}
			case !slices.Equal(libRan, m.exactly):
				if m.exactly == nil || len(libRan) != 0 || len(m.exactly) != 0 {
					t.Errorf("ran %v want %v", libRan, m.exactly)
				}
			}
		})
	}
}
