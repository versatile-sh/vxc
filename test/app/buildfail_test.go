package app_test

import (
	"slices"
	"strings"
	"testing"
)

func TestBuildFailuresRenderLikeGoTestWithoutRunningGoTest(t *testing.T) {
	for _, row := range jsonParityRows {
		if !strings.HasSuffix(row.name, "build-error") {
			continue
		}
		for _, mode := range [][]string{{"-count=1"}, {"-count=1", "-json"}} {
			for _, builder := range []string{"native", "go"} {
				if builder == "go" && row.nativeOnly {
					continue
				}
				t.Run(row.name+strings.Join(mode, "")+"/"+builder, func(t *testing.T) {
					dir := repo(t)
					write(t, dir, row.files)
					git(t, dir, "add", ".")
					git(t, dir, "commit", "-q", "-m", "case")
					goCode, goOut, goErr := goTestFull(t, dir, slices.Concat(mode, row.pkgs)...)
					calls := goSpy(t)
					vxCode, vxOut, vxErr := run(t, dir, slices.Concat([]string{"-all", "-build", builder}, row.pkgs, []string{"--"}, mode)...)
					runs, compiles := goTestCalls(t, calls)
					if len(runs) > 0 {
						t.Fatalf("vxtest ran go test: %q", runs)
					}
					if builder == "native" && !row.goFallback && len(compiles) > 0 {
						t.Fatalf("the native build sent a compile error to go test -c: %q", compiles)
					}
					norm := func(s string) []string { return strings.Split(goTestTimes.ReplaceAllString(s, "T"), "\n") }
					if slices.Contains(mode, "-json") {
						norm = normalizeJSON
					}
					if goCode != vxCode || !slices.Equal(norm(goOut), norm(vxOut)) {
						t.Fatalf("exit go test %d, vxtest %d\ngo test:\n%s\nvxtest:\n%s", goCode, vxCode, goOut, vxOut)
					}
					if !strings.Contains(vxErr, goErr) {
						t.Fatalf("go test stderr %q missing from vxtest stderr %q", goErr, vxErr)
					}
				})
			}
		}
	}
}
