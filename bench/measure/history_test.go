package measure_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/bench/measure"
)

func sampleRow(tool string) measure.Row {
	med, n, base, ratio := 0.1215, 10, "vlint", 19.4
	return measure.Row{Date: "2026-11-22", Session: "s1", Tool: tool, Corpus: "prometheus", Rules: []string{"doc-comment"}, Mode: "warm", Runs: &n, MedianS: &med, BaselineTool: &base, Ratio: &ratio, RatioCI95: &[2]float64{14.1, 26.5}, Source: "vxbench compare"}
}

func TestAppendHistoryKeepsExistingBytesAndAddsOneLinePerRow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	old := "{\"kept\":true}\n"
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := measure.AppendHistory(path, sampleRow("vxlint"), sampleRow("vlint")); err != nil {
		t.Fatal(err)
	}
	if err := measure.AppendHistory(path, sampleRow("vxfmt")); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if !bytes.HasPrefix(raw, []byte(old)) {
		t.Fatalf("existing line rewritten: %q", raw)
	}
	if lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n"); len(lines) != 4 {
		t.Fatalf("lines = %d, want 4", len(lines))
	}
}

func TestAppendHistoryWritesTheDocumentedKeysWithNullForUnknowns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	r := measure.Row{Date: "2026-11-22", Session: "s", Tool: "vxlint", Corpus: "cobra", Mode: "cold", Source: "backfill"}
	if err := measure.AppendHistory(path, r); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for k := range got {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := []string{"baseline_tool", "ci95", "corpus", "corpus_commit", "cpu_s", "date", "findings", "median_s", "min_s", "mode", "note", "ratio", "ratio_ci95", "rss_mb", "rules", "runs", "session", "source", "tool", "tool_version", "vxlint_commit", "vxlint_version"}
	if !slices.Equal(keys, want) {
		t.Fatalf("keys = %v", keys)
	}
	for _, k := range []string{"baseline_tool", "ci95", "ratio", "ratio_ci95", "median_s", "runs"} {
		if got[k] != nil {
			t.Errorf("%s = %v, want null", k, got[k])
		}
	}
	if rules, ok := got["rules"].([]any); !ok || len(rules) != 0 {
		t.Errorf("rules = %v, want []", got["rules"])
	}
}

func TestAppendHistoryRejectsInvalidRowsAndWritesNothing(t *testing.T) {
	bad := map[string]func(*measure.Row){
		"date":     func(r *measure.Row) { r.Date = "22/11/2026" },
		"mode":     func(r *measure.Row) { r.Mode = "hot" },
		"source":   func(r *measure.Row) { r.Source = "by hand" },
		"session":  func(r *measure.Row) { r.Session = "" },
		"interval": func(r *measure.Row) { r.RatioCI95 = &[2]float64{2, 1} },
		"p value":  func(r *measure.Row) { p := 1.5; r.PValue = &p },
		"baseline": func(r *measure.Row) { r.BaselineTool = nil },
	}
	for name, mutate := range bad {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "history.jsonl")
			r := sampleRow("vxlint")
			mutate(&r)
			if err := measure.AppendHistory(path, sampleRow("vlint"), r); err == nil {
				t.Fatal("want an error")
			}
			if _, err := os.Stat(path); err == nil {
				t.Fatal("file created for an invalid batch")
			}
		})
	}
}

func TestCommittedHistoryDecodesStrictlyAndEveryRowIsValid(t *testing.T) {
	f, err := os.Open(filepath.Join("..", "..", "docs", "benchmarks", "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	n := 0
	for dec.More() {
		var r measure.Row
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("row %d: %v", n+1, err)
		}
		if err := r.Validate(); err != nil {
			t.Fatalf("row %d: %v", n+1, err)
		}
		n++
	}
	if n == 0 {
		t.Fatal("history.jsonl is empty")
	}
}
