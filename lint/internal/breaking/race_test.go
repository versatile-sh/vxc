package breaking_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func racyModule(t *testing.T) string {
	t.Helper()
	files := map[string]string{"go.mod": goMod, ".vxlint.yml": "rules:\n  nolint-unused: warn\n"}
	for i := range 240 {
		pkg := "p" + strconv.Itoa(i%24)
		body := "package " + pkg + "\n\nfunc Missing" + strconv.Itoa(i) + "() {}\n\nfunc Quiet" + strconv.Itoa(i) + "() {} //nolint:doc-comment\n\nfunc init() {}\n"
		files[pkg+"/f"+strconv.Itoa(i)+".go"] = body
	}
	return materialize(t, files)
}

func raceBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "vxlint-race")
	cmd := exec.CommandContext(t.Context(), "go", "build", "-race", "-o", bin, "../../cmd/vxlint")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestEverySchedulePrintsTheSameFindingsUnderTheRaceDetector(t *testing.T) {
	bin := raceBinary(t)
	dir := racyModule(t)
	want := runBinary(t, bin, dir, nil, "-no-cache", "-workers", "1", ".")
	if want.exit != 1 || strings.Count(want.stdout, "\n") < 480 || strings.Contains(want.stderr, "DATA RACE") {
		t.Fatalf("baseline: exit=%d, %d lines\n%.400s", want.exit, strings.Count(want.stdout, "\n"), want.stderr)
	}
	var wg sync.WaitGroup
	for _, schedule := range []string{"pool", "batch", "shards", "perfile"} {
		for _, workers := range []string{"2", "7", "64"} {
			for _, parse := range []string{"-full-parse=false", "-full-parse=true"} {
				wg.Add(1)
				go func() {
					defer wg.Done()
					got := runBinary(t, bin, dir, nil, "-no-cache", "-schedule", schedule, "-workers", workers, parse, ".")
					if strings.Contains(got.stderr, "DATA RACE") {
						t.Errorf("%s/%s/%s: data race\n%.600s", schedule, workers, parse, got.stderr)
					}
					if got.exit != 1 || got.stdout != want.stdout {
						t.Errorf("%s/%s/%s: exit=%d, output differs from the single-worker run", schedule, workers, parse, got.exit)
					}
				}()
			}
		}
	}
	wg.Wait()
}
