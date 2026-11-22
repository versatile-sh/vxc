package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/go-versatile/measure"
)

func benchOne(s measure.Suite, c measure.Command, cpus, outDir string, out, errOut io.Writer) (measure.Summary, measure.Summary, error) {
	var samples, cold []measure.Sample
	failed := 0
	step := func(label string, outPath string, bucket *[]measure.Sample) error {
		sm, timedOut, err := runOnce(s, c, cpus, outPath)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\t%.3f\t%.2f\t%.2f\t%d\t%d\n", s.Name, c.Name, c.Tier, cpus, label, sm.Wall.Seconds(), sm.User.Seconds(), sm.Sys.Seconds(), sm.MaxRSSKiB, sm.Exit)
		if timedOut {
			fmt.Fprintf(errOut, "%s cpus=%s: timed out after %ds, skipping its remaining runs\n", c.Name, cpus, s.Timeout)
			return fmt.Errorf("cpus=%s: timed out, no valid sample", cpus)
		}
		switch {
		case !c.Accepts(sm.Exit):
			failed++
			fmt.Fprintf(errOut, "%s cpus=%s run=%s: exit %d is not in the accepted set, run dropped\n", c.Name, cpus, label, sm.Exit)
		case bucket != nil:
			*bucket = append(*bucket, sm)
		}
		return nil
	}
	coldN := 0
	if c.ColdRuns > 0 {
		coldN = c.ColdRuns
		for i := 1; i <= c.ColdRuns; i++ {
			if err := resetCache(s, c); err != nil {
				return measure.Summary{}, measure.Summary{}, err
			}
			if err := step("cold"+strconv.Itoa(i), "", &cold); err != nil {
				return measure.Summary{}, measure.Summary{}, err
			}
		}
	} else if len(c.Reset)+len(c.ResetCmd) > 0 {
		coldN = 1
		if err := resetCache(s, c); err != nil {
			return measure.Summary{}, measure.Summary{}, err
		}
	}
	for run := -s.Warmup; run < s.Runs; run++ {
		var bucket *[]measure.Sample
		if run >= 0 {
			bucket = &samples
		}
		if err := step(strconv.Itoa(run), lastOutputPath(outDir, c.Name, cpus, run == s.Runs-1), bucket); err != nil {
			return measure.Summary{}, measure.Summary{}, err
		}
	}
	if len(samples) == 0 {
		return measure.Summary{}, measure.Summary{}, fmt.Errorf("cpus=%s: no valid sample (%d failed runs)", cpus, failed)
	}
	sum := measure.Summarize(samples)
	fmt.Fprintf(errOut, "%-22s cpus=%-5s median=%.3fs min=%.3fs cpu=%.2fs rss=%dMiB runs=%d cold_n=%d failed=%d\n", c.Name, cpus, sum.WallMedian.Seconds(), sum.WallMin.Seconds(), sum.CPUMedian.Seconds(), sum.RSSMedian>>10, sum.Runs, coldN, failed)
	cs := measure.Summarize(cold)
	if len(cold) > 0 {
		fmt.Fprintf(errOut, "%-22s cpus=%-5s cold median=%.3fs min=%.3fs cpu=%.2fs rss=%dMiB n=%d\n", c.Name, cpus, cs.WallMedian.Seconds(), cs.WallMin.Seconds(), cs.CPUMedian.Seconds(), cs.RSSMedian>>10, cs.Runs)
	}
	return sum, cs, nil
}

func resetCache(s measure.Suite, c measure.Command) error {
	for _, p := range c.Reset {
		if !filepath.IsAbs(p) {
			p = filepath.Join(s.Dir, p)
		}
		if err := os.RemoveAll(p); err != nil {
			return err
		}
	}
	if len(c.ResetCmd) == 0 {
		return nil
	}
	ctx, cancel := runContext(s.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.ResetCmd[0], c.ResetCmd[1:]...)
	cmd.Dir = s.Dir
	cmd.Env = append(cmd.Environ(), s.Env...)
	if raw, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("reset_cmd %v: %w: %s", c.ResetCmd, err, strings.TrimSpace(string(raw)))
	}
	return nil
}

func lastOutputPath(outDir, name, cpus string, last bool) string {
	if outDir == "" || !last {
		return ""
	}
	return filepath.Join(outDir, name+"-cpus"+strings.ReplaceAll(cpus, ",", "_")+".txt")
}

func runOnce(s measure.Suite, c measure.Command, cpus, outPath string) (measure.Sample, bool, error) {
	sink := io.Discard
	if outPath != "" {
		f, err := os.Create(outPath)
		if err != nil {
			return measure.Sample{}, false, err
		}
		defer f.Close()
		sink = f
	}
	ctx, cancel := runContext(s.Timeout)
	defer cancel()
	env := s.Env
	if n := measure.Threads(cpus); n > 0 {
		env = append(append([]string{}, s.Env...), fmt.Sprintf("GOMAXPROCS=%d", n), fmt.Sprintf("RAYON_NUM_THREADS=%d", n))
	}
	sm, err := measure.Run(ctx, time.Now, s.Dir, env, sink, s.Wrap(cpus, c.Argv)...)
	timedOut := ctx.Err() != nil
	if timedOut {
		sm.Exit = -9
	}
	return sm, timedOut, err
}

func runContext(timeoutS int) (context.Context, context.CancelFunc) {
	if timeoutS > 0 {
		return context.WithTimeout(context.Background(), time.Duration(timeoutS)*time.Second)
	}
	return context.WithCancel(context.Background())
}
