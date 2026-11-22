package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/versatile-sh/bench-engine/core/stats"
	"github.com/versatile-sh/vxc/bench/measure"
)

const significance = 0.05

type metric struct {
	name   string
	better string
	pick   func(measure.Sample) float64
	format string
}

var metrics = []metric{
	{"wall_s", "faster", func(s measure.Sample) float64 { return s.Wall.Seconds() }, "%.3f"},
	{"cpu_s", "cheaper", func(s measure.Sample) float64 { return (s.User + s.Sys).Seconds() }, "%.3f"},
	{"maxrss_kib", "lighter", func(s measure.Sample) float64 { return float64(s.MaxRSSKiB) }, "%.0f"},
	{"tree_rss_kib", "lighter", func(s measure.Sample) float64 { return float64(s.TreeRSSKiB) }, "%.0f"},
}

func compareCmd(args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet("vxbench compare", flag.ContinueOnError)
	fs.SetOutput(errOut)
	runs := fs.Int("runs", 10, "measured runs of each command")
	warmup := fs.Int("warmup", 1, "discarded warm-up runs of each command")
	cpus := fs.String("cpus", "0-3", "taskset CPU list")
	memory := fs.String("memory", "8G", "MemoryMax of the scope each run executes in, empty for none")
	seed := fs.Uint64("seed", 1, "seed of the bootstrap")
	resamples := fs.Int("resamples", 10000, "bootstrap resamples")
	okExit := fs.String("ok-exit", "0,1", "comma-separated exit codes that count as a valid run")
	cmdA := fs.String("a", "", "command A")
	cmdB := fs.String("b", "", "command B")
	dir := fs.String("dir", ".", "directory both commands run in")
	tsv := fs.String("out", "", "file for the raw runs as TSV")
	corpusName := fs.String("corpus", "", "corpus name of the history rows, the base name of -dir when empty")
	rules := fs.String("rules", "", "comma-separated rule ids both commands run, for the history rows")
	resetA := fs.String("reset-a", "", "command run, unmeasured, before every run of A, such as a cache clean")
	resetB := fs.String("reset-b", "", "command run, unmeasured, before every run of B")
	mode := fs.String("mode", "warm", "mode of the history rows: warm, or cold when the resets empty a cache before every run")
	findings := fs.Int("findings", -1, "findings both commands report, for the history rows, -1 for none")
	var hist historyFlags
	hist.register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	argvA, argvB := strings.Fields(*cmdA), strings.Fields(*cmdB)
	if len(argvA) == 0 || len(argvB) == 0 || *runs < 1 || *resamples < 10000 {
		return errors.New("compare needs -a and -b commands, -runs >= 1 and -resamples >= 10000")
	}
	if *mode != "warm" && *mode != "cold" {
		return fmt.Errorf("-mode %q is neither warm nor cold", *mode)
	}
	peerPins, err := checkPeers(argvA, argvB)
	if err != nil {
		return err
	}
	s := measure.Suite{Name: "compare", Dir: *dir, CPUs: *cpus, Memory: *memory, Nice: 19}
	ok, err := parseExits(*okExit)
	if err != nil {
		return err
	}
	cmds := [2]measure.Command{{Name: "A", Argv: argvA, OkExit: ok, ResetCmd: strings.Fields(*resetA)}, {Name: "B", Argv: argvB, OkExit: ok, ResetCmd: strings.Fields(*resetB)}}
	for range *warmup {
		for _, c := range cmds {
			if err := resetCache(s, c); err != nil {
				return err
			}
			if _, _, err := runOnce(s, c, *cpus, ""); err != nil {
				return fmt.Errorf("warm-up of %s: %w", c.Name, err)
			}
		}
	}
	var raw [2][]measure.Sample
	var rows strings.Builder
	rows.WriteString("run\ttool\twall_s\tuser_s\tsys_s\tcpu_s\tmaxrss_kib\ttree_rss_kib\texit\n")
	for run := range *runs {
		for i, c := range cmds {
			if err := resetCache(s, c); err != nil {
				return err
			}
			sm, _, err := runOnce(s, c, *cpus, "")
			if err != nil {
				return fmt.Errorf("run %d of %s: %w", run, c.Name, err)
			}
			fmt.Fprintf(&rows, "%d\t%s\t%.3f\t%.2f\t%.2f\t%.3f\t%d\t%d\t%d\n", run, c.Name, sm.Wall.Seconds(), sm.User.Seconds(), sm.Sys.Seconds(), (sm.User + sm.Sys).Seconds(), sm.MaxRSSKiB, sm.TreeRSSKiB, sm.Exit)
			if !c.Accepts(sm.Exit) {
				fmt.Fprintf(errOut, "run %d of %s: exit %d is not in the accepted set, run dropped\n", run, c.Name, sm.Exit)
				continue
			}
			raw[i] = append(raw[i], sm)
		}
	}
	if *tsv != "" {
		if err := os.WriteFile(*tsv, []byte(rows.String()), 0o600); err != nil {
			return err
		}
	}
	if len(raw[0]) == 0 || len(raw[1]) == 0 {
		return errors.New("a command has no valid sample")
	}
	fmt.Fprintf(out, "A: %s\nB: %s\nruns: A=%d B=%d, interleaved ABAB, warm-up %d, cpus %s, seed %d, resamples %d\n\n", *cmdA, *cmdB, len(raw[0]), len(raw[1]), *warmup, *cpus, *seed, *resamples)
	fmt.Fprintf(out, "%-11s %12s %12s %12s %12s %9s %22s %9s\n", "metric", "A median", "A min", "B median", "B min", "B/A", "95% CI", "p")
	var verdicts []string
	for _, m := range metrics {
		a, b := values(raw[0], m.pick), values(raw[1], m.pick)
		ratio := stats.Median(b) / stats.Median(a)
		lo, hi := stats.BootstrapRatioCI(a, b, *resamples, *seed, 0.95)
		p := stats.MannWhitneyP(a, b)
		fmt.Fprintf(out, "%-11s %12s %12s %12s %12s %9.3f %22s %9s\n", m.name, num(m, stats.Median(a)), num(m, stats.Min(a)), num(m, stats.Median(b)), num(m, stats.Min(b)), ratio, fmt.Sprintf("[%.3f, %.3f]", lo, hi), pText(p))
		verdicts = append(verdicts, m.name+": "+verdict(m.better, ratio, lo, hi, p))
	}
	fmt.Fprintf(out, "\n%s\n", strings.Join(verdicts, "\n"))
	if hist.file == "" {
		return nil
	}
	return hist.appendCompare(raw, [2][]string{argvA, argvB}, compareMeta{dir: *dir, corpus: *corpusName, rules: *rules, mode: *mode, peers: peerPins, findings: *findings, resamples: *resamples, seed: *seed})
}

func parseExits(list string) ([]int, error) {
	var out []int
	for _, f := range strings.Split(list, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil {
			return nil, fmt.Errorf("-ok-exit %q: %w", list, err)
		}
		out = append(out, n)
	}
	return out, nil
}

func values(samples []measure.Sample, pick func(measure.Sample) float64) []float64 {
	out := make([]float64, len(samples))
	for i, s := range samples {
		out[i] = pick(s)
	}
	return out
}

func num(m metric, v float64) string { return fmt.Sprintf(m.format, v) }

func pText(p float64) string {
	if p < 0.001 {
		return "< 0.001"
	}
	return fmt.Sprintf("%.3f", p)
}

func verdict(better string, ratio, lo, hi, p float64) string {
	if p >= significance || (lo <= 1 && 1 <= hi) {
		return fmt.Sprintf("no significant difference (ratio %.2fx, 95%% CI [%.2f, %.2f], p = %.3f)", ratio, lo, hi, p)
	}
	who := "A"
	if ratio < 1 {
		who, ratio, lo, hi = "B", 1/ratio, 1/hi, 1/lo
	}
	return fmt.Sprintf("%s %s: ratio %.1fx, 95%% CI [%.1f, %.1f], p %s", who, better, ratio, lo, hi, pPhrase(p))
}

func pPhrase(p float64) string {
	if p < 0.001 {
		return "< 0.001"
	}
	return fmt.Sprintf("= %.3f", p)
}
