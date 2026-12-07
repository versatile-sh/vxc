package measure_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/bench/measure"
)

const childEnv = "VX_MEASURE_CHILD"

func TestMain(m *testing.M) {
	if mode := os.Getenv(childEnv); mode != "" {
		child(mode)
	}
	os.Exit(m.Run())
}

func child(mode string) {
	switch mode {
	case "alloc", "hold":
		buf := make([]byte, 64<<20)
		for i := range buf {
			buf[i] = byte(i)
		}
		fmt.Println("allocated", len(buf))
		if mode == "hold" {
			time.Sleep(300 * time.Millisecond)
		}
		os.Exit(0)
	case "pair":
		var cs []*exec.Cmd
		for range 2 {
			c := exec.Command(os.Args[0])
			c.Env = append(os.Environ(), childEnv+"=hold")
			if c.Start() != nil {
				os.Exit(98)
			}
			cs = append(cs, c)
		}
		for _, c := range cs {
			_ = c.Wait()
		}
		os.Exit(0)
	case "spawn":
		c := exec.Command("sleep", "60")
		if err := c.Start(); err != nil {
			os.Exit(98)
		}
		os.WriteFile(os.Getenv(childEnv+"_PID"), []byte(strconv.Itoa(c.Process.Pid)), 0o600)
		time.Sleep(time.Minute)
		os.Exit(0)
	case "fail":
		fmt.Println("failing")
		os.Exit(3)
	case "env":
		fmt.Println(strings.Join(os.Environ(), "\n"))
		os.Exit(0)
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

func TestRunAddsUpTheMemoryOfTheProcessTree(t *testing.T) {
	s, err := measure.Run(t.Context(), time.Now, t.TempDir(), []string{childEnv + "=pair"}, &bytes.Buffer{}, os.Args[0])
	if err != nil || s.Exit != 0 {
		t.Fatalf("run: %v, exit %d", err, s.Exit)
	}
	if s.MaxRSSKiB < 64<<10 || s.TreeRSSKiB < s.MaxRSSKiB+32<<10 {
		t.Fatalf("largest process %d KiB, tree %d KiB; want the tree near the sum of two 64 MiB children", s.MaxRSSKiB, s.TreeRSSKiB)
	}
}

func TestRunIsolatedPassesOnlyTheGivenEnv(t *testing.T) {
	t.Setenv("VX_MEASURE_INHERITED", "1")
	var out bytes.Buffer
	if _, err := measure.RunIsolated(t.Context(), time.Now, t.TempDir(), []string{childEnv + "=env"}, &out, &out, os.Args[0]); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != childEnv+"=env" {
		t.Fatalf("child env %q, want only %s=env", got, childEnv)
	}
	out.Reset()
	if _, err := measure.RunSplit(t.Context(), time.Now, t.TempDir(), []string{childEnv + "=env"}, &out, &out, os.Args[0]); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "VX_MEASURE_INHERITED=1") {
		t.Fatalf("RunSplit did not inherit the environment: %q", out.String())
	}
}

func TestRunSplitKeepsStdoutApartFromStderr(t *testing.T) {
	var stdout, stderr bytes.Buffer
	s, err := measure.RunSplit(t.Context(), time.Now, t.TempDir(), []string{childEnv + "=fail"}, &stdout, &stderr, os.Args[0])
	if err != nil || s.Exit != 3 {
		t.Fatalf("exit=%d err=%v, want 3 and no error", s.Exit, err)
	}
	if !strings.Contains(stdout.String(), "failing") || stderr.Len() != 0 {
		t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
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
	t.Setenv("VX_TEST_TOOL", "/opt/tool")
	path := filepath.Join(dir, "s.json")
	body := `{"name":"s","dir":"corpus","cpus":"0-3","nice":19,"warmup":1,"runs":5,"commands":[{"name":"a","argv":["${VX_TEST_TOOL}","x"]}]}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := measure.LoadSuite(path, os.LookupEnv)
	if err != nil {
		t.Fatal(err)
	}
	if s.Dir != filepath.Join(dir, "corpus") || s.Commands[0].Argv[0] != "/opt/tool" {
		t.Fatalf("dir=%s argv=%v", s.Dir, s.Commands[0].Argv)
	}
	if got, want := s.Wrap("0-3", []string{"tool"}), []string{"taskset", "-c", "0-3", "nice", "-n", "19", "tool"}; !slices.Equal(got, want) {
		t.Fatalf("Wrap = %v, want %v", got, want)
	}
	s.Memory = "8G"
	if got := s.Wrap("0", []string{"tool"}); got[0] != "systemd-run" || !slices.Contains(got, "MemoryMax=8G") || got[len(got)-1] != "tool" {
		t.Fatalf("Wrap with memory = %v", got)
	}
	if got := s.Sets(); !slices.Equal(got, []string{"0-3"}) {
		t.Fatalf("Sets = %v", got)
	}
}

func TestLoadSuiteRejectsAnEmptySuite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(path, []byte(`{"name":"s","runs":0}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := measure.LoadSuite(path, os.LookupEnv); err == nil {
		t.Fatal("no error for a suite without commands")
	}
}

func TestThreadsCountsATasksetList(t *testing.T) {
	for in, want := range map[string]int{"0": 1, "0-1": 2, "0-3": 4, "0,2,4-5": 4, "": 0, "x": 0} {
		if got := measure.Threads(in); got != want {
			t.Errorf("Threads(%q) = %d, want %d", in, got, want)
		}
	}
}

func alive(pid int) bool {
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	_, rest, _ := strings.Cut(string(raw), ") ")
	return !strings.HasPrefix(rest, "Z")
}

func TestRunKillsTheWholeProcessGroupOnTimeout(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	ctx, cancel := context.WithTimeout(t.Context(), 1500*time.Millisecond)
	defer cancel()
	if _, err := measure.Run(ctx, time.Now, t.TempDir(), []string{childEnv + "=spawn", childEnv + "_PID=" + pidFile}, &bytes.Buffer{}, os.Args[0]); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("the child never started its grandchild: %v", err)
	}
	pid, err := strconv.Atoi(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	for range 40 {
		if !alive(pid) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("grandchild %d outlived the timeout", pid)
}
