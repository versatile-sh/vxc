package build

import (
	"slices"
	"strings"
	"testing"
)

func TestTheTestMainCallsSitOnTheLinesGoTestPutsThem(t *testing.T) {
	plain := &testFuncs{tests: []testFunc{{pkg: "_test", name: "TestSlow"}}, importTest: true, needTest: true}
	withMain := &testFuncs{
		tests:      []testFunc{{pkg: "_test", name: "TestSlow"}},
		benchmarks: []testFunc{{pkg: "_test", name: "BenchmarkB"}},
		testMain:   &testFunc{pkg: "_test", name: "TestMain"},
		importTest: true, needTest: true,
	}
	external := &testFuncs{
		tests:       []testFunc{{pkg: "_test", name: "TestIn"}, {pkg: "_xtest", name: "TestSlow"}},
		fuzzTargets: []testFunc{{pkg: "_xtest", name: "FuzzZ"}},
		examples:    []testFunc{{pkg: "_xtest", name: "ExampleF", output: "x\n"}},
		importTest:  true, needTest: true, importXtest: true, needXtest: true,
	}
	cases := []struct {
		name  string
		funcs *testFuncs
		cover *Cover
		call  string
		line  int
		total int
	}{
		{"plain", plain, nil, "\tos.Exit(m.Run())", 46, 50},
		{"TestMain", withMain, nil, "\t_test.TestMain(m)", 50, 55},
		{"external test, example and fuzz target", external, nil, "\tos.Exit(m.Run())", 54, 58},
		{"plain with coverage", plain, &Cover{Mode: "set"}, "\tos.Exit(m.Run())", 56, 60},
		{"TestMain with coverage", withMain, &Cover{Mode: "set"}, "\t_test.TestMain(m)", 60, 65},
	}
	for _, c := range cases {
		lines := strings.Split(string(testmain(c.funcs, "example.com/m/p", "example.com/m", c.cover)), "\n")
		if got := slices.Index(lines, c.call) + 1; got != c.line {
			t.Errorf("%s: %q on line %d, want %d as go test generates it", c.name, c.call, got, c.line)
		}
		if len(lines) != c.total {
			t.Errorf("%s: %d lines after splitting, want %d as go test generates it", c.name, len(lines), c.total)
		}
	}
}
