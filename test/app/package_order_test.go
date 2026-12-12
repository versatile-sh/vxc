package app_test

import (
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var orderFixture = map[string]string{
	"rc/rc.go":           "package rc\n",
	"rc/rc_test.go":      "package rc\n\nimport \"testing\"\n\nfunc TestRC(t *testing.T) {}\n",
	"ok/ok.go":           "package ok\n",
	"ok/ok_test.go":      "package ok\n\nimport \"testing\"\n\nfunc TestOK(t *testing.T) {}\n",
	"zz/zz.go":           "package zz\n",
	"zz/zz_test.go":      "package zz\n\nimport \"testing\"\n\nfunc TestZZ(t *testing.T) {}\n",
	"aa/aa.go":           "package aa\n",
	"aa/aa_test.go":      "package aa\n\nimport \"testing\"\n\nfunc TestAA(t *testing.T) {}\n",
	"aa/sub/sub.go":      "package sub\n",
	"aa/sub/sub_test.go": "package sub\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {}\n",
	"aa-b/b.go":          "package aab\n",
	"aa-b/b_test.go":     "package aab\n\nimport \"testing\"\n\nfunc TestAAB(t *testing.T) {}\n",
	"nt/nt.go":           "package nt\n",
	"bf/bf.go":           "package bf\n",
	"bf/bf_test.go":      "package bf\n\nimport \"testing\"\n\nfunc TestBF(t *testing.T) { undefinedName() }\n",
}

var resultLine = regexp.MustCompile(`(?m)^(ok|FAIL|\?)[ \t]+(\S+)`)

var orderShapes = [][]string{
	{"./rc", "./ok"},
	{"./zz", "./rc", "./ok"},
	{"./ok", "./...", "./rc"},
	{"./...", "./rc"},
	{"./zz", "./...", "./zz"},
	{"./rc", "./rc", "./ok"},
	{"example.com/m/zz", "./ok", "example.com/m/rc"},
	{"./rc", "example.com/m/rc", "./ok"},
	{"example.com/m/..."},
	{"./aa/...", "./ok", "./aa-b"},
	{"./aa-b", "./aa/...", "./aa"},
	{"./rc", "./nt", "./ok"},
	{"./rc", "./bf", "./ok"},
	{"./ok", "./missing", "./rc"},
}

func goTestOrder(t *testing.T, dir string, patterns []string) []string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"test", "-count=1"}, patterns...)...)
	cmd.Dir = dir
	out, _ := cmd.Output()
	return packagesIn(string(out))
}

func packagesIn(out string) []string {
	var got []string
	for _, m := range resultLine.FindAllStringSubmatch(out, -1) {
		got = append(got, m[1]+" "+m[2])
	}
	return got
}

func TestPackageOrderMatchesGoTestForEveryPatternShape(t *testing.T) {
	dir := repo(t)
	write(t, dir, orderFixture)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "order fixture")
	for _, patterns := range orderShapes {
		t.Run(strings.Join(patterns, " "), func(t *testing.T) {
			want := goTestOrder(t, dir, patterns)
			_, out, errOut := run(t, dir, slices.Concat([]string{"-all"}, patterns, []string{"--", "-count=1"})...)
			if got := packagesIn(out); !slices.Equal(got, want) {
				t.Errorf("vxtest printed %q, go test printed %q\nstderr %q", got, want, errOut)
			}
		})
	}
}
