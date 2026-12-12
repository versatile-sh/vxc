package app_test

import (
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

func TestExitCodesMatchTheCliTable(t *testing.T) {
	cases := []struct {
		name string
		body string
		args []string
		want int
	}{
		{"all pass", "pass", []string{"-all"}, 0},
		{"a test fails", "fail", []string{"-all"}, 1},
		{"a build error", "build", []string{"-all"}, 1},
		{"a timeout", "timeout", []string{"-all", "-timeout=1s"}, 1},
		{"a signal kills the test binary", "signal", []string{"-all"}, 1},
		{"nothing selected", "fail", []string{"-since", "HEAD"}, 0},
		{"a bad value of a vxtest flag", "pass", []string{"-all", "-format", "bogus"}, 2},
		{"a bad memory size", "pass", []string{"-all", "-memory", "lots"}, 2},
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
