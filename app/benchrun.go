package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/versatile-sh/go-versatile/measure"
)

func benchOne(s measure.Suite, c measure.Command, cpus, outDir string, out, errOut io.Writer) error {
	for _, p := range c.Reset {
		if !filepath.IsAbs(p) {
			p = filepath.Join(s.Dir, p)
		}
		if err := os.RemoveAll(p); err != nil {
			return err
		}
	}
	var samples []measure.Sample
	for run := -s.Warmup; run < s.Runs; run++ {
		sm, timedOut, err := runOnce(s, c, cpus, lastOutputPath(outDir, c.Name, cpus, run == s.Runs-1))
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%d\t%.3f\t%.2f\t%.2f\t%d\t%d\n", s.Name, c.Name, c.Tier, cpus, run, sm.Wall.Seconds(), sm.User.Seconds(), sm.Sys.Seconds(), sm.MaxRSSKiB, sm.Exit)
		if timedOut {
			fmt.Fprintf(errOut, "%s cpus=%s: timed out after %ds, skipping its remaining runs\n", c.Name, cpus, s.Timeout)
			return nil
		}
		if run >= 0 {
			samples = append(samples, sm)
		}
	}
	sum := measure.Summarize(samples)
	fmt.Fprintf(errOut, "%-22s cpus=%-5s median=%.3fs min=%.3fs cpu=%.2fs rss=%dMiB runs=%d\n", c.Name, cpus, sum.WallMedian.Seconds(), sum.WallMin.Seconds(), sum.CPUMedian.Seconds(), sum.RSSMedian>>10, sum.Runs)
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
