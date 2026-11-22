package measure

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Suite is a benchmark file: commands run one after another in one directory, each warmed up then measured.
type Suite struct {
	Name     string    `json:"name"`
	Dir      string    `json:"dir"`
	Env      []string  `json:"env"`
	CPUs     string    `json:"cpus"`
	Nice     int       `json:"nice"`
	Warmup   int       `json:"warmup"`
	Runs     int       `json:"runs"`
	Commands []Command `json:"commands"`
}

// Command is one measured tool: its argv, the paths deleted before its warm-up for a cold start, and its tier.
type Command struct {
	Name  string   `json:"name"`
	Argv  []string `json:"argv"`
	Reset []string `json:"reset"`
	Tier  string   `json:"tier"`
}

// LoadSuite reads a suite file, expands ${VAR} from the environment and resolves dir against the file's directory.
func LoadSuite(path string) (Suite, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Suite{}, err
	}
	var s Suite
	if err := json.Unmarshal([]byte(os.ExpandEnv(string(raw))), &s); err != nil {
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

// Wrap prefixes argv with the CPU pinning and niceness of the suite, so every child inherits the same budget.
func (s Suite) Wrap(argv []string) []string {
	var out []string
	if s.CPUs != "" {
		out = append(out, "taskset", "-c", s.CPUs)
	}
	if s.Nice != 0 {
		out = append(out, "nice", "-n", fmt.Sprint(s.Nice))
	}
	return append(out, argv...)
}
