package migrate

import (
	"go/version"
	"runtime"
	"strings"
	"testing"
)

func TestGoVersionSpecExamples(t *testing.T) {
	lang := version.Lang(runtime.Version())
	runtimeMinor := strings.TrimPrefix(lang, "go")

	type example struct {
		input           string
		trimmed         string
		reject          string
		disableLoopclos bool
	}

	cases := []example{
		{"1.21", "1.21", "", false},
		{"1.21.9", "1.21", "", false},
		{"1.21rc1", "1.21", "", false},
		{"1.22rc1", "1.22", "", false},
		{"1.22beta1", "1.22", "", false},
		{"1.22alpha1", "1.22", "", false},
		{"1.22", "1.22", "", true},
		{"1.22.0", "1.22", "", true},
		{"1.22.5", "1.22", "", true},
		{"1.23rc2", "1.23", "", true},
		{"v1.22", "v1.22", "", true},
		{"v1.22.0", "1.22", "", true},
		{"v1", "v1", "", false},
		{"1", "1", "", false},
		{"1.04", "1.04", "", false},
		{"01.22", "01.22", "", true},
		{"1.22.0.0", "1.22", "", true},
		{"1.22.0.1", "1.22", "", true},
		{"1.22-rc.1", "1.22-rc.1", "", false},
		{"1.22-01", "1.22-01", "", false},
		{"1.22.0-rc1", "1.22", "", false},
		{"1.22-a.b+c.d", "1.22-a.b+c.d", "", false},
		{"1.22+meta", "1.22+meta", "", true},
		{"1.22.0+build.1", "1.22", "", true},
		{"1.22~pre", "1.22~pre", "", false},
		{"1.22alpha", "1.22alpha", "", false},
		{"1.22a1", "1.22", "", false},
		{"1.22A1", "1.22A1", "", false},
		{"1.22-", "1.22-", "", false},
		{"1.22.0-", "1.22", "", false},
		{"1.22.0+", "1.22", "", false},
		{"go1.22.0", "1.22", "", true},
		{"abc1.22.0", "1.22", "", false},
		{"10.1.2", "0.1", "", true},
		{runtimeMinor, runtimeMinor, "", true},
		{runtimeMinor + ".0", runtimeMinor, "", true},
		{runtimeMinor + ".99", runtimeMinor, "", true},
		{runtimeMinor + "rc1", runtimeMinor, "", true},
		{runtimeMinor + "-rc1", runtimeMinor + "-rc1", "", true},
		{runtimeMinor + "+build", runtimeMinor + "+build", "", true},
		{"1.99", "1.99", "the Go language version (" + lang + ") used to build vxlint is lower than the targeted Go version (1.99)", false},
		{"1.99rc1", "1.99", "the Go language version (" + lang + ") used to build vxlint is lower than the targeted Go version (1.99rc1)", false},
		{"1.99-rc1", "1.99-rc1", "the Go language version (" + lang + ") used to build vxlint is lower than the targeted Go version (1.99-rc1)", false},
		{"2.0", "2.0", "the Go language version (" + lang + ") used to build vxlint is lower than the targeted Go version (2.0)", false},
		{"go1.22", "go1.22", "malformed version: go1.22", false},
		{"abc", "abc", "malformed version: abc", false},
		{"abc1.22", "abc1.22", "malformed version: abc1.22", false},
		{"1.22+", "1.22+", "malformed version: 1.22+", false},
		{"1.22..0", "1.22..0", "malformed version: 1.22..0", false},
		{".1.22", ".1.22", "malformed version: .1.22", false},
		{"1.22.", "1.22.", "malformed version: 1.22.", false},
		{"1.22_1", "1.22_1", "malformed version: 1.22_1", false},
		{" 1.22", " 1.22", "malformed version:  1.22", false},
		{"1.22 ", "1.22 ", "malformed version: 1.22 ", false},
		{"v", "v", "malformed version: v", false},
		{"1.22+a..b", "1.22+a..b", "malformed version: 1.22+a..b", false},
		{"1.22-a..b", "1.22-a..b", "malformed version: 1.22-a..b", false},
	}

	if got := normalizeGoVersion(""); got != "" {
		t.Errorf("normalizeGoVersion(\"\") = %q, want empty", got)
	}

	for _, tc := range cases {
		if got := normalizeGoVersion(tc.input); got != tc.trimmed {
			t.Errorf("normalizeGoVersion(%q) = %q, want %q", tc.input, got, tc.trimmed)
		}
		d := &doc{path: ".golangci.yml"}
		ok := checkGoVersion(d, tc.input)
		if tc.reject != "" {
			if ok || d.err == nil || !strings.Contains(d.err.Error(), tc.reject) {
				t.Errorf("checkGoVersion(%q): ok=%v err=%v, want %q", tc.input, ok, d.err, tc.reject)
			}
			continue
		}
		if !ok || d.err != nil {
			t.Errorf("checkGoVersion(%q): ok=%v err=%v, want accept", tc.input, ok, d.err)
			continue
		}
		if got := goAtLeast(tc.input, "1.22"); got != tc.disableLoopclos {
			t.Errorf("goAtLeast(%q, 1.22) = %v, want %v", tc.input, got, tc.disableLoopclos)
		}
	}
}

func TestSemVerComparisonOrdering(t *testing.T) {
	pairs := []struct {
		a, b string
		want int
	}{
		{"1", "1.0", 0},
		{"1.0", "1.0.0", 0},
		{"1.22", "1.22.0", 0},
		{"1.22.0.1", "1.22.0", 1},
		{"1.22rc1", "1.22", -1},
		{"1.22-rc.1", "1.22", -1},
		{"1.22-1", "1.22-2", -1},
		{"1.22-2", "1.22-10", -1},
		{"1.22-1", "1.22-alpha", -1},
		{"1.22-alpha", "1.22-beta", -1},
		{"1.22-alpha", "1.22-alpha.1", -1},
		{"1.22-alpha", "1.22-alpha.beta", 1},
		{"1.27+build", "1.27", 0},
	}
	for _, tc := range pairs {
		va, oka := parseSemVer(tc.a)
		vb, okb := parseSemVer(tc.b)
		if !oka || !okb {
			t.Fatalf("parseSemVer failed for %q (%v) / %q (%v)", tc.a, oka, tc.b, okb)
		}
		if got := compareSemVer(va, vb); got != tc.want {
			t.Errorf("compareSemVer(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
		if got := compareSemVer(vb, va); got != -tc.want {
			t.Errorf("compareSemVer(%q, %q) = %d, want %d", tc.b, tc.a, got, -tc.want)
		}
	}
}
