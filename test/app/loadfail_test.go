package app_test

import (
	"slices"
	"strings"
	"testing"
)

func TestPackagesTheLoaderCannotMatchRunLikeGoTestWithoutGoTest(t *testing.T) {
	rows := []struct {
		name  string
		files map[string]string
		args  []string
	}{
		{name: "inner-wildcard-pattern", args: []string{"example.com/.../a"}},
		{name: "inner-wildcard-pattern-json", args: []string{"example.com/.../a", "-json"}},
		{name: "unparsable-go-mod", files: map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n\nbogus directive\n"}, args: []string{"./..."}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			dir := repo(t)
			write(t, dir, row.files)
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-q", "--allow-empty", "-m", "case")
			goArgs := slices.Concat([]string{"-count=1"}, row.args)
			goCode, goOut, goErr := goTestFull(t, dir, goArgs...)
			var pkgs, flags []string
			for _, a := range row.args {
				if strings.HasPrefix(a, "-") {
					flags = append(flags, a)
					continue
				}
				pkgs = append(pkgs, a)
			}
			calls := goSpy(t)
			vxCode, vxOut, vxErr := run(t, dir, slices.Concat([]string{"-all"}, pkgs, []string{"--", "-count=1"}, flags)...)
			if runs, _ := goTestCalls(t, calls); len(runs) > 0 {
				t.Fatalf("vxtest ran go test: %q", runs)
			}
			norm := func(s string) []string { return strings.Split(goTestTimes.ReplaceAllString(s, "T"), "\n") }
			if slices.Contains(flags, "-json") {
				norm = normalizeJSON
			}
			if goCode != vxCode || !slices.Equal(norm(goOut), norm(vxOut)) {
				t.Fatalf("exit go test %d, vxtest %d\ngo test:\n%s\nvxtest:\n%s\nstderr go %q vxtest %q", goCode, vxCode, goOut, vxOut, goErr, vxErr)
			}
			if !strings.Contains(vxErr, goErr) {
				t.Fatalf("go test stderr %q missing from vxtest stderr %q", goErr, vxErr)
			}
		})
	}
}
