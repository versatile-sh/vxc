package app_test

import (
	"os"
	"path/filepath"
	"testing"
)

var envInputs = []struct{ name, body string }{
	{"PATH", "\tif _, err := exec.LookPath(\"my\" + \"tool\"); err != nil {\n\t\tt.Fatal(err)\n\t}\n"},
	{"HOME", "\tif _, err := os.Stat(filepath.Join(os.Getenv(\"HOME\"), \"mytool\")); err != nil {\n\t\tt.Fatal(err)\n\t}\n"},
	{"TMPDIR", "\tif _, err := os.Stat(filepath.Join(os.TempDir(), \"mytool\")); err != nil {\n\t\tt.Fatal(err)\n\t}\n"},
	{"XDG_CONFIG_HOME", "\tif _, err := os.Stat(filepath.Join(os.Getenv(\"XDG_CONFIG_HOME\"), \"mytool\")); err != nil {\n\t\tt.Fatal(err)\n\t}\n"},
}

func TestAVariableTheTestReadsIsKeyedUnlessItIsIgnored(t *testing.T) {
	for _, c := range envInputs {
		t.Run(c.name, func(t *testing.T) {
			env(t)
			with, without := t.TempDir(), t.TempDir()
			if err := os.WriteFile(filepath.Join(with, "mytool"), []byte("#!/bin/sh\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			path := os.Getenv("PATH")
			set := func(dir string) {
				if c.name == "PATH" {
					dir += string(os.PathListSeparator) + path
				}
				t.Setenv(c.name, dir)
			}
			dir := t.TempDir()
			write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", "a/a_test.go": inputHead + c.body + "}\n"})
			args := []string{"-all", "-cache", t.TempDir()}
			set(with)
			mustRun(t, dir, "first run", 0, false, append(args, "./...")...)
			mustRun(t, dir, "second run", 0, true, append(args, "./...")...)
			ignoring := append(args, "-ignore-env", c.name, "./...")
			mustRun(t, dir, "ignoring it, first run", 0, false, ignoring...)
			set(without)
			mustRun(t, dir, "ignoring it, another value", 0, true, ignoring...)
			mustRun(t, dir, "another value", 1, false, append(args, "./...")...)
		})
	}
}
