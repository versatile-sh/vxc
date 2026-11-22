package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/versatile-sh/go-versatile/measure"
)

const benchUsage = `usage:
  gvbench run [-out dir] suite.json
  gvbench compare [-runs N] [-warmup W] [-cpus 0-3] [-memory 8G] [-seed S] [-ok-exit 0,1] [-out raw.tsv] -a "cmd A" -b "cmd B" [-dir corpus]
  gvbench mutate -corpus dir -rule id -n N -seed S -tools gvlint,vlint[,golangci=config.yml]
  gvbench probe phases|schedules|parse|scan|daemon [-pattern ./...] [-limit n] [-workers n] [-engine custom|std] [dir]`

// Bench runs gvbench with the given arguments; out receives results, errOut receives diagnostics.
func Bench(args []string, out, errOut io.Writer) error {
	if len(args) == 0 {
		return errors.New(benchUsage)
	}
	switch args[0] {
	case "run":
		return run(args[1:], out, errOut)
	case "compare":
		return compareCmd(args[1:], out, errOut)
	case "mutate":
		return mutateCmd(args[1:], out, errOut)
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
	var failures []error
	for _, c := range s.Commands {
		for _, cpus := range s.Sets() {
			if err := benchOne(s, c, cpus, *outDir, out, errOut); err != nil {
				failures = append(failures, fmt.Errorf("%s: %w", c.Name, err))
			}
		}
	}
	return errors.Join(failures...)
}
