// Package measure runs a command and reads what the kernel accounted for it: wall time, CPU time and peak memory.
package measure

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"slices"
	"syscall"
	"time"

	"github.com/versatile-sh/vxc/kit/port"
)

const killGrace = 2 * time.Second

// Sample is one run: wall clock, user and system CPU, the peak resident set of the largest process in KiB, the peak
// sum over the process group sampled every 20 ms in KiB, and the exit code.
type Sample struct {
	Wall       time.Duration
	User       time.Duration
	Sys        time.Duration
	MaxRSSKiB  int64
	TreeRSSKiB int64
	Exit       int
}

// Run executes argv in dir until ctx ends, then kills its whole process group, timed with now, with env appended to the inherited environment, sending stdout and stderr to out.
func Run(ctx context.Context, now port.Clock, dir string, env []string, out io.Writer, argv ...string) (Sample, error) {
	return RunSplit(ctx, now, dir, env, out, out, argv...)
}

// RunSplit is Run with stdout and stderr sent to their own writers.
func RunSplit(ctx context.Context, now port.Clock, dir string, env []string, stdout, stderr io.Writer, argv ...string) (Sample, error) {
	return run(ctx, now, dir, env, true, stdout, stderr, argv...)
}

// RunIsolated is RunSplit with env as the whole environment of the process: nothing is inherited.
func RunIsolated(ctx context.Context, now port.Clock, dir string, env []string, stdout, stderr io.Writer, argv ...string) (Sample, error) {
	return run(ctx, now, dir, env, false, stdout, stderr, argv...)
}

func run(ctx context.Context, now port.Clock, dir string, env []string, inherit bool, stdout, stderr io.Writer, argv ...string) (Sample, error) {
	if len(argv) == 0 {
		return Sample{}, errors.New("empty command")
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, stdout, stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = killGrace
	base := []string{}
	if inherit {
		base = cmd.Environ()
	}
	cmd.Env = append(base, env...)
	start := now()
	if err := cmd.Start(); err != nil {
		return Sample{}, err
	}
	stop := make(chan struct{})
	tree := sampleTree(cmd.Process.Pid, 20*time.Millisecond, stop)
	err := cmd.Wait()
	wall := now().Sub(start)
	close(stop)
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return Sample{}, err
	}
	ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage)
	if !ok {
		return Sample{}, errors.New("no rusage on this platform")
	}
	return Sample{
		Wall:       wall,
		User:       time.Duration(ru.Utime.Nano()),
		Sys:        time.Duration(ru.Stime.Nano()),
		MaxRSSKiB:  ru.Maxrss,
		TreeRSSKiB: max(tree.Load(), ru.Maxrss),
		Exit:       cmd.ProcessState.ExitCode(),
	}, nil
}

// Summary is the median and the minimum of the wall time and the median CPU and memory of several samples.
type Summary struct {
	Runs       int
	WallMedian time.Duration
	WallMin    time.Duration
	CPUMedian  time.Duration
	RSSMedian  int64
	TreeMedian int64
}

// Summarize reduces samples to their medians and minimum; it returns the zero Summary for no samples.
func Summarize(samples []Sample) Summary {
	if len(samples) == 0 {
		return Summary{}
	}
	wall := make([]time.Duration, len(samples))
	cpu := make([]time.Duration, len(samples))
	rss := make([]int64, len(samples))
	tree := make([]int64, len(samples))
	for i, s := range samples {
		wall[i], cpu[i], rss[i], tree[i] = s.Wall, s.User+s.Sys, s.MaxRSSKiB, s.TreeRSSKiB
	}
	slices.Sort(wall)
	slices.Sort(cpu)
	slices.Sort(rss)
	slices.Sort(tree)
	return Summary{Runs: len(samples), WallMedian: median(wall), WallMin: wall[0], CPUMedian: median(cpu), RSSMedian: median(rss), TreeMedian: median(tree)}
}

func median[T int64 | time.Duration](sorted []T) T {
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}
