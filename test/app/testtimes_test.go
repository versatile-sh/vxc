package app_test

import (
	"strings"
	"testing"
)

func TestOnlyTheTimeOfATestIsLeftOutOfAComparisonWithGoTest(t *testing.T) {
	event := func(line string) string {
		return `{"Time":"2026-12-17T16:00:00Z","Action":"output","Package":"example.com/p/b","Output":"` + line + `\n"}` + "\n"
	}
	text := func(line string) string { return line + "\n" }
	verdicts := func(s string) string { return strings.Join(verdictLines(t, s, false), "\n") }
	for name, c := range map[string]struct{ compare, print func(string) string }{
		"verdictLines":               {verdicts, text},
		"normalize":                  {normalize, text},
		"normalize of events":        {normalize, event},
		"vetNormalize":               {vetNormalize, text},
		"vetNormalize of events":     {vetNormalize, event},
		"outcome of the remote runs": {func(s string) string { return strings.Join(outcome(s), "\n") }, text},
	} {
		same := func(a, b string) bool { return c.compare(c.print(a)) == c.compare(c.print(b)) }
		for _, l := range [][2]string{
			{"--- FAIL: TestF (0.00s)", "--- FAIL: TestF (0.01s)"},
			{"--- PASS: TestF (0.00s)", "--- PASS: TestF (12.30s)"},
			{"    --- SKIP: TestF/a_b (0.00s)", "    --- SKIP: TestF/a_b (0.02s)"},
		} {
			if !same(l[0], l[1]) {
				t.Errorf("%s: %q and %q differ only in the time of a test", name, l[0], l[1])
			}
		}
		for _, l := range [][2]string{
			{"--- FAIL: TestF (0.00s)", "--- PASS: TestF (0.00s)"},
			{"--- FAIL: TestF (0.00s)", "--- FAIL: TestG (0.00s)"},
			{"--- FAIL: TestF (0.00s)", "--- FAIL: TestF"},
			{"--- FAIL: TestF (0.00s)", "--- FAIL: TestF (0.00s) again"},
			{"    f_test.go:5: took (0.01s)", "    f_test.go:5: took (0.02s)"},
			{"    f_test.go:5: got 1", "    f_test.go:5: got 2"},
		} {
			if same(l[0], l[1]) {
				t.Errorf("%s: the difference between %q and %q is lost", name, l[0], l[1])
			}
		}
	}
}
