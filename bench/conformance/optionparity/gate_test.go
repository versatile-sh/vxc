package optionparity

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/txtar"

	"github.com/versatile-sh/vxc/bench/conformance"
)

func TestEveryPointIsCoveredOrAllowlisted(t *testing.T) {
	inv, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cov, err := ReadCoverage("coverage.json")
	if err != nil {
		t.Fatal(err)
	}
	allow, err := ReadList("allowlist.txt")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, e := range allow {
		id := e.Linter + " " + e.Key
		if listed[id] {
			t.Errorf("allowlist.txt lists %s twice", id)
		}
		listed[id] = true
	}
	known := map[string]bool{}
	for _, l := range inv.Linters {
		for _, p := range l.Points {
			id := l.Name + " " + p.ID
			known[id] = true
			st, covered := cov[l.Name][p.ID]
			switch {
			case covered && listed[id]:
				t.Errorf("%s is covered by %s: delete its line from allowlist.txt", id, st.Scenario)
			case !covered && !listed[id]:
				t.Errorf("%s is neither covered nor allowlisted: add a fixture or a probe value and run the recorder (go test ./conformance/optionparity -run Record -record -linters %s)", id, l.Name)
			}
			if covered {
				if _, err := os.Stat(filepath.Join("scenarios", filepath.FromSlash(st.Scenario)+".txtar")); err != nil {
					t.Errorf("%s: %v", id, err)
				}
			}
		}
	}
	for _, e := range allow {
		if !known[e.Linter+" "+e.Key] {
			t.Errorf("allowlist.txt lists %s %s, which is not in inventory.json", e.Linter, e.Key)
		}
	}
	for linter, points := range cov {
		for id := range points {
			if !known[linter+" "+id] {
				t.Errorf("coverage.json lists %s %s, which is not in inventory.json", linter, id)
			}
		}
	}
}

func TestRecordingsMatchVxlint(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs vxlint on every recording")
	}
	scenarios, err := conformance.Load("scenarios")
	if err != nil {
		t.Fatal(err)
	}
	failing, err := ReadList("known.txt")
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{}
	for _, e := range failing {
		expected[e.Linter+"/"+e.Key] = e.Reason
	}
	bin := buildVxlint(t)
	env := append(os.Environ(), "XDG_CACHE_HOME="+t.TempDir())
	side := conformance.Vxlint(env, bin)
	results := make([]string, len(scenarios))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, s := range scenarios {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			results[i] = replay(side, s)
		}()
	}
	wg.Wait()
	for i, s := range scenarios {
		reason, known := expected[s.Name]
		delete(expected, s.Name)
		switch {
		case results[i] != "" && !known:
			t.Errorf("%s: vxlint differs from golangci-lint (%s)\n%s", s.Name, s.Summary, results[i])
		case results[i] == "" && known:
			t.Errorf("%s now matches golangci-lint: delete its line from known.txt (%s)", s.Name, reason)
		}
	}
	for name := range expected {
		t.Errorf("known.txt lists %s, which is not a recording", name)
	}
}

func replay(side conformance.Side, s *conformance.Scenario) string {
	i := slices.IndexFunc(s.Files, func(f txtar.File) bool { return f.Name == RecordedFile })
	if i < 0 {
		return "no " + RecordedFile + " member"
	}
	want, err := parseRecorded(string(s.Files[i].Data))
	if err != nil {
		return err.Error()
	}
	dir, err := os.MkdirTemp("", "vxc-optionparity-")
	if err != nil {
		return err.Error()
	}
	defer os.RemoveAll(dir)
	if err := Materialise(dir, s.Files); err != nil {
		return err.Error()
	}
	got, err := side.Run(context.Background(), dir, s)
	if err != nil {
		return err.Error()
	}
	if got.Class == want.Class && slices.Equal(got.Lines, want.Lines) {
		return ""
	}
	return fmt.Sprintf("golangci-lint (%s):\n\t%s\nvxlint (%s):\n\t%s\n%s", want.Class, strings.Join(want.Lines, "\n\t"), got.Class, strings.Join(got.Lines, "\n\t"), got.Reason)
}

func parseRecorded(s string) (conformance.Observation, error) {
	head, rest, _ := strings.Cut(s, "\n")
	class, ok := strings.CutPrefix(head, "class: ")
	if !ok {
		return conformance.Observation{}, fmt.Errorf("%s does not start with a class line", RecordedFile)
	}
	o := conformance.Observation{Class: class}
	for l := range strings.SplitSeq(rest, "\n") {
		if l != "" {
			o.Lines = append(o.Lines, l)
		}
	}
	return o, nil
}

func buildVxlint(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "vxlint")
	cmd := exec.Command("go", "build", "-o", bin, "./lint/cmd/vxlint")
	cmd.Dir = filepath.Join("..", "..", "..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build vxlint: %v: %s", err, out)
	}
	return bin
}
