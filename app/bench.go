package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/versatile-sh/go-versatile-lint/measure"
)

func bench(args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	fs.SetOutput(errOut)
	outDir := fs.String("out", "", "directory for the last output of every command")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New(usage)
	}
	s, err := measure.LoadSuite(fs.Arg(0))
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "suite\tcommand\ttier\trun\twall_s\tuser_s\tsys_s\tmaxrss_kib\texit\n")
	for _, c := range s.Commands {
		if err := benchOne(s, c, *outDir, out, errOut); err != nil {
			return fmt.Errorf("%s: %w", c.Name, err)
		}
	}
	return nil
}

func benchOne(s measure.Suite, c measure.Command, outDir string, out, errOut io.Writer) error {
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
			f, err := os.Create(filepath.Join(outDir, c.Name+".txt"))
			if err != nil {
				return err
			}
			defer f.Close()
			sink = f
		}
		sm, err := measure.Run(context.Background(), time.Now, s.Dir, s.Env, sink, s.Wrap(c.Argv)...)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s\t%s\t%s\t%d\t%.3f\t%.2f\t%.2f\t%d\t%d\n", s.Name, c.Name, c.Tier, run, sm.Wall.Seconds(), sm.User.Seconds(), sm.Sys.Seconds(), sm.MaxRSSKiB, sm.Exit)
		if run >= 0 {
			samples = append(samples, sm)
		}
	}
	sum := measure.Summarize(samples)
	fmt.Fprintf(errOut, "%-22s median=%.3fs min=%.3fs cpu=%.2fs rss=%dMiB runs=%d\n", c.Name, sum.WallMedian.Seconds(), sum.WallMin.Seconds(), sum.CPUMedian.Seconds(), sum.RSSMedian>>10, sum.Runs)
	return nil
}
