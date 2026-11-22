package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/versatile-sh/go-versatile/measure"
)

const benchUsage = `usage:
  gvbench run [-out dir] suite.json
  gvbench probe phases|schedules|parse|daemon [-pattern ./...] [-limit n] [dir]`

// Bench runs gvbench with the given arguments; out receives results, errOut receives diagnostics.
func Bench(args []string, out, errOut io.Writer) error {
	if len(args) == 0 {
		return errors.New(benchUsage)
	}
	switch args[0] {
	case "run":
		return run(args[1:], out, errOut)
	case "probe":
		return probeCmd(args[1:], out)
	}
	return fmt.Errorf("unknown command %q\n%s", args[0], benchUsage)
}

func run(args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("gvbench run", flag.ContinueOnError)
	fs.SetOutput(errOut)
	outDir := fs.String("out", "", "directory for the last output of every command")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New(benchUsage)
	}
	s, err := measure.LoadSuite(fs.Arg(0), os.LookupEnv)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "suite\tcommand\ttier\tcpus\trun\twall_s\tuser_s\tsys_s\tmaxrss_kib\texit\n")
	for _, c := range s.Commands {
		for _, cpus := range s.Sets() {
			if err := benchOne(s, c, cpus, *outDir, out, errOut); err != nil {
				return fmt.Errorf("%s: %w", c.Name, err)
			}
		}
	}
	return nil
}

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
		sink := io.Discard
		if outDir != "" && run == s.Runs-1 {
			f, err := os.Create(filepath.Join(outDir, c.Name+"-cpus"+strings.ReplaceAll(cpus, ",", "_")+".txt"))
			if err != nil {
				return err
			}
			defer f.Close()
			sink = f
		}
		ctx, cancel := context.WithCancel(context.Background())
		if s.Timeout > 0 {
			ctx, cancel = context.WithTimeout(context.Background(), time.Duration(s.Timeout)*time.Second)
		}
		env := s.Env
		if n := measure.Threads(cpus); n > 0 {
			env = append(append([]string{}, s.Env...), fmt.Sprintf("GOMAXPROCS=%d", n), fmt.Sprintf("RAYON_NUM_THREADS=%d", n))
		}
		sm, err := measure.Run(ctx, time.Now, s.Dir, env, sink, s.Wrap(cpus, c.Argv)...)
		timedOut := ctx.Err() != nil
		cancel()
		if err != nil {
			return err
		}
		if timedOut {
			sm.Exit = -9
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
