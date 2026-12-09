package illtyped_test

import (
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

func gcOnlyModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	base := map[string]string{
		"go.mod": "module fx\n\ngo 1.22\n",
		"r/r.go": "package r\n\nimport \"fx/a\"\n\nvar _ = a.Ext\n",
	}
	for k, v := range files {
		base[k] = v
	}
	vxlinttest.Write(t, dir, base)
	return dir
}

func TestABodylessFuncIsReportedLikeGolangci(t *testing.T) {
	code, out, errOut := vxlinttest.RunIllTyped(t, gcOnlyModule(t, map[string]string{"a/a.go": "package a\n\nfunc Ext() int\n"}))
	want := "a/a.go:1: : # fx/a\na/a.go:3:6: missing function body\n"
	if code != 1 || !strings.HasPrefix(out, want) {
		t.Fatalf("exit %d, want 1 and output starting\n%s\ngot\n%s\n%s", code, want, out, errOut)
	}
}

func TestAnAssemblyConflictIsReportedLikeGolangci(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	code, out, errOut := vxlinttest.RunIllTyped(t, gcOnlyModule(t, map[string]string{"a/a.go": "package a\n\nfunc Ext() int { return 1 }\n", "a/a_amd64.s": "TEXT ·Ext(SB),$0-8\n\tBOGUS\n", "a/a_arm64.s": "TEXT ·Ext(SB),$0-8\n\tBOGUS\n"}))
	want := "a/a.go:1: : # fx/a\na/a.go:3:6: Ext defined in both Go and assembly\n"
	if code != 1 || !strings.HasPrefix(out, want) {
		t.Fatalf("exit %d, want 1 and output starting\n%s\ngot\n%s\n%s", code, want, out, errOut)
	}
}

func TestAnAssemblyBackedFuncThatCompilesStaysClean(t *testing.T) {
	code, out, errOut := vxlinttest.RunIllTyped(t, gcOnlyModule(t, map[string]string{"a/a.go": "package a\n\nfunc Ext() int\n", "a/a_amd64.s": "TEXT ·Ext(SB),$0-8\n\tMOVQ $1, ret+0(FP)\n\tRET\n"}))
	if strings.Contains(out, "# fx/a") || strings.Contains(out, "missing function body") {
		t.Fatalf("a compiling package was reported (exit %d)\n%s\n%s", code, out, errOut)
	}
}

func TestABodylessFuncInATestFileIsReportedLikeGolangci(t *testing.T) {
	for name, pkg := range map[string]string{"internal": "a", "external": "a_test"} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{"a/a.go": "package a\n\nfunc Ext() int { return 1 }\n", "a/a_test.go": "package " + pkg + "\n\nfunc Helper() int\n"}
			code, out, errOut := vxlinttest.RunIllTyped(t, gcOnlyModule(t, files))
			want := "a/a.go:1: : # fx/a [fx/a.test]\na/a_test.go:3:6: missing function body\n"
			if name == "external" {
				want = "a/a_test.go:1: : # fx/a_test [fx/a.test]\na/a_test.go:3:6: missing function body\n"
			}
			if code != 1 || !strings.HasPrefix(out, want) {
				t.Fatalf("exit %d, want 1 and output starting\n%s\ngot\n%s\n%s", code, want, out, errOut)
			}
		})
	}
}
