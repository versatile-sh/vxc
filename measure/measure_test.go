package measure_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/go-versatile-lint/measure"
)

const childEnv = "GVL_MEASURE_CHILD"

func TestMain(m *testing.M) {
	if mode := os.Getenv(childEnv); mode != "" {
		child(mode)
	}
	os.Exit(m.Run())
}

func child(mode string) {
	switch mode {
	case "alloc":
		buf := make([]byte, 64<<20)
		for i := range buf {
			buf[i] = byte(i)
		}
		fmt.Println("allocated", len(buf))
		os.Exit(0)
	case "fail":
		fmt.Println("failing")
		os.Exit(3)
	}
	os.Exit(99)
}

func TestRunReportsOutputExitCPUAndPeakMemory(t *testing.T) {
	var out bytes.Buffer
	s, err := measure.Run(t.Context(), time.Now, t.TempDir(), []string{childEnv + "=alloc"}, &out, os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if s.Exit != 0 || !strings.Contains(out.String(), "allocated") {
		t.Fatalf("exit=%d out=%q", s.Exit, out.String())
	}
	if s.MaxRSSKiB < 64<<10 {
		t.Fatalf("peak RSS %d KiB is below the 64 MiB the child touched", s.MaxRSSKiB)
	}
	if s.Wall <= 0 || s.User+s.Sys <= 0 {
		t.Fatalf("wall=%v cpu=%v", s.Wall, s.User+s.Sys)
	}
}

func TestRunReturnsTheExitCodeOfAFailingCommand(t *testing.T) {
	s, err := measure.Run(t.Context(), time.Now, t.TempDir(), []string{childEnv + "=fail"}, &bytes.Buffer{}, os.Args[0])
	if err != nil || s.Exit != 3 {
		t.Fatalf("exit=%d err=%v, want 3 and no error", s.Exit, err)
	}
}

func TestRunFailsWhenTheCommandCannotStart(t *testing.T) {
	if _, err := measure.Run(t.Context(), time.Now, t.TempDir(), nil, &bytes.Buffer{}, filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Fatal("no error for a missing binary")
	}
	if _, err := measure.Run(t.Context(), time.Now, t.TempDir(), nil, &bytes.Buffer{}); err == nil {
		t.Fatal("no error for an empty command")
	}
}

func TestSummarizeTakesMediansAndTheMinimum(t *testing.T) {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	got := measure.Summarize([]measure.Sample{
		{Wall: ms(30), User: ms(10), MaxRSSKiB: 300},
		{Wall: ms(10), User: ms(30), MaxRSSKiB: 100},
		{Wall: ms(20), User: ms(20), MaxRSSKiB: 200},
		{Wall: ms(40), User: ms(40), MaxRSSKiB: 400},
	})
	want := measure.Summary{Runs: 4, WallMedian: ms(25), WallMin: ms(10), CPUMedian: ms(25), RSSMedian: 250}
	if got != want {
		t.Fatalf("Summarize = %+v, want %+v", got, want)
	}
	if (measure.Summarize(nil) != measure.Summary{}) {
		t.Fatal("Summarize(nil) is not the zero summary")
	}
}

func TestLoadSuiteExpandsTheEnvironmentAndResolvesDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GVL_TEST_TOOL", "/opt/tool")
	path := filepath.Join(dir, "s.json")
	body := `{"name":"s","dir":"corpus","cpus":"0-3","nice":19,"warmup":1,"runs":5,"commands":[{"name":"a","argv":["${GVL_TEST_TOOL}","x"]}]}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := measure.LoadSuite(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Dir != filepath.Join(dir, "corpus") || s.Commands[0].Argv[0] != "/opt/tool" {
		t.Fatalf("dir=%s argv=%v", s.Dir, s.Commands[0].Argv)
	}
	if got, want := s.Wrap([]string{"tool"}), []string{"taskset", "-c", "0-3", "nice", "-n", "19", "tool"}; !slices.Equal(got, want) {
		t.Fatalf("Wrap = %v, want %v", got, want)
	}
}

func TestLoadSuiteRejectsAnEmptySuite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(path, []byte(`{"name":"s","runs":0}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := measure.LoadSuite(path); err == nil {
		t.Fatal("no error for a suite without commands")
	}
}
