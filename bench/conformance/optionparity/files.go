package optionparity

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Entry is one line of allowlist.txt or known.txt: a key and the reason it is listed.
type Entry struct {
	Linter, Key, Reason string
}

// ReadList reads lines of "linter key reason"; blank lines and lines starting with # are skipped.
func ReadList(path string) ([]Entry, error) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	var out []Entry
	for i, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.SplitN(line, " ", 3)
		if len(f) < 3 || strings.TrimSpace(f[2]) == "" {
			return nil, fmt.Errorf("%s:%d: want linter, key and a reason", path, i+1)
		}
		out = append(out, Entry{Linter: f[0], Key: f[1], Reason: strings.TrimSpace(f[2])})
	}
	return out, nil
}

// WriteList writes entries under header, sorted by linter then in the given order.
func WriteList(path, header string, entries []Entry) error {
	slices.SortStableFunc(entries, func(a, b Entry) int { return strings.Compare(a.Linter, b.Linter) })
	var b strings.Builder
	b.WriteString(header)
	for _, e := range entries {
		fmt.Fprintf(&b, "%s %s %s\n", e.Linter, e.Key, e.Reason)
	}
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

// ReadCoverage reads coverage.json.
func ReadCoverage(path string) (Coverage, error) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	cov := Coverage{}
	return cov, json.Unmarshal(raw, &cov)
}

// WriteCoverage writes coverage.json.
func WriteCoverage(path string, cov Coverage) error {
	b, err := json.MarshalIndent(cov, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}
