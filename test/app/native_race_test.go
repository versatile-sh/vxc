package app_test

import (
	"slices"
	"strings"
	"testing"
)

const racyTest = "package z\n\nimport (\n\t\"sync\"\n\t\"testing\"\n)\n\nfunc TestRace(t *testing.T) {\n\tn := 0\n\tvar wg sync.WaitGroup\n\tfor range 2 {\n\t\twg.Go(func() { n++ })\n\t}\n\twg.Wait()\n\t_ = n\n}\n"

func TestARaceBuildIsNativeAndReportsRacesAsGoTestDoes(t *testing.T) {
	if testing.Short() {
		t.Skip("builds race-instrumented binaries on each side")
	}
	dir := repo(t)
	write(t, dir, map[string]string{"z/z.go": "package z\n", "z/z_test.go": racyTest})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "racy")
	for _, flags := range [][]string{{"-race", "-count=1"}, {"-race", "-cover", "-count=1"}} {
		goCode, goOut, _ := goTestFull(t, dir, slices.Concat(flags, []string{"./a", "./z"})...)
		calls := goSpy(t)
		vxCode, vxOut, vxErr := run(t, dir, slices.Concat([]string{"-all", "-build", "native", "./a", "./z", "--"}, flags)...)
		runs, compiles := goTestCalls(t, calls)
		if len(runs)+len(compiles) > 0 {
			t.Fatalf("%v: vxtest spawned go test on the native path: %q %q", flags, runs, compiles)
		}
		if goCode != vxCode {
			t.Fatalf("%v: exit go test %d, vxtest %d\n%s\n%s", flags, goCode, vxCode, vxOut, vxErr)
		}
		for _, want := range []string{"WARNING: DATA RACE", "race detected during execution of test", "FAIL\texample.com/m/z"} {
			if strings.Contains(goOut, want) != strings.Contains(vxOut, want) {
				t.Fatalf("%v: %q in go test %v, in vxtest %v\ngo test:\n%s\nvxtest:\n%s", flags, want, strings.Contains(goOut, want), strings.Contains(vxOut, want), goOut, vxOut)
			}
		}
		goA, vxA := lineFor(goOut, "example.com/m/a"), lineFor(vxOut, "example.com/m/a")
		if goTestTimes.ReplaceAllString(goA, "T") != goTestTimes.ReplaceAllString(vxA, "T") {
			t.Fatalf("%v: race-free package: go test %q, vxtest %q", flags, goA, vxA)
		}
	}
}

func lineFor(out, pkg string) string {
	for line := range strings.Lines(out) {
		if strings.Contains(line, "\t"+pkg) {
			return line
		}
	}
	return ""
}
