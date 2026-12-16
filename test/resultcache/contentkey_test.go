package resultcache

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func buildProgram(t *testing.T, goos, src, buildID string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module m\n\ngo 1.22\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "prog")
	cmd := exec.CommandContext(t.Context(), "go", "build", "-trimpath", "-ldflags=-buildid="+buildID, "-o", out, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED=0")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, b)
	}
	return out
}

func TestContentKeyIgnoresTheBuildIDAndFollowsTheCode(t *testing.T) {
	for _, goos := range []string{"linux", "darwin", "windows"} {
		t.Run(goos, func(t *testing.T) {
			src := "package main\n\nfunc main() { println(1) }\n"
			a := buildProgram(t, goos, src, "aaaaaaaaaaaaaaaaaaaa/bbbbbbbbbbbbbbbbbbbb")
			b := buildProgram(t, goos, src, "cccccccccccccccccccc/dddddddddddddddddddd")
			other := buildProgram(t, goos, "package main\n\nfunc main() { println(2) }\n", "aaaaaaaaaaaaaaaaaaaa/bbbbbbbbbbbbbbbbbbbb")
			key := func(p string) string {
				k, err := ContentKey(p, []string{"-test.v"})
				if err != nil {
					t.Fatal(err)
				}
				return k.String()
			}
			if key(a) != key(b) {
				t.Fatal("two links of the same code with other build IDs must share a content key")
			}
			if key(a) == key(other) {
				t.Fatal("other code must have another content key")
			}
			same := func(p, q string) bool {
				x, err := os.Open(p)
				if err != nil {
					t.Fatal(err)
				}
				defer x.Close()
				y, err := os.Open(q)
				if err != nil {
					t.Fatal(err)
				}
				defer y.Close()
				ok, _, err := SameContent(x, y, 0)
				if err != nil {
					t.Fatal(err)
				}
				return ok
			}
			if !same(a, b) || same(a, other) {
				t.Fatal("a comparison must tell binaries apart as the content key does")
			}
			whole := func(p string) string {
				k, err := BinaryKey(p, []string{"-test.v"})
				if err != nil {
					t.Fatal(err)
				}
				return k.String()
			}
			if whole(a) == whole(b) {
				t.Fatal("the whole-file key is expected to see the build ID")
			}
		})
	}
}
