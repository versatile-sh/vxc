package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/versatile-sh/go-versatile/measure"
)

const benchUsage = `usage:
  gvbench run [-out dir] [-history file] [-session id] [-note text] suite.json
  gvbench compare [-runs N] [-warmup W] [-cpus 0-3] [-memory 8G] [-seed S] [-ok-exit 0,1] [-out raw.tsv] [-history file] [-session id] [-note text] [-corpus name] [-rules a,b] [-findings n] [-reset-a cmd] [-reset-b cmd] -a "baseline cmd" -b "cmd" [-dir corpus]
  gvbench mutate -corpus dir -rule id -n N -seed S -tools gvlint,vlint[,golangci=config.yml]
  gvbench probe phases|schedules|parse|scan|daemon|golist|typed|analyze [-pattern ./...] [-limit n] [-workers n] [-engine custom|std] [-test=false] [-dep-bodies] [-loader-fields] [-analyzers errcheck,printf] [dir]`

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
	var hist historyFlags
	hist.register(fs)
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
	var rows []measure.Row
	st := hist.stamp()
	for _, c := range s.Commands {
		for _, cpus := range s.Sets() {
			warm, cold, err := benchOne(s, c, cpus, *outDir, out, errOut)
			if err != nil {
				failures = append(failures, fmt.Errorf("%s: %w", c.Name, err))
				continue
			}
			rows = append(rows, runRows(st, s, c, cpus, hist.note, warm, cold)...)
		}
	}
	if hist.file != "" {
		measure.LinkRatios(rows)
		if err := measure.AppendHistory(hist.file, rows...); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func runRows(st stamp, s measure.Suite, c measure.Command, cpus, note string, warm, cold measure.Summary) []measure.Row {
	corpus, commit := s.Corpus, s.CorpusCommit
	if corpus == "" {
		corpus = s.Name
	}
	if commit == "" {
		commit = gitCommit(s.Dir)
	}
	version := c.Version
	if version == "" {
		version = s.Version
	}
	if version == "" && len(c.Argv) > 0 {
		version = probeVersion(c.Argv[0])
	}
	note = strings.TrimSpace(note + " cpus=" + cpus)
	var rows []measure.Row
	for _, m := range []struct {
		mode string
		sum  measure.Summary
	}{{"warm", warm}, {"cold", cold}} {
		if m.sum.Runs == 0 {
			continue
		}
		r := st.row(c.Name, corpus, commit, "gvbench run", m.mode, note)
		r.ToolVersion, r.Rules = version, c.Rules
		if c.Baseline != "" {
			r.BaselineTool = &c.Baseline
		}
		rows = append(rows, summaryRow(r, m.sum))
	}
	return rows
}
