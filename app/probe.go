package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"
	"time"

	"github.com/versatile-sh/go-versatile-lint/probe"
	"github.com/versatile-sh/go-versatile-lint/service"
	"github.com/versatile-sh/go-versatile-lint/source"
)

func probeCmd(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	pattern := fs.String("pattern", "./...", "package pattern for the typed probes")
	limit := fs.Int("limit", 200, "packages rechecked by the daemon probe")
	workers := fs.Int("workers", runtime.GOMAXPROCS(0), "workers for the schedule probe")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	dir := dirArg(fs)
	switch args[0] {
	case "phases":
		for _, ph := range []probe.Phase{probe.List, probe.TypesRoots, probe.TypesAll} {
			l, err := probe.Load(time.Now, dir, *pattern, ph)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "%s roots=%d packages=%d elapsed=%v\n", l.Phase, l.Roots, l.Packages, l.Elapsed)
		}
	case "schedules":
		files, err := source.Files(dir)
		if err != nil {
			return err
		}
		for _, name := range []string{"pool", "batch", "shards", "perfile"} {
			start := time.Now()
			res := service.Lint(files, service.Options{Rules: rules(), Load: source.Load, Workers: *workers, Schedule: schedules[name]})
			fmt.Fprintf(out, "%s files=%d findings=%d elapsed=%v\n", name, res.Files, len(res.Findings), time.Since(start))
		}
	case "parse":
		files, err := source.Files(dir)
		if err != nil {
			return err
		}
		start := time.Now()
		res := service.Lint(files, service.Options{Load: source.Load, Workers: *workers})
		fmt.Fprintf(out, "goparser files=%d excluded=%d bytes=%d parse_errors=%d elapsed=%v workers=%d\n", res.Files, res.Excluded, res.Bytes, len(res.Errors), time.Since(start), *workers)
	case "daemon":
		r, err := probe.Daemon(time.Now, dir, *pattern, *limit)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "load=%v rechecked=%d p50=%v p90=%v max=%v unchecked_error_calls=%d\n", r.Load, r.Rechecked, r.P50, r.P90, r.Max, r.UncheckedFn)
	default:
		return fmt.Errorf("unknown probe %q", args[0])
	}
	return nil
}
