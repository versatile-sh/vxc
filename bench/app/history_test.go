package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/bench/measure"
)

func historyLines(t *testing.T, path string) []map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var row map[string]any
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		rows = append(rows, row)
	}
	return rows
}

func TestRunAppendsHistoryRowsWithTheBaselineRatioAndKeepsOlderLines(t *testing.T) {
	dir := t.TempDir()
	suite := filepath.Join(dir, "suite.json")
	body := `{"name":"demo","corpus":"tiny","corpus_commit":"abc1234","version":"9.9","dir":".","warmup":0,"runs":3,"commands":[
	  {"name":"slow","argv":["sleep","0.05"]},
	  {"name":"fast","argv":["true"],"baseline":"slow","rules":["doc-comment"],"version":"1.2.3"}]}`
	if err := os.WriteFile(suite, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	hist := filepath.Join(dir, "history.jsonl")
	if err := os.WriteFile(hist, []byte("{\"old\":1}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"run", "-history", hist, "-session", "s-test", "-note", "unit", suite}
	if err := Bench(args, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	rows := historyLines(t, hist)
	if len(rows) != 3 || rows[0]["old"] != float64(1) {
		t.Fatalf("rows = %v", rows)
	}
	slow, fast := rows[1], rows[2]
	if slow["tool"] != "slow" || slow["baseline_tool"] != nil || slow["tool_version"] != "9.9" || slow["corpus"] != "tiny" || slow["corpus_commit"] != "abc1234" {
		t.Errorf("slow row = %v", slow)
	}
	if fast["baseline_tool"] != "slow" || fast["tool_version"] != "1.2.3" || fast["session"] != "s-test" || fast["source"] != "vxbench run" {
		t.Errorf("fast row = %v", fast)
	}
	baseMedian, _ := slow["median_s"].(float64)
	toolMedian, _ := fast["median_s"].(float64)
	want := measure.Round4(baseMedian / toolMedian)
	if got, _ := fast["ratio"].(float64); got != want {
		t.Errorf("ratio = %v, want the baseline median over the tool median = %v", fast["ratio"], want)
	}
}

func TestCompareAppendsABaselineRowAndATooledRowWithTheRatioInterval(t *testing.T) {
	hist := filepath.Join(t.TempDir(), "history.jsonl")
	args := []string{"compare", "-runs", "6", "-warmup", "1", "-cpus", "", "-memory", "", "-a", "sleep 0.1", "-b", "true", "-corpus", "tiny", "-rules", "doc-comment,adr-ref", "-session", "s-cmp", "-mode", "cold", "-history", hist}
	if err := Bench(args, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	rows := historyLines(t, hist)
	if len(rows) != 2 || rows[0]["tool"] != "sleep" || rows[1]["tool"] != "true" {
		t.Fatalf("rows = %v", rows)
	}
	if rows[0]["ratio"] != nil || rows[1]["baseline_tool"] != "sleep" || rows[1]["source"] != "vxbench compare" {
		t.Errorf("rows = %v", rows)
	}
	ci, ok := rows[1]["ratio_ci95"].([]any)
	if !ok || len(ci) != 2 || ci[0].(float64) > rows[1]["ratio"].(float64) || ci[1].(float64) < rows[1]["ratio"].(float64) {
		t.Errorf("ratio %v outside ci %v", rows[1]["ratio"], rows[1]["ratio_ci95"])
	}
	if rules, _ := rows[0]["rules"].([]any); len(rules) != 2 {
		t.Errorf("rules = %v", rows[0]["rules"])
	}
	if p, ok := rows[1]["p_value"].(float64); !ok || p <= 0 || p > 1 || rows[0]["p_value"] != nil || rows[1]["mode"] != "cold" {
		t.Errorf("p = %v on the tooled row, %v on the baseline, mode %v", rows[1]["p_value"], rows[0]["p_value"], rows[1]["mode"])
	}
	for i, r := range rows {
		if ci, ok := r["ci95"].([]any); !ok || len(ci) != 2 || ci[0].(float64) > r["median_s"].(float64) || ci[1].(float64) < r["median_s"].(float64) {
			t.Errorf("row %d: median %v outside ci95 %v", i, r["median_s"], r["ci95"])
		}
	}
}

func fixedSamples(walls ...time.Duration) []measure.Sample {
	out := make([]measure.Sample, len(walls))
	for i, w := range walls {
		out[i] = measure.Sample{Wall: w, MaxRSSKiB: 1024}
	}
	return out
}

func TestCompareRowsCarryTheSignificanceOfFixedSamples(t *testing.T) {
	ms := time.Millisecond
	hist := filepath.Join(t.TempDir(), "history.jsonl")
	slow := fixedSamples(100*ms, 101*ms, 102*ms, 103*ms, 104*ms, 105*ms)
	fast := fixedSamples(1*ms, 2*ms, 3*ms, 4*ms, 5*ms, 6*ms)
	h := historyFlags{file: hist, session: "s-fixed"}
	meta := compareMeta{dir: t.TempDir(), corpus: "tiny", mode: "cold", resamples: 10000, seed: 1, findings: -1}
	if err := h.appendCompare([2][]measure.Sample{slow, fast}, [2][]string{{"sleep"}, {"true"}}, meta); err != nil {
		t.Fatal(err)
	}
	rows := historyLines(t, hist)
	if len(rows) != 2 {
		t.Fatalf("rows = %v", rows)
	}
	p, ok := rows[1]["p_value"].(float64)
	if !ok || p <= 0 || p > 0.01 || rows[0]["p_value"] != nil {
		t.Errorf("p = %v on the tooled row, %v on the baseline", rows[1]["p_value"], rows[0]["p_value"])
	}
	if r, _ := rows[1]["ratio"].(float64); r < 20 || r > 100 {
		t.Errorf("ratio = %v, want the baseline median over the tooled median", rows[1]["ratio"])
	}
	same := fixedSamples(10*ms, 11*ms, 12*ms, 13*ms, 14*ms, 15*ms)
	if err := h.appendCompare([2][]measure.Sample{same, same}, [2][]string{{"sleep"}, {"true"}}, meta); err != nil {
		t.Fatal(err)
	}
	if p, _ := historyLines(t, hist)[3]["p_value"].(float64); p < 0.5 {
		t.Errorf("p = %v for identical samples, want no significance", p)
	}
}

func TestCompareWritesColdRowsWhenAsked(t *testing.T) {
	hist := filepath.Join(t.TempDir(), "history.jsonl")
	args := []string{"compare", "-runs", "2", "-warmup", "0", "-cpus", "", "-memory", "", "-a", "true", "-b", "true", "-mode", "cold", "-session", "s-cold", "-history", hist}
	if err := Bench(args, &bytes.Buffer{}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	for _, r := range historyLines(t, hist) {
		if r["mode"] != "cold" {
			t.Errorf("mode = %v, want cold", r["mode"])
		}
	}
	if err := Bench([]string{"compare", "-a", "true", "-b", "true", "-mode", "hot"}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Error("compare accepted -mode hot")
	}
}
