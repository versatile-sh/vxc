package app_test

import (
	"strings"
	"testing"
)

func TestTheComparisonJoinsABenchmarkNameTest2jsonSplitOff(t *testing.T) {
	ev := func(test, out string) string {
		return `{"Time":"T","Action":"output","Package":"p","Test":"` + test + `","Output":"` + out + `"}`
	}
	whole := strings.Join([]string{ev("BenchmarkA", `BenchmarkA\n`), ev("BenchmarkA", `BenchmarkA-4   \t       1\t 300.0 ns/op\n`)}, "\n")
	split := strings.Join([]string{ev("BenchmarkA", `BenchmarkA\n`), ev("BenchmarkA", `BenchmarkA-4   \t`), ev("BenchmarkA", `       1\t 300.0 ns/op\n`)}, "\n")
	if got := mergeBenchmarkNames(split); got != whole {
		t.Fatalf("split stream joined to\n%s\nwant\n%s", got, whole)
	}
	if got := mergeBenchmarkNames(whole); got != whole {
		t.Fatalf("a whole line changed:\n%s", got)
	}
	other := strings.Join([]string{ev("BenchmarkA", `BenchmarkA-4   \t`), ev("BenchmarkB", `x\n`)}, "\n")
	if got := mergeBenchmarkNames(other); got != other {
		t.Fatalf("a name joined another test's output:\n%s", got)
	}
	lower := ev("Benchmarks", `Benchmarks\t`) + "\n" + ev("Benchmarks", `x\n`)
	if got := mergeBenchmarkNames(lower); got != lower {
		t.Fatalf("a non-benchmark name was joined:\n%s", got)
	}
}
