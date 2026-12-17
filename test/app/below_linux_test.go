package app_test

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func priorities(stop <-chan struct{}) map[string]map[int]int {
	seen := map[string]map[int]int{}
	for {
		parent, nice, name := map[int]int{}, map[int]int{}, map[int]string{}
		stats, _ := filepath.Glob("/proc/[0-9]*/stat")
		for _, file := range stats {
			raw, err := os.ReadFile(file)
			open, end := strings.Index(string(raw), "("), strings.LastIndex(string(raw), ")")
			if err != nil || open < 0 || end < open {
				continue
			}
			f := strings.Fields(string(raw[end+1:]))
			pid, _ := strconv.Atoi(strings.TrimSpace(string(raw[:open])))
			parent[pid], _ = strconv.Atoi(f[1])
			nice[pid], _ = strconv.Atoi(f[16])
			name[pid] = string(raw[open+1 : end])
		}
		for pid, n := range name {
			if !slices.Contains([]string{"compile", "link", "vet"}, n) {
				continue
			}
			for up := pid; up > 1; up = parent[up] {
				if up == os.Getpid() {
					if seen[n] == nil {
						seen[n] = map[int]int{}
					}
					seen[n][nice[pid]]++
					break
				}
			}
		}
		select {
		case <-stop:
			return seen
		case <-time.After(2 * time.Millisecond):
		}
	}
}

func TestBuildsRunBelowTheTestsOfARun(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), "nice").Output()
	if err != nil {
		t.Fatal(err)
	}
	own, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n"}
	for i := range 6 {
		files[fmt.Sprintf("p%d/p.go", i)] = fmt.Sprintf("package p%d\n\nimport \"net/http\"\n\nvar OK = http.StatusOK\n", i)
		files[fmt.Sprintf("p%d/p_test.go", i)] = fmt.Sprintf("package p%d\n\nimport (\n\t\"os/exec\"\n\t\"syscall\"\n\t\"testing\"\n)\n\nfunc TestP(t *testing.T) {\n\tfor _, own := range []bool{false, true} {\n\t\tcmd := exec.Command(\"nice\")\n\t\tcmd.SysProcAttr = &syscall.SysProcAttr{Setsid: own}\n\t\tout, err := cmd.Output()\n\t\tt.Logf(\"test at %%s %%v\", out, err)\n\t}\n}\n", i)
	}
	dir := coverRepo(t, files)
	for _, build := range []string{"scheduled", "go"} {
		t.Run(build, func(t *testing.T) {
			freshVxtestCaches(t)
			t.Setenv("GOCACHE", t.TempDir())
			stop := make(chan struct{})
			var seen map[string]map[int]int
			var wg sync.WaitGroup
			wg.Go(func() { seen = priorities(stop) })
			code, out, errOut := run(t, dir, "-all", "-build", build, "-cache", t.TempDir(), "./...", "--", "-v", "-count=1")
			close(stop)
			wg.Wait()
			if n := strings.Count(out, fmt.Sprintf("test at %d\n", own)); code != 0 || n != 12 {
				t.Errorf("code %d, %d of 12 tests and their children at %d\n%s%s", code, n, own, out, errOut)
			}
			for _, tool := range []string{"compile", "link"} {
				if at := slices.Collect(maps.Keys(seen[tool])); !slices.Equal(at, []int{min(19, own+10)}) {
					t.Errorf("%s ran at %v, want only %d (%v)", tool, at, min(19, own+10), seen)
				}
			}
			if at := slices.Collect(maps.Keys(seen["vet"])); len(at) > 0 && !slices.Equal(at, []int{min(19, own+10)}) {
				t.Errorf("vet ran at %v", at)
			}
		})
	}
}
