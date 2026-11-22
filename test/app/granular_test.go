package app_test

import (
	"slices"
	"strings"
	"testing"
)

var granularModule = map[string]string{
	"a/a.go":      "package a\n\nfunc A() int { return 1 }\n\nfunc Hot() int { return 1 }\n\nfunc Cold() int { return 2 }\n",
	"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestHot(t *testing.T) {\n\tif Hot() != 1 {\n\t\tt.Fatal(\"hot\")\n\t}\n}\n\nfunc TestCold(t *testing.T) {\n\tif Cold() != 2 {\n\t\tt.Fatal(\"cold\")\n\t}\n}\n",
}

func ranTests(out string) []string {
	var ran []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "=== RUN") && !strings.Contains(l, "/") {
			ran = append(ran, strings.TrimSpace(strings.TrimPrefix(l, "=== RUN")))
		}
	}
	slices.Sort(ran)
	return ran
}

func TestTestGranularityRunsOnlyTheTestsThatReachTheChange(t *testing.T) {
	for name, extra := range map[string][]string{"no cache": {"-no-cache"}, "cache": nil} {
		t.Run(name, func(t *testing.T) {
			dir := repo(t)
			write(t, dir, granularModule)
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-q", "-m", "tests")
			write(t, dir, map[string]string{"a/a.go": strings.Replace(granularModule["a/a.go"], "return 2", "return 3", 1)})
			args := append(append([]string{"-since", "HEAD", "-granularity", "test"}, extra...), "./...", "--", "-v", "-count=1")
			code, out, errOut := run(t, dir, args...)
			if got := ranTests(out); code != 1 || !slices.Equal(got, []string{"TestCold"}) {
				t.Fatalf("exit %d, ran %v\n%s\n%s", code, got, out, errOut)
			}
			if !strings.Contains(out, "FAIL") || !strings.Contains(errOut, "test granularity: 1 declarations changed") {
				t.Fatalf("missing failure or summary:\n%s\n%s", out, errOut)
			}
		})
	}
}

func TestTestGranularityIsNotAppliedWithARunFlag(t *testing.T) {
	dir := repo(t)
	write(t, dir, granularModule)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "tests")
	write(t, dir, map[string]string{"a/a.go": strings.Replace(granularModule["a/a.go"], "return 2", "return 3", 1)})
	_, _, errOut := run(t, dir, "-since", "HEAD", "-granularity", "test", "-dry-run", "./...", "--", "-run", "TestHot")
	if !strings.Contains(errOut, "test granularity not applied: go test flag -run") {
		t.Fatalf("got %s", errOut)
	}
}

func TestCommentOnlyChangeRunsNothingInTestGranularity(t *testing.T) {
	dir := repo(t)
	write(t, dir, granularModule)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "tests")
	write(t, dir, map[string]string{"a/a.go": "package a\n\nfunc A() int { return 1 }\n\nfunc Hot() int { return 1 }\n\n// Cold is documented now.\nfunc Cold() int { return 2 }\n"})
	code, out, _ := run(t, dir, "-since", "HEAD", "-granularity", "test", "-no-cache", "./...", "--", "-v", "-count=1")
	if got := ranTests(out); code != 0 || len(got) != 0 {
		t.Fatalf("exit %d, ran %v", code, got)
	}
}
