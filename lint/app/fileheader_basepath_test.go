package app_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

func TestFileHeaderBasePathIsTheConfigDirectory(t *testing.T) {
	const config = "version: \"2\"\nlinters:\n  default: none\n  enable: [goheader]\n  settings:\n    goheader:\n      template-path: ${base-path}/h.txt\n"
	write := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	write(filepath.Join(root, "go.mod"), "module m\n")
	write(filepath.Join(root, ".golangci.yml"), config)
	write(filepath.Join(root, "h.txt"), "HDR")
	write(filepath.Join(root, "sub", "s.go"), "// BBB\n\npackage sub\n")
	elsewhere := t.TempDir()
	write(filepath.Join(elsewhere, ".golangci.yml"), config)
	write(filepath.Join(elsewhere, "h.txt"), "AAA")

	run := func(args ...string) (found []struct {
		Line, Col int
		Message   string
	}, exit int) {
		t.Helper()
		var out, errOut bytes.Buffer
		exit = app.Tool{}.Main("vxlint", append([]string{"-delegate=false", "-no-cache", "-format", "json"}, args...), &out, &errOut)
		if out.Len() > 0 {
			if err := json.Unmarshal(out.Bytes(), &found); err != nil {
				t.Fatalf("%v\n%s", err, out.String())
			}
		}
		if exit == 2 {
			t.Fatalf("exit 2: %s", errOut.String())
		}
		return found, exit
	}

	t.Run("lint from a subdirectory", func(t *testing.T) {
		t.Chdir(filepath.Join(root, "sub"))
		found, exit := run(".")
		if exit != 1 || len(found) != 1 || found[0].Line != 1 || found[0].Col != 4 || found[0].Message != "Actual: BBB\nExpected:HDR" {
			t.Fatalf("exit %d, %+v, want the peer's sub/s.go:1:4 Actual: BBB / Expected:HDR", exit, found)
		}
	})
	t.Run("config elsewhere", func(t *testing.T) {
		t.Chdir(filepath.Join(root, "sub"))
		found, exit := run("-config", filepath.Join(elsewhere, ".golangci.yml"), ".")
		if exit != 1 || len(found) != 1 || found[0].Line != 1 || found[0].Col != 4 || found[0].Message != "Actual: BBB\nExpected:AAA" {
			t.Fatalf("exit %d, %+v, want the peer's 1:4 Actual: BBB / Expected:AAA", exit, found)
		}
	})
	t.Run("config elsewhere, relative path", func(t *testing.T) {
		sub := filepath.Join(root, "sub")
		t.Chdir(sub)
		rel, err := filepath.Rel(sub, filepath.Join(elsewhere, ".golangci.yml"))
		if err != nil {
			t.Fatal(err)
		}
		found, exit := run("-config", rel, ".")
		if exit != 1 || len(found) != 1 || found[0].Message != "Actual: BBB\nExpected:AAA" {
			t.Fatalf("exit %d, %+v", exit, found)
		}
	})
}
