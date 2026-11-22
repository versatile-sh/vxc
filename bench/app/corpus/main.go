package corpus

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"time"
)

// Main runs a vxcorpus subcommand.
func Main(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("usage: vxcorpus select|run|fuzz|report|stage")
	}
	switch args[0] {
	case "select":
		fs := flag.NewFlagSet("select", flag.ContinueOnError)
		work := fs.String("work", "", "directory for cached proxy responses")
		out := fs.String("out", "manifest.jsonl", "manifest file")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return Select(ctx, *work, *out, DefaultLimits(), stderr)
	case "run":
		fs := flag.NewFlagSet("run", flag.ContinueOnError)
		c := Config{WipeEvery: 50, ModCacheMax: 2 << 30, GoCacheMax: 3 << 30, TypedMaxZip: 3 << 20}
		fs.StringVar(&c.Work, "work", "", "private work directory")
		fs.StringVar(&c.Bin, "bin", "", "directory of vxfmt, vxtest and the parity test binaries")
		fs.StringVar(&c.Tools, "tools", "", "directory of the peer binaries")
		fs.StringVar(&c.Manifest, "manifest", "", "manifest.jsonl")
		fs.StringVar(&c.Results, "results", "", "results.jsonl, appended")
		fs.Int64Var(&c.TypedMaxZip, "typed-max-zip", c.TypedMaxZip, "largest zip for the typed lint tier")
		fs.IntVar(&c.From, "from", 0, "first manifest index")
		fs.IntVar(&c.To, "to", 0, "end manifest index, 0 for all")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return Run(ctx, c, stderr)
	case "fuzz":
		fs := flag.NewFlagSet("fuzz", flag.ContinueOnError)
		seeds := fs.String("seeds", "", "directory of seed files")
		repros := fs.String("repros", "", "directory for the mutants that differ")
		tool := fs.String("tool", "parser", "parser or fmt")
		peer := fs.String("peer", "gofmt", "formatter peer for fmt")
		vxfmt := fs.String("vxfmt", "", "vxfmt binary")
		secs := fs.Int("secs", 300, "time budget")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		r := Result{Tool: *tool + " fuzz", Peer: *peer}
		start := time.Now()
		var err error
		if *tool == "parser" {
			r.Peer = "go/parser"
			err = FuzzParser(ctx, *seeds, *repros, time.Duration(*secs)*time.Second, &r)
		} else {
			err = FuzzFmt(ctx, *seeds, *repros, *vxfmt, *peer, time.Duration(*secs)*time.Second, &r)
		}
		r.Secs = time.Since(start).Seconds()
		if err != nil {
			return err
		}
		return json.NewEncoder(stdout).Encode(finish(r))
	case "report":
		fs := flag.NewFlagSet("report", flag.ContinueOnError)
		m := fs.String("manifest", "", "manifest.jsonl")
		r := fs.String("results", "", "results.jsonl")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return Report(*m, *r, stdout)
	case "stage":
		if len(args) != 3 {
			return errors.New("usage: vxcorpus stage parse|load dir")
		}
		r, err := RunStage(ctx, args[1], args[2])
		if err != nil {
			return err
		}
		return json.NewEncoder(stdout).Encode(r)
	}
	return errors.New("unknown subcommand " + args[0])
}
