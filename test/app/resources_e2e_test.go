package app_test

import (
	"slices"
	"strings"
	"testing"
)

var threads = map[string]string{
	"go.mod":      "module example.com/t\n\ngo 1.22\n",
	"t/t.go":      "package t\n",
	"t/t_test.go": "package t\n\nimport (\n\t\"os\"\n\t\"runtime\"\n\t\"testing\"\n)\n\nfunc TestProcs(t *testing.T) {\n\tif want := os.Getenv(\"WANT_PROCS\"); want != \"\" && want != \"1\" || want == \"1\" && runtime.GOMAXPROCS(0) != 1 {\n\t\tt.Fatal(runtime.GOMAXPROCS(0))\n\t}\n}\n",
	"u/u.go":      "package u\n",
	"u/u_test.go": "package u\n\nimport \"testing\"\n\nfunc TestU(t *testing.T) {}\n",
	"v/v.go":      "package v\n",
	"v/v_test.go": "package v\n\nimport \"testing\"\n\nfunc TestV(t *testing.T) {}\n",
}

func TestThreadsReachTheTestBinaries(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, threads)
	t.Setenv("WANT_PROCS", "1")
	for _, cache := range [][]string{nil, {"-no-cache"}} {
		args := append(append([]string{"-all"}, cache...), "-threads", "1", "--", "-count=1")
		if code, out, errOut := run(t, dir, args...); code != 0 {
			t.Fatalf("%v: code %d out %q err %q", cache, code, out, errOut)
		}
	}
}

func TestShardsSplitThePackages(t *testing.T) {
	env(t)
	dir := t.TempDir()
	write(t, dir, threads)
	var ran []string
	for _, s := range []string{"1/2", "2/2"} {
		code, out, errOut := run(t, dir, "-all", "-no-cache", "-shard", s, "--", "-count=1")
		if code != 0 || !strings.Contains(errOut, "shard "+s) {
			t.Fatalf("%s: code %d out %q err %q", s, code, out, errOut)
		}
		for line := range strings.SplitSeq(out, "\n") {
			if f := strings.Fields(line); len(f) > 1 && f[0] == "ok" {
				ran = append(ran, f[1])
			}
		}
	}
	slices.Sort(ran)
	if !slices.Equal(ran, []string{"example.com/t/t", "example.com/t/u", "example.com/t/v"}) {
		t.Fatalf("shards ran %v", ran)
	}
}
