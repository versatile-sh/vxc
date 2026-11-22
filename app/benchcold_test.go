package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/go-versatile/app"
)

func TestBenchResetsBeforeEveryColdRunAndLabelsTheCount(t *testing.T) {
	dir := t.TempDir()
	suite := benchSuite(t, dir, `{"name":"s","dir":".","warmup":1,"runs":2,"commands":[{"name":"c","cold_runs":3,"reset_cmd":["sh","-c","echo x >> resets"],"argv":["sh","-c","true"]}]}`)
	var out, errOut bytes.Buffer
	if err := app.Bench([]string{"run", suite}, &out, &errOut); err != nil {
		t.Fatalf("%v\n%s", err, errOut.String())
	}
	resets, err := os.ReadFile(filepath.Join(dir, "resets"))
	if err != nil || strings.Count(string(resets), "x") != 3 {
		t.Fatalf("resets = %q, %v, want one per cold run", resets, err)
	}
	for _, label := range []string{"\tcold1\t", "\tcold2\t", "\tcold3\t", "\t-1\t", "\t0\t", "\t1\t"} {
		if !strings.Contains(out.String(), label) {
			t.Fatalf("missing run %q:\n%s", label, out.String())
		}
	}
	if !strings.Contains(errOut.String(), "cold_n=3") || !strings.Contains(errOut.String(), "cold median") || !strings.Contains(errOut.String(), "n=3") {
		t.Fatalf("summary:\n%s", errOut.String())
	}
}

func TestBenchResetCommandFailureStopsTheCommand(t *testing.T) {
	suite := benchSuite(t, t.TempDir(), `{"name":"s","dir":".","runs":1,"commands":[{"name":"c","reset_cmd":["sh","-c","exit 4"],"argv":["true"]}]}`)
	err := app.Bench([]string{"run", suite}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "reset_cmd") {
		t.Fatalf("err = %v, want a reset_cmd failure", err)
	}
}

func TestBenchWithoutColdRunsReportsTheWarmUpAsTheOneColdRun(t *testing.T) {
	suite := benchSuite(t, t.TempDir(), `{"name":"s","dir":".","warmup":1,"runs":1,"commands":[{"name":"c","reset":["nothing"],"argv":["true"]}]}`)
	var errOut bytes.Buffer
	if err := app.Bench([]string{"run", suite}, &bytes.Buffer{}, &errOut); err != nil || !strings.Contains(errOut.String(), "cold_n=1") {
		t.Fatalf("err=%v\n%s", err, errOut.String())
	}
}
