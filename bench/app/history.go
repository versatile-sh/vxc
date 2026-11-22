package app

import (
	"context"
	"flag"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/versatile-sh/bench-engine/core/stats"
	"github.com/versatile-sh/vxc/bench/measure"
	"github.com/versatile-sh/vxc/kit/peers"
)

const probeTimeout = 10 * time.Second

type historyFlags struct {
	file, session, note string
}

func (h *historyFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&h.file, "history", "", "append one row per measured tool to this history.jsonl")
	fs.StringVar(&h.session, "session", "", "session id of the history rows, the date and the vxlint commit when empty")
	fs.StringVar(&h.note, "note", "", "free text of the history rows")
}

type stamp struct {
	date, session, commit, version, peers string
}

// checkPeers fails when a command runs a peer that peers.toml pins at another version, and returns the pins of the peers the commands run.
func checkPeers(argvs ...[]string) (string, error) {
	pins, err := peers.Load()
	if err != nil {
		return "", err
	}
	var used []string
	for _, argv := range argvs {
		name := toolName(argv[0])
		if _, ok := pins.Peers[name]; !ok || slices.Contains(used, name) {
			continue
		}
		if _, err := pins.Verify(context.Background(), name); err != nil {
			return "", fmt.Errorf("peer version: %w", err)
		}
		used = append(used, name)
	}
	return pins.Stamp(used...), nil
}

func (h historyFlags) stamp() stamp {
	s := stamp{date: time.Now().UTC().Format(time.DateOnly), session: h.session}
	s.commit = gitCommit("")
	s.version = gitVersion()
	if s.session == "" {
		s.session = strings.Trim(s.date+"-"+s.commit, "-")
	}
	return s
}

func (s stamp) row(tool, corpus, corpusCommit, source, mode, note string) measure.Row {
	return measure.Row{Date: s.date, Session: s.session, VxlintCommit: s.commit, VxlintVersion: s.version, Peers: s.peers, Tool: tool, Corpus: corpus, CorpusCommit: corpusCommit, Mode: mode, Source: source, Note: note}
}

func gitCommit(dir string) string {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	return capture(exec.CommandContext(ctx, "git", "rev-parse", "--short", "HEAD"), dir)
}

func gitVersion() string {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	return capture(exec.CommandContext(ctx, "git", "describe", "--tags", "--abbrev=0"), "")
}

func capture(cmd *exec.Cmd, dir string) string {
	cmd.Dir = dir
	raw, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func probeVersion(argv0 string) string {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	raw, err := exec.CommandContext(ctx, argv0, "--version").CombinedOutput()
	if err != nil {
		return ""
	}
	first, _, _ := strings.Cut(strings.TrimSpace(string(raw)), "\n")
	return first
}

func toolName(argv0 string) string { return filepath.Base(argv0) }

func summaryRow(r measure.Row, sum measure.Summary) measure.Row {
	n, med, min, cpu, rss := sum.Runs, measure.Round4(sum.WallMedian.Seconds()), measure.Round4(sum.WallMin.Seconds()), measure.Round4(sum.CPUMedian.Seconds()), measure.Round4(float64(sum.RSSMedian)/1024)
	r.Runs, r.MedianS, r.MinS, r.CPUS, r.RSSMB = &n, &med, &min, &cpu, &rss
	if sum.TreeMedian > 0 {
		tree := measure.Round4(float64(sum.TreeMedian) / 1024)
		r.TreeRSSMB = &tree
	}
	return r
}

type compareMeta struct {
	dir, corpus, rules, mode, peers string
	findings, resamples             int
	seed                            uint64
}

func (h historyFlags) appendCompare(raw [2][]measure.Sample, argv [2][]string, m compareMeta) error {
	dir, corpus, rules, findings, resamples, seed := m.dir, m.corpus, m.rules, m.findings, m.resamples, m.seed
	if corpus == "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		corpus = filepath.Base(abs)
	}
	var ruleList []string
	if rules != "" {
		ruleList = strings.Split(rules, ",")
	}
	names := [2]string{toolName(argv[0][0]), toolName(argv[1][0])}
	if names[0] == names[1] {
		names = [2]string{"A", "B"}
	}
	st, commit := h.stamp(), gitCommit(dir)
	st.peers = m.peers
	note := strings.TrimSpace(h.note + " A is the baseline, ratio is median A over median B")
	var rows [2]measure.Row
	for i := range rows {
		r := st.row(names[i], corpus, commit, "vxbench compare", m.mode, note)
		r.ToolVersion, r.Rules = probeVersion(argv[i][0]), ruleList
		if findings >= 0 {
			r.Findings = &findings
		}
		rows[i] = summaryRow(r, measure.Summarize(raw[i]))
		lo, hi := stats.BootstrapMedianCI(values(raw[i], metrics[0].pick), resamples, seed, 0.95)
		rows[i].CI95 = &[2]float64{measure.Round4(lo), measure.Round4(hi)}
	}
	a, b := values(raw[0], metrics[0].pick), values(raw[1], metrics[0].pick)
	lo, hi := stats.BootstrapRatioCI(b, a, resamples, seed, 0.95)
	ratio, ci := measure.Round4(stats.Median(a)/stats.Median(b)), [2]float64{measure.Round4(lo), measure.Round4(hi)}
	p := measure.Round4(stats.MannWhitneyP(a, b))
	rows[1].BaselineTool, rows[1].Ratio, rows[1].RatioCI95, rows[1].PValue = &names[0], &ratio, &ci, &p
	return measure.AppendHistory(h.file, rows[:]...)
}
