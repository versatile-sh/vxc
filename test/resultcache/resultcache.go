// Package resultcache keeps passing test results by content: the test binary's hash and its arguments, then the
// environment variables and files the run read, hashed by content so a fresh checkout on another machine still hits.
package resultcache

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// LogMagic is the first line of a file written by a test binary run with -test.testlogfile.
const LogMagic = "# test log\n"

// Input is one thing a test run read: an environment variable, a file it opened, a path it stat'ed or a chdir.
// Path is relative to the repository root; inputs outside the root are not recorded, as go test does.
type Input struct {
	Op   string `json:"op"`
	Name string `json:"name"`
}

// Result is a stored passing run: the raw output of the test binary and its elapsed seconds.
type Result struct {
	Package string  `json:"package"`
	Output  []byte  `json:"output"`
	Elapsed float64 `json:"elapsed"`
}

// Store is a local directory backend; Root is the repository root that input paths are relative to,
// Ignore the environment variables whose value never counts (machine-local ones such as HOME or TMPDIR).
type Store struct {
	Dir    string
	Root   string
	Ignore []string
	Getenv func(string) (string, bool)
}

// DefaultIgnore lists the environment variables that differ between machines and runs but not between results.
var DefaultIgnore = []string{"HOME", "USER", "LOGNAME", "PATH", "PWD", "OLDPWD", "TMPDIR", "TEMP", "TMP", "SHELL", "TERM",
	"GOCACHE", "GOMODCACHE", "GOPATH", "GOTMPDIR", "GOENV", "GOTELEMETRY", "GOTELEMETRYDIR", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "HOSTNAME", "CI", "GITHUB_ACTIONS", "RUNNER_TEMP"}

// ErrMiss reports that no stored result matches.
var ErrMiss = errors.New("result cache miss")

func sum(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		fmt.Fprintf(h, "%d:%s\n", len(p), p)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// BinaryKey is the first-level key: the content hash of the test binary and its arguments.
func BinaryKey(binary string, args []string) (string, error) {
	f, err := os.Open(binary)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return sum(append([]string{"vxtest-bin-v1", hex.EncodeToString(h.Sum(nil))}, args...)...), nil
}

// ParseLog turns a test log into inputs relative to the repository root, starting in dir, the package directory.
func (s Store) ParseLog(log []byte, dir string) ([]Input, error) {
	if !bytes.HasPrefix(log, []byte(LogMagic)) {
		return nil, errors.New("not a test log")
	}
	pwd := dir
	ins := []Input{{Op: "getenv", Name: "GODEBUG"}}
	for _, line := range strings.Split(string(log[len(LogMagic):]), "\n") {
		if line == "" {
			continue
		}
		op, name, ok := strings.Cut(line, " ")
		if !ok {
			return nil, fmt.Errorf("bad test log line %q", line)
		}
		switch op {
		case "getenv":
			if !slices.Contains(s.Ignore, name) {
				ins = append(ins, Input{Op: op, Name: name})
			}
		case "chdir", "stat", "open":
			if !filepath.IsAbs(name) {
				name = filepath.Join(pwd, name)
			}
			if op == "chdir" {
				pwd = name
			}
			rel, err := filepath.Rel(s.Root, name)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			ins = append(ins, Input{Op: op, Name: filepath.ToSlash(rel)})
		default:
			return nil, fmt.Errorf("bad test log op %q", op)
		}
	}
	slices.SortFunc(ins, func(a, b Input) int { return strings.Compare(a.Op+" "+a.Name, b.Op+" "+b.Name) })
	return slices.Compact(ins), nil
}

func (s Store) inputsKey(key string, ins []Input) (string, error) {
	parts := []string{"vxtest-inputs-v1", key}
	for _, in := range ins {
		v, err := s.hashInput(in)
		if err != nil {
			return "", err
		}
		parts = append(parts, in.Op+" "+in.Name+" "+v)
	}
	return sum(parts...), nil
}

func (s Store) hashInput(in Input) (string, error) {
	if in.Op == "getenv" {
		get := s.Getenv
		if get == nil {
			get = os.LookupEnv
		}
		v, ok := get(in.Name)
		if !ok {
			return "unset", nil
		}
		return sum("set", v), nil
	}
	p := filepath.Join(s.Root, filepath.FromSlash(in.Name))
	info, err := os.Stat(p)
	if err != nil {
		return "missing", nil
	}
	kind := fmt.Sprintf("%s %o", info.Mode().Type(), info.Mode().Perm())
	switch {
	case info.IsDir() && in.Op == "open":
		entries, err := os.ReadDir(p)
		if err != nil {
			return "", err
		}
		names := []string{kind}
		for _, e := range entries {
			names = append(names, e.Name()+" "+e.Type().String())
		}
		return sum(names...), nil
	case info.IsDir() || in.Op != "open":
		return sum(kind, fmt.Sprint(info.IsDir())), nil
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return sum(kind, string(b)), nil
}

func (s Store) path(kind, key string) string {
	return filepath.Join(s.Dir, kind, key[:2], key+".json")
}

// Get returns the stored result for the binary key whose recorded inputs still hash the same, or ErrMiss.
func (s Store) Get(key string) (Result, error) {
	var ins []Input
	if err := readJSON(s.path("inputs", key), &ins); err != nil {
		return Result{}, ErrMiss
	}
	k2, err := s.inputsKey(key, ins)
	if err != nil {
		return Result{}, ErrMiss
	}
	var r Result
	if err := readJSON(s.path("results", k2), &r); err != nil {
		return Result{}, ErrMiss
	}
	return r, nil
}

// Put stores a passing result under the binary key and the current hash of the inputs it read.
func (s Store) Put(key string, ins []Input, r Result) error {
	k2, err := s.inputsKey(key, ins)
	if err != nil {
		return err
	}
	if err := writeJSON(s.path("results", k2), r); err != nil {
		return err
	}
	return writeJSON(s.path("inputs", key), ins)
}

func readJSON(p string, v any) error {
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func writeJSON(p string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".tmp-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), p)
}
