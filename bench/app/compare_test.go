package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerdictNamesTheWinnerAndTheInterval(t *testing.T) {
	for _, c := range []struct {
		ratio, lo, hi, p float64
		want             string
	}{
		{15.3, 14.2, 16.1, 0.0001, "A faster: ratio 15.3x, 95% CI [14.2, 16.1], p < 0.001"},
		{0.5, 0.4, 0.6, 0.004, "B faster: ratio 2.0x, 95% CI [1.7, 2.5], p = 0.004"},
		{1.1, 0.9, 1.3, 0.4, "no significant difference (ratio 1.10x, 95% CI [0.90, 1.30], p = 0.400)"},
		{1.4, 0.95, 1.9, 0.01, "no significant difference (ratio 1.40x, 95% CI [0.95, 1.90], p = 0.010)"},
		{3.0, 2.0, 4.0, 0.2, "no significant difference (ratio 3.00x, 95% CI [2.00, 4.00], p = 0.200)"},
	} {
		if got := verdict("faster", c.ratio, c.lo, c.hi, c.p); got != c.want {
			t.Errorf("verdict(%v) = %q, want %q", c, got, c.want)
		}
	}
}

func TestCompareInterleavesAndReportsEveryMetric(t *testing.T) {
	tsv := filepath.Join(t.TempDir(), "raw.tsv")
	var out, errOut bytes.Buffer
	args := []string{"compare", "-runs", "6", "-warmup", "1", "-cpus", "", "-memory", "", "-a", "sleep 0.1", "-b", "true", "-out", tsv}
	if err := Bench(args, &out, &errOut); err != nil {
		t.Fatalf("%v\n%s", err, errOut.String())
	}
	for _, want := range []string{"wall_s", "cpu_s", "maxrss_kib", "wall_s: ", "cpu_s: ", "95% CI"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
	raw, err := os.ReadFile(tsv)
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		order = append(order, strings.Split(line, "\t")[1])
	}
	if got := strings.Join(order, ""); got != "ABABABABABAB" {
		t.Errorf("run order %q, want ABAB interleaving", got)
	}
}

func TestCompareRejectsBadInvocations(t *testing.T) {
	for _, args := range [][]string{
		{"compare", "-b", "true"},
		{"compare", "-a", "true", "-b", "true", "-runs", "0"},
		{"compare", "-a", "true", "-b", "true", "-resamples", "100"},
		{"compare", "-a", "true", "-b", "true", "-ok-exit", "x"},
	} {
		if err := Bench(args, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
			t.Errorf("%v: no error", args)
		}
	}
}

func TestCompareResetsBeforeEveryRunOfItsSide(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "resets")
	hist := filepath.Join(dir, "history.jsonl")
	var out, errOut bytes.Buffer
	args := []string{"compare", "-runs", "3", "-warmup", "1", "-cpus", "", "-memory", "", "-dir", dir, "-a", "true", "-b", "true", "-reset-a", "touch " + log + ".x", "-findings", "7", "-history", hist, "-session", "t"}
	if err := Bench(args, &out, &errOut); err != nil {
		t.Fatalf("%v\n%s", err, errOut.String())
	}
	if _, err := os.Stat(log + ".x"); err != nil {
		t.Errorf("reset-a did not run: %v", err)
	}
	raw, err := os.ReadFile(hist)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(raw), `"findings":7`); got != 2 {
		t.Errorf("findings recorded on %d rows, want 2:\n%s", got, raw)
	}
}
