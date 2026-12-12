package app_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

const exitPkg = "package e\n\nimport (\n\t\"os\"\n\t\"testing\"\n\t\"time\"\n)\n\nvar _, _ = os.Exit, time.Second\n\n"

var exitBodies = map[string]string{
	"pass":    "func TestX(t *testing.T) {}\n",
	"fail":    "func TestX(t *testing.T) { t.Fatal(\"red\") }\n",
	"build":   "func TestX(t *testing.T) { var s string = 1 }\n",
	"timeout": "func TestX(t *testing.T) { time.Sleep(5 * time.Second) }\n",
	"signal":  "func TestX(t *testing.T) { p, _ := os.FindProcess(os.Getpid()); p.Kill(); time.Sleep(time.Minute) }\n",
}

type exitCase struct {
	name string
	body string
	args []string
	want int
}

func documentedExitCodes(t *testing.T) []int {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "site", "content", "docs", "guide", "test-runner", "cli.mdx"))
	if err != nil {
		t.Fatal(err)
	}
	table := regexp.MustCompile(`(?s)## Exit codes\n(.*?)(\n## |\z)`).FindStringSubmatch(string(raw))
	if len(table) < 2 {
		t.Fatal("cli.mdx has no Exit codes section")
	}
	var codes []int
	for _, m := range regexp.MustCompile(`(?m)^\| *([^|]+?) *\|`).FindAllStringSubmatch(table[1], -1) {
		cell := m[1]
		switch n, err := strconv.Atoi(cell); {
		case err == nil:
			codes = append(codes, n)
		case cell == "`go test`'s":
			codes = append(codes, 1)
		}
	}
	return codes
}

func TestExitCodesMatchTheCliTable(t *testing.T) {
	cases := []exitCase{
		{"all pass", "pass", []string{"-all"}, 0},
		{"a test fails", "fail", []string{"-all"}, 1},
		{"a build error", "build", []string{"-all"}, 1},
		{"a timeout", "timeout", []string{"-all", "-timeout=1s"}, 1},
		{"a signal kills the test binary", "signal", []string{"-all"}, 1},
		{"nothing selected", "fail", []string{"-since", "HEAD"}, 0},
		{"a bad value of a vxtest flag", "pass", []string{"-all", "-format", "bogus"}, 2},
		{"a bad memory size", "pass", []string{"-all", "-memory", "lots"}, 2},
	}
	covered := map[int]bool{}
	for _, c := range cases {
		covered[c.want] = true
	}
	documented := documentedExitCodes(t)
	if len(documented) < 3 {
		t.Fatalf("parsed %v from the table of cli.mdx, want 0, 1 and 2", documented)
	}
	for _, code := range documented {
		if !covered[code] {
			t.Errorf("cli.mdx documents exit code %d and no case runs it", code)
		}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := repo(t)
			write(t, dir, map[string]string{"e/e.go": "package e\n", "e/e_test.go": exitPkg + exitBodies[c.body]})
			git(t, dir, "add", ".")
			git(t, dir, "commit", "-q", "-m", "e")
			if code, out, errOut := run(t, dir, c.args...); code != c.want {
				t.Fatalf("exit %d, want %d\n%s\n%s", code, c.want, out, errOut)
			}
		})
	}
}
