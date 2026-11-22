package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/bench/measure"
)

func TestWorkIgnoresTheCorpusPathAndTheLineOrder(t *testing.T) {
	a := workOf([]byte("/c/b.go:1: x\n/c/a.go:2: y\n"), "/c", 1)
	b := workOf([]byte("a.go:2: y\nb.go:1: x\n"), "/elsewhere", 1)
	if a != b || a.OutputLines != 2 || a.Exit != 1 {
		t.Fatalf("a = %+v, b = %+v", a, b)
	}
	if workOf(nil, "/c", 0).OutputLines != 0 {
		t.Fatal("empty output counted as a line")
	}
}

func TestDriftComparesWorkAlwaysAndInstructionsOnlyForTheSameBinary(t *testing.T) {
	instr := func(v float64) *float64 { return &v }
	w := measure.Work{Exit: 1, OutputLines: 3, OutputSHA256: "h"}
	rec := measure.Record{ID: "r", Row: measure.Row{BinarySHA256: "b1", CorpusTree: "t", Instructions: instr(1000), Work: &w}}
	got := measure.Row{BinarySHA256: "b1", CorpusTree: "t", Instructions: instr(1005), Work: &w}
	if d := drift(rec, got, Scenario{}, false); len(d) != 0 {
		t.Fatalf("0.5%% drift flagged: %v", d)
	}
	got.Instructions = instr(1020)
	if d := drift(rec, got, Scenario{}, false); len(d) != 1 || !strings.Contains(d[0], "instructions") {
		t.Fatalf("2%% drift not flagged: %v", d)
	}
	if d := drift(rec, got, Scenario{}, true); len(d) != 0 {
		t.Fatalf("work-only compared instructions: %v", d)
	}
	other := measure.Work{Exit: 1, OutputLines: 4, OutputSHA256: "g"}
	got.Work, got.BinarySHA256 = &other, "b2"
	if d := drift(rec, got, Scenario{}, false); len(d) != 2 || !strings.Contains(d[1], "not the same version") {
		t.Fatalf("got %v", d)
	}
}

func TestScenarioFileNeedsPinnedCorporaAndUniqueIDs(t *testing.T) {
	root := t.TempDir()
	write := func(body string) {
		path := filepath.Join(root, scenarioFile)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"corpora":{"c":{"commit":"abc"}},"scenarios":[{"id":"a","corpus":"c","argv":["x"],"runs":1,"cpus":"1","cache":{"result":"none"},"reset":["r"]},{"id":"a","corpus":"c","argv":["x"],"runs":1,"cpus":"1","cache":{"result":"none"},"reset":["r"]}]}`)
	if _, err := loadScenarios(root); err == nil || !strings.Contains(err.Error(), "twice") {
		t.Fatalf("duplicate id: %v", err)
	}
	write(`{"corpora":{},"scenarios":[{"id":"a","corpus":"c","argv":["x"],"runs":1,"cpus":"1","cache":{"result":"none"},"reset":["r"]}]}`)
	if _, err := loadScenarios(root); err == nil || !strings.Contains(err.Error(), "no pinned commit") {
		t.Fatalf("unpinned corpus: %v", err)
	}
}

func TestVerifyPicksTheLatestRecordOfEachScenario(t *testing.T) {
	all := Scenarios{Scenarios: []Scenario{{ID: "a", Tags: []string{"fast"}}, {ID: "b"}}}
	recs := []measure.Record{
		{ID: "1", Row: measure.Row{V: 2, Scenario: "a", VxlintCommit: "aaaaaaa1"}},
		{ID: "2", Row: measure.Row{V: 2, Scenario: "a", VxlintCommit: "bbbbbbb2"}},
		{ID: "3", Row: measure.Row{V: 2, Scenario: "b", VxlintCommit: "aaaaaaa1"}},
		{ID: "4", Row: measure.Row{Scenario: "a"}},
	}
	ids := func(rs []measure.Record) string {
		var out []string
		for _, r := range rs {
			out = append(out, r.ID)
		}
		return strings.Join(out, ",")
	}
	if got := ids(verifyTargets(recs, nil, []string{"fast"}, all)); got != "2" {
		t.Fatalf("by tag: %s", got)
	}
	if got := ids(verifyTargets(recs, []string{"aaaaaaa"}, nil, all)); got != "1,3" {
		t.Fatalf("by commit: %s", got)
	}
}

func TestCacheStateIsEnforcedPerSideAndAcrossAPair(t *testing.T) {
	peer := Scenario{ID: "p", Corpus: "c", Mode: "warm", Argv: []string{"golangci-lint"}, Cache: CacheState{Result: "none", Build: "warm"}, Reset: []string{"{cache}/lint"}, Prime: []string{"golangci-lint"}}
	ours := Scenario{ID: "v", Corpus: "c", Mode: "warm", Argv: []string{"{vxc}", "lint", "-no-cache"}, Build: map[string]string{"{vxc}": "./cmd/vxc"}, Cache: CacheState{Result: "none"}, Baseline: "p"}
	all := []Scenario{peer, ours}
	if err := checkCache(ours, all); err != nil {
		t.Fatalf("equal work rejected: %v", err)
	}
	cached := ours
	cached.Argv = []string{"{vxc}", "lint"}
	if err := checkCache(cached, all); err == nil || !strings.Contains(err.Error(), "-no-cache") {
		t.Fatalf("vxc without -no-cache accepted: %v", err)
	}
	cached.Cache, cached.Prime = CacheState{Result: "warm"}, []string{"{vxc}", "lint"}
	if err := checkCache(cached, all); err == nil || !strings.Contains(err.Error(), "not equal work") {
		t.Fatalf("cached side against an uncached baseline accepted: %v", err)
	}
	unreset := peer
	unreset.Reset = nil
	if err := checkCache(unreset, all); err == nil || !strings.Contains(err.Error(), "reset") {
		t.Fatalf("peer result cache never deleted accepted: %v", err)
	}
}
