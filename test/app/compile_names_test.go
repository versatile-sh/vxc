package app_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const nameTest = "package util\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n"

func goTestC(t *testing.T, dir string, args ...string) (int, string, []string) {
	t.Helper()
	var errOut bytes.Buffer
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"test", "-c"}, args...)...)
	cmd.Dir, cmd.Stderr = dir, &errOut
	code := 0
	if err := cmd.Run(); err != nil {
		code = cmd.ProcessState.ExitCode()
	}
	return code, errOut.String(), written(t, dir)
}

func written(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, _ error) error {
		if rel, _ := filepath.Rel(dir, p); !d.IsDir() && (strings.HasSuffix(p, ".test") || strings.HasPrefix(rel, "out"+string(filepath.Separator))) {
			out = append(out, rel)
			_ = os.Remove(p)
		}
		return nil
	})
	return out
}

func TestCompileOnlyMatchesGoTestForPackagesSharingAName(t *testing.T) {
	dir := repo(t)
	write(t, dir, map[string]string{"a/util/util.go": "package util\n", "a/util/util_test.go": nameTest, "b/util/util.go": "package util\n", "b/util/util_test.go": nameTest})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "util")
	write(t, dir, map[string]string{"a/util/util.go": "package util\n\nconst X = 1\n"})
	for _, extra := range [][]string{nil, {"-o", "out/"}, {"-o", "out/f.test"}, {"-o", "/dev/null"}} {
		if err := os.MkdirAll(filepath.Join(dir, "out"), 0o750); err != nil {
			t.Fatal(err)
		}
		wantCode, wantErr, wantFiles := goTestC(t, dir, append(extra, "./...")...)
		code, _, errOut := run(t, dir, append([]string{"-since", "HEAD", "--", "-c"}, extra...)...)
		gotFiles := written(t, dir)
		if code != wantCode || !strings.Contains(errOut, wantErr) || strings.Join(gotFiles, " ") != strings.Join(wantFiles, " ") {
			t.Fatalf("%v: code %d want %d; files %v want %v; err %q want it to contain %q", extra, code, wantCode, gotFiles, wantFiles, errOut, wantErr)
		}
	}
}
