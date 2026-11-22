package measure

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Suite is a benchmark file: commands run one after another in one directory, each warmed up then measured.
type Suite struct {
	Name     string    `json:"name"`
	Dir      string    `json:"dir"`
	Env      []string  `json:"env"`
	CPUs     string    `json:"cpus"`
	CPUSets  []string  `json:"cpu_sets"`
	Memory   string    `json:"memory_max"`
	Timeout  int       `json:"timeout_s"`
	Nice     int       `json:"nice"`
	Warmup   int       `json:"warmup"`
	Runs     int       `json:"runs"`
	Commands []Command `json:"commands"`

	Version      string `json:"version"`
	Corpus       string `json:"corpus"`
	CorpusCommit string `json:"corpus_commit"`
}

// Command is one measured tool: its argv, its version, the rules it runs and the command it is measured against (version, rules, baseline, all for the history), the paths deleted and the reset_cmd run before its cold runs, how many cold runs (cold_runs, 0 meaning the warm-up is the one cold run), its tier and its accepted exits.
type Command struct {
	Name   string   `json:"name"`
	Argv   []string `json:"argv"`
	Reset  []string `json:"reset"`
	Tier   string   `json:"tier"`
	OkExit []int    `json:"ok_exit"`

	ColdRuns int      `json:"cold_runs"`
	ResetCmd []string `json:"reset_cmd"`

	Version  string   `json:"version"`
	Rules    []string `json:"rules"`
	Baseline string   `json:"baseline"`
}

// Accepts reports whether an exit code is a valid result of the command: ok_exit, or 0 and 1 when the list is empty.
// A signal death (a memory-cap kill) reports -1 and is never valid.
func (c Command) Accepts(exit int) bool {
	if len(c.OkExit) == 0 {
		return exit == 0 || exit == 1
	}
	return slices.Contains(c.OkExit, exit)
}

// LoadSuite reads a suite file, expands ${VAR} in every string field through lookup, fails on an unset variable and resolves dir against the file's directory.
func LoadSuite(path string, lookup func(string) (string, bool)) (Suite, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Suite{}, err
	}
	var s Suite
	if err := json.Unmarshal(raw, &s); err != nil {
		return Suite{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := s.expand(lookup); err != nil {
		return Suite{}, fmt.Errorf("%s: %w", path, err)
	}
	if len(s.Commands) == 0 || s.Runs < 1 {
		return Suite{}, errors.New("a suite needs commands and runs >= 1")
	}
	if !filepath.IsAbs(s.Dir) {
		s.Dir = filepath.Join(filepath.Dir(path), s.Dir)
	}
	return s, nil
}

// Sets returns the CPU lists every command runs on: cpu_sets when given, else the single cpus value.
func (s Suite) Sets() []string {
	if len(s.CPUSets) > 0 {
		return s.CPUSets
	}
	return []string{s.CPUs}
}

// Threads counts the CPUs of a taskset list such as "0-3" or "0,2", so runtimes can be told how many to use.
func Threads(cpus string) int {
	n := 0
	for _, part := range strings.Split(cpus, ",") {
		lo, hi, isRange := strings.Cut(part, "-")
		a, errA := strconv.Atoi(strings.TrimSpace(lo))
		if errA != nil {
			continue
		}
		b := a
		if isRange {
			if v, err := strconv.Atoi(strings.TrimSpace(hi)); err == nil {
				b = v
			}
		}
		if b >= a {
			n += b - a + 1
		}
	}
	return n
}

// Wrap prefixes argv with the memory ceiling, the CPU pinning and the niceness, so every child inherits the same budget.
func (s Suite) Wrap(cpus string, argv []string) []string {
	var out []string
	if s.Memory != "" {
		out = append(out, "systemd-run", "--user", "--scope", "-q", "-p", "MemoryMax="+s.Memory, "-p", "MemorySwapMax=0", "--")
	}
	if cpus != "" {
		out = append(out, "taskset", "-c", cpus)
	}
	if s.Nice != 0 {
		out = append(out, "nice", "-n", fmt.Sprint(s.Nice))
	}
	return append(out, argv...)
}
