package app_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestATestThatLeavesAnotherStateIsNeverServed(t *testing.T) {
	const fatal = "\t\tt.Fatal(\"as go test\")\n\t}\n"
	for name, body := range map[string]string{
		"a counter":             "\tb, _ := os.ReadFile(\"n\")\n\tif len(b) >= 2 {\n" + fatal + "\t_ = os.WriteFile(\"n\", append(b, 1), 0o600)\n",
		"a file more each time": "\te, _ := os.ReadDir(\"out\")\n\tif len(e) >= 2 {\n" + fatal + "\t_ = os.MkdirAll(\"out\", 0o700)\n\t_ = os.WriteFile(\"out/\"+string(rune('a'+len(e))), nil, 0o600)\n",
		"it was never there":    "\tif _, err := os.Stat(\"n\"); err == nil {\n" + fatal + "\t_ = os.WriteFile(\"n\", nil, 0o600)\n",
		"it removes its input":  "\tif _, err := os.Stat(\"need\"); err != nil {\n" + fatal + "\t_ = os.Remove(\"need\")\n",
	} {
		for _, starts := range []bool{false, true} {
			for _, build := range []string{"go", "scheduled"} {
				t.Run(fmt.Sprintf("%s, starts a program %v, %s", name, starts, build), func(t *testing.T) {
					env(t)
					child := ""
					if starts {
						child = "\tif err := exec.Command(\"true\").Run(); err != nil {\n\t\tt.Log(err)\n\t}\n"
					}
					dir, cache := t.TempDir(), t.TempDir()
					write(t, dir, map[string]string{"go.mod": "module example.com/w\n\ngo 1.22\n", "p/p.go": "package p\n", "p/need": "x",
						"p/p_test.go": "package p\n\nimport (\n\t\"os\"\n\t\"os/exec\"\n\t\"testing\"\n)\n\nvar _ = exec.Command\n\nfunc TestP(t *testing.T) {\n" + child + body + "}\n"})
					git(t, dir, "init", "-q", "-b", "main")
					git(t, dir, "add", ".")
					git(t, dir, "commit", "-q", "-m", "base")
					var codes []int
					for range 4 {
						code, _, _ := run(t, dir, "-all", "-build", build, "-cache", cache, "./...")
						codes = append(codes, code)
					}
					if codes[0] != 0 || codes[3] == 0 {
						t.Fatalf("exit codes %v: the first run passes and the last one fails", codes)
					}
				})
			}
		}
	}
}

func TestATestThatWritesAFileAsItFoundItIsServedAndOneThatChangesItRunsAgain(t *testing.T) {
	const head = "package p\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestP(t *testing.T) {\n"
	for _, c := range []struct {
		name, body string
		served     bool
	}{
		{"the same bytes", "\tif err := os.WriteFile(\"out.txt\", []byte(\"same\"), 0o600); err != nil {\n\t\tt.Fatal(err)\n\t}\n\tif info, err := os.Stat(\"out.txt\"); err != nil || info.Size() != 4 {\n\t\tt.Fatal(err)\n\t}\n\tif b, _ := os.ReadFile(\"out.txt\"); string(b) != \"same\" {\n\t\tt.Fatal(string(b))\n\t}\n", true},
		{"a counter that fails at last", "\tb, _ := os.ReadFile(\"out.txt\")\n\tif len(b) == 4 {\n\t\tt.Fatal(\"four runs\")\n\t}\n\tif err := os.WriteFile(\"out.txt\", append(b, 'x'), 0o600); err != nil {\n\t\tt.Fatal(err)\n\t}\n", false},
		{"two states in turn", "\tb, _ := os.ReadFile(\"out.txt\")\n\tnext := \"a\"\n\tif string(b) == \"a\" {\n\t\tnext = \"b\"\n\t}\n\tif err := os.WriteFile(\"out.txt\", []byte(next), 0o600); err != nil {\n\t\tt.Fatal(err)\n\t}\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			env(t)
			dir, cache := t.TempDir(), t.TempDir()
			write(t, dir, map[string]string{"go.mod": "module example.com/w\n\ngo 1.22\n", ".gitignore": "out.txt\n", "p/p.go": "package p\n", "p/p_test.go": head + c.body + "}\n"})
			git(t, dir, "init", "-q", "-b", "main")
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-q", "-m", "base")
			out := filepath.Join(dir, "p", "out.txt")
			once := func() (served, passed bool) {
				t.Helper()
				code, text, errs := run(t, dir, "-all", "-cache", cache, "./...")
				if code != 0 && !strings.Contains(text, "four runs") {
					t.Fatalf("code %d: %s%s", code, text, errs)
				}
				return strings.Contains(text, "(cached)"), code == 0
			}
			var served []bool
			passed := true
			for range 5 {
				s, ok := once()
				served, passed = append(served, s), ok
			}
			if served[4] != c.served {
				t.Fatalf("served from the cache %v, want %v at last", served, c.served)
			}
			if strings.HasPrefix(c.name, "a counter") && passed {
				t.Fatal("the fifth run passed, and go test fails there")
			}
			if !c.served {
				return
			}
			if err := os.WriteFile(out, []byte("else"), 0o600); err != nil {
				t.Fatal(err)
			}
			if s, _ := once(); s {
				t.Fatal("served though someone changed the file")
			}
			once()
			if s, _ := once(); !s {
				t.Fatal("the test put the file back as it was, and it still runs again")
			}
		})
	}
}
