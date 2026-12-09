// Package resultcache keeps passing test results by content: the test binary's hash and its arguments, then the
// environment variables and files the run read, hashed by content so a fresh checkout on another machine still hits.
package resultcache

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
)

// LogMagic is the first line of a file written by a test binary run with -test.testlogfile.
const LogMagic = "# test log\n"

// Input is one thing a test run read: an environment variable, a file it opened, a path it stat'ed or a chdir.
// Path is relative to the repository root; inputs outside the root are not recorded, as go test does.
type Input struct {
	Op   string `json:"op"`
	Name string `json:"name"`
}

// Result is a stored passing run: the raw output of the test binary, kept apart from the rest and read only on
// demand, its elapsed seconds and whether the binary found no test to run.
type Result struct {
	Package string  `json:"package"`
	Output  []byte  `json:"-"`
	Elapsed float64 `json:"elapsed"`
	NoTests bool    `json:"no_tests,omitempty"`
	// Coverage is the run's coverage note, Profile its coverage profile, kept when HasProfile.
	Coverage   string `json:"coverage,omitempty"`
	Profile    []byte `json:"-"`
	HasProfile bool   `json:"has_profile,omitempty"`
}

// Results keeps results in a kit/cache Store; Root is the root input paths are relative to, Getenv reads the
// environment, Ignore names the variables whose value never counts (machine-local ones such as HOME or TMPDIR).
type Results struct {
	Store  cache.Store
	Root   string
	Ignore []string
	Getenv func(string) (string, bool)
}

// DefaultIgnore lists the environment variables that differ between machines and runs but not between results.
var DefaultIgnore = []string{"HOME", "USER", "LOGNAME", "PATH", "PWD", "OLDPWD", "TMPDIR", "TEMP", "TMP", "SHELL", "TERM",
	"GOCACHE", "GOMODCACHE", "GOPATH", "GOTMPDIR", "GOENV", "GOTELEMETRY", "GOTELEMETRYDIR", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "HOSTNAME", "RUNNER_TEMP"}

// ErrMiss reports that no stored result matches.
var ErrMiss = errors.New("result cache miss")

func sum(parts ...string) cache.Key {
	h := sha256.New()
	var num [20]byte
	for _, p := range parts {
		h.Write(strconv.AppendInt(num[:0], int64(len(p)), 10))
		h.Write([]byte{':'})
		_, _ = io.WriteString(h, p)
		h.Write([]byte{'\n'})
	}
	return cache.Key(h.Sum(nil))
}

func sumKindBody(kind string, body []byte) cache.Key {
	h := sha256.New()
	var num [20]byte
	h.Write(strconv.AppendInt(num[:0], int64(len(kind)), 10))
	h.Write([]byte{':'})
	_, _ = io.WriteString(h, kind)
	h.Write([]byte{'\n'})
	h.Write(strconv.AppendInt(num[:0], int64(len(body)), 10))
	h.Write([]byte{':'})
	h.Write(body)
	h.Write([]byte{'\n'})
	return cache.Key(h.Sum(nil))
}

// ArgsKey is the first-level key of a test binary keyed by its sources, k, run with args.
func ArgsKey(k cache.Key, args []string) cache.Key {
	return sum(append([]string{"vxtest-args-v1", k.String()}, args...)...)
}

// TreeKey is the key of a test binary keyed by its sources, k, with the digest cover of the files its subprocesses can
// read: a package that starts processes reuses a result only while none of them changes.
func TreeKey(k cache.Key, cover string) cache.Key {
	return sum("vxtest-tree-v2", k.String(), cover)
}

// TracedKey is the key of a test binary keyed by its sources, k, whose result stays valid while the files its
// subprocesses were seen to read, and the files it read itself, hash the same.
func TracedKey(k cache.Key) cache.Key {
	return sum("vxtest-traced-v1", k.String())
}

// Normalize sorts inputs by operation and name and drops the duplicates.
func Normalize(ins []Input) []Input {
	slices.SortFunc(ins, func(a, b Input) int { return cmp.Or(strings.Compare(a.Op, b.Op), strings.Compare(a.Name, b.Name)) })
	return slices.Compact(ins)
}

// Relative returns name as a slash path relative to the repository root, and false for a path outside it.
func (s Results) Relative(name string) (string, bool) {
	return s.rel(name)
}

// BinaryKey is the first-level key: the test binary's content ID (the last part of its Go build ID, as go test keys
// it) or, without one, its content hash, and its arguments; a code-neutral edit that relinks the same code keeps it.
func BinaryKey(binary string, args []string) (cache.Key, error) {
	if id := contentID(binary); id != "" {
		return sum(append([]string{"vxtest-bin-v2", "content=" + id}, args...)...), nil
	}
	f, err := os.Open(binary)
	if err != nil {
		return cache.Key{}, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return cache.Key{}, err
	}
	return sum(append([]string{"vxtest-bin-v1", hex.EncodeToString(h.Sum(nil))}, args...)...), nil
}

func contentID(binary string) string {
	f, err := elf.Open(binary)
	if err != nil {
		return ""
	}
	defer f.Close()
	sec := f.Section(".note.go.buildid")
	if sec == nil {
		return ""
	}
	note, err := sec.Data()
	if err != nil || len(note) <= 16 || string(note[12:16]) != "Go\x00\x00" {
		return ""
	}
	parts := strings.Split(string(bytes.TrimRight(note[16:], "\x00")), "/")
	if len(parts) != 4 || slices.ContainsFunc(parts, func(s string) bool { return len(s) != 20 }) {
		return ""
	}
	return parts[3]
}

// ParseLog turns a test log into inputs relative to the repository root, starting in dir, the package directory;
// opened adds absolute paths the run read before its log started, such as package variable initializers.
func (s Results) ParseLog(log []byte, dir string, opened ...string) ([]Input, error) {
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
			if rel, ok := s.rel(name); ok {
				ins = append(ins, Input{Op: op, Name: rel})
			}
		default:
			return nil, fmt.Errorf("bad test log op %q", op)
		}
	}
	for _, name := range opened {
		if rel, ok := s.rel(name); ok {
			ins = append(ins, Input{Op: "open", Name: rel})
		}
	}
	return Normalize(ins), nil
}

func (s Results) rel(name string) (string, bool) {
	rel, err := filepath.Rel(s.Root, name)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

func (s Results) inputsKey(key cache.Key, ins []Input) (cache.Key, error) {
	parts := []string{"vxtest-inputs-v2", key.String()}
	for _, in := range ins {
		v, err := s.hashInput(in)
		if err != nil {
			return cache.Key{}, err
		}
		parts = append(parts, in.Op+" "+in.Name+" "+v)
	}
	return sum(parts...), nil
}

func (s Results) hashInput(in Input) (string, error) {
	if in.Op == "getenv" {
		v, ok := s.Getenv(in.Name)
		if !ok {
			return "unset", nil
		}
		return sum("set", v).String(), nil
	}
	p := filepath.Join(s.Root, filepath.FromSlash(in.Name))
	info, err := os.Stat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "missing", nil
	}
	if err != nil {
		return "", err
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
		return sum(names...).String(), nil
	case info.IsDir():
		return sum(kind, "true").String(), nil
	case in.Op != "open":
		return sum(kind, "false", fmt.Sprint(info.Size())).String(), nil
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return sumKindBody(kind, b).String(), nil
}

// Get returns the stored result for the binary key whose recorded inputs still hash the same, or ErrMiss; it
// reads the output only when output is true.
func (s Results) Get(key cache.Key, output bool) (Result, error) {
	var ins []Input
	if err := s.read(key, &ins); err != nil {
		return Result{}, ErrMiss
	}
	k2, err := s.inputsKey(key, ins)
	if err != nil {
		return Result{}, ErrMiss
	}
	var r Result
	if err := s.read(k2, &r); err != nil {
		return Result{}, ErrMiss
	}
	if output {
		b, ok, err := s.Store.Get(outputKey(k2))
		if err != nil || !ok {
			return Result{}, ErrMiss
		}
		r.Output = b
	}
	if r.HasProfile {
		b, ok, err := s.Store.Get(profileKey(k2))
		if err != nil || !ok {
			return Result{}, ErrMiss
		}
		r.Profile = b
	}
	return r, nil
}

func profileKey(k2 cache.Key) cache.Key {
	return sum("vxtest-coverprofile-v1", k2.String())
}

func outputKey(k2 cache.Key) cache.Key {
	return sum("vxtest-output-v1", k2.String())
}

// Inputs returns the inputs the last run of the binary key read, recorded by Put or Record.
func (s Results) Inputs(key cache.Key) ([]Input, bool) {
	var ins []Input
	return ins, s.read(key, &ins) == nil
}

// Record keeps the inputs a run read under the binary key without a result, so selection can find its readers.
func (s Results) Record(key cache.Key, ins []Input) error {
	return s.write(key, ins)
}

// Put stores a passing result under the binary key and the current hash of the inputs it read.
func (s Results) Put(key cache.Key, ins []Input, r Result) error {
	k2, err := s.inputsKey(key, ins)
	if err != nil {
		return err
	}
	if err := s.Store.Put(outputKey(k2), r.Output); err != nil {
		return err
	}
	if r.HasProfile {
		if err := s.Store.Put(profileKey(k2), r.Profile); err != nil {
			return err
		}
	}
	if err := s.write(k2, r); err != nil {
		return err
	}
	return s.write(key, ins)
}

func (s Results) read(k cache.Key, v any) error {
	b, ok, err := s.Store.Get(k)
	switch {
	case err != nil:
		return err
	case !ok:
		return ErrMiss
	}
	return json.Unmarshal(b, v)
}

func (s Results) write(k cache.Key, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.Store.Put(k, b)
}
