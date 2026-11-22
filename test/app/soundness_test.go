package app_test

import (
	"strings"
	"testing"
)

type staleCase struct {
	name   string
	before map[string]string
	after  map[string]string
	envOn  map[string]string
}

func staleCases() []staleCase {
	return []staleCase{
		{
			name: "the go directive changes loop variable semantics",
			before: map[string]string{
				"go.mod":      "module example.com/s\n\ngo 1.21\n",
				"s/s.go":      "package s\n",
				"s/s_test.go": "package s\n\nimport \"testing\"\n\nfunc TestLoop(t *testing.T) {\n\tvar fs []func() int\n\tfor i := 0; i < 2; i++ {\n\t\tfs = append(fs, func() int { return i })\n\t}\n\tif fs[0]() != 2 {\n\t\tt.Fatal(\"per-iteration loop variable\")\n\t}\n}\n",
			},
			after: map[string]string{"go.mod": "module example.com/s\n\ngo 1.22\n"},
		},
		{
			name: "a file the test only stats changes size",
			before: map[string]string{
				"go.mod":          "module example.com/s\n\ngo 1.22\n",
				"s/s.go":          "package s\n",
				"s/testdata/blob": "four",
				"s/s_test.go":     "package s\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestSize(t *testing.T) {\n\tfi, err := os.Stat(\"testdata/blob\")\n\tif err != nil || fi.Size() != 4 {\n\t\tt.Fatal(\"size\")\n\t}\n}\n",
			},
			after: map[string]string{"s/testdata/blob": "five!"},
		},
		{
			name: "a script the test runs in a subprocess changes",
			before: map[string]string{
				"go.mod":           "module example.com/s\n\ngo 1.22\n",
				"s/s.go":           "package s\n",
				"s/testdata/ok.sh": "exit 0\n",
				"s/s_test.go":      "package s\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\nfunc TestScript(t *testing.T) {\n\tif err := exec.Command(\"sh\", \"testdata/ok.sh\").Run(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
			},
			after: map[string]string{"s/testdata/ok.sh": "exit 1\n"},
		},
		{
			name: "a package variable reads a file before the test log starts",
			before: map[string]string{
				"go.mod":       "module example.com/s\n\ngo 1.22\n",
				"s/s.go":       "package s\n",
				"s/testdata/w": "x",
				"s/s_test.go":  "package s\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nvar want, _ = os.ReadFile(\"testdata/w\")\n\nfunc TestWant(t *testing.T) {\n\tif string(want) != \"x\" {\n\t\tt.Fatal(string(want))\n\t}\n}\n",
			},
			after: map[string]string{"s/testdata/w": "y"},
		},
		{
			name: "the CI variable the test reads is unset",
			before: map[string]string{
				"go.mod":      "module example.com/s\n\ngo 1.22\n",
				"s/s.go":      "package s\n",
				"s/s_test.go": "package s\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOutsideCI(t *testing.T) {\n\tif os.Getenv(\"CI\") != \"\" {\n\t\tt.Skip(\"CI\")\n\t}\n\tt.Fatal(\"runs outside CI\")\n}\n",
			},
			envOn: map[string]string{"CI": "true"},
		},
	}
}

func TestResultCacheNeverServesAStalePass(t *testing.T) {
	for _, c := range staleCases() {
		t.Run(c.name, func(t *testing.T) {
			env(t)
			dir := t.TempDir()
			write(t, dir, c.before)
			git(t, dir, "init", "-q", "-b", "main")
			cache := t.TempDir()
			args := []string{"-all", "-cache", cache}
			for k, v := range c.envOn {
				t.Setenv(k, v)
			}
			if code, out, errOut := run(t, dir, args...); code != 0 {
				t.Fatalf("first run: code %d out %q err %q", code, out, errOut)
			}
			for k := range c.envOn {
				t.Setenv(k, "")
			}
			write(t, dir, c.after)
			code, out, errOut := run(t, dir, args...)
			if code != 1 || strings.Contains(out, "(cached)") {
				t.Fatalf("a fresh go test fails here, so the cache must not answer: code %d out %q err %q", code, out, errOut)
			}
		})
	}
}

func TestRecordedReadsNarrowAFileChangeToItsReaders(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":             "module example.com/s\n\ngo 1.22\n",
		"config/limits.json": "{\"max\": 3}\n",
		"docs/readme.md":     "docs\n",
		"lim/lim.go":         "package lim\n",
		"lim/lim_test.go":    "package lim\n\nimport (\n\t\"os\"\n\t\"path/filepath\"\n\t\"testing\"\n)\n\nfunc TestLimits(t *testing.T) {\n\tparts := []string{\"..\", \"config\", \"limits\" + \".json\"}\n\tif _, err := os.ReadFile(filepath.Join(parts...)); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
		"other/other.go":     "package other\n",
		"other/o_test.go":    "package other\n\nimport \"testing\"\n\nfunc TestO(t *testing.T) {}\n",
	})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	write(t, dir, map[string]string{"config/limits.json": "{\"max\": 4}\n"})
	code, out, errOut := run(t, dir, "-dry-run", "-since", "HEAD")
	if code != 0 || !strings.Contains(out, "example.com/s/lim") || !strings.Contains(out, "example.com/s/other") {
		t.Fatalf("with no recorded run every tested package may read the file: code %d out %q err %q", code, out, errOut)
	}
	if code, out, errOut := run(t, dir, "-all"); code != 0 {
		t.Fatalf("recording run: code %d out %q err %q", code, out, errOut)
	}
	code, out, errOut = run(t, dir, "-dry-run", "-since", "HEAD")
	if code != 0 || strings.TrimSpace(out) != "example.com/s/lim" {
		t.Fatalf("a recorded run narrows the change to the package that read it: code %d out %q err %q", code, out, errOut)
	}
	git(t, dir, "checkout", "-q", "--", "config/limits.json")
	write(t, dir, map[string]string{"docs/readme.md": "more docs\n"})
	code, out, errOut = run(t, dir, "-dry-run", "-since", "HEAD")
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("a file no recorded run read selects nothing: code %d out %q err %q", code, out, errOut)
	}
}
