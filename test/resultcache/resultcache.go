// Package resultcache keeps passing test results by content: the test binary's hash and its arguments, then the
// environment variables and files the run read, hashed by content so a fresh checkout on another machine still hits.
package resultcache

import (
	"bytes"
	"cmp"
	"crypto/sha256"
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
	"syscall"

	"github.com/versatile-sh/vxc/kit/cache"
)

// LogMagic is the first line of a file written by a test binary run with -test.testlogfile.
const LogMagic = "# test log\n"

// Input is one thing a test run read: an environment variable, a file it opened, a path it stat'ed or a chdir.
// Name is a slash path relative to the repository root. A path outside the root and outside Results.Modules is not recorded.
type Input struct {
	Op   string `json:"op"`
	Name string `json:"name"`
}

// Result is a stored passing run: the raw output of the test binary, kept apart from the rest and read only on
// demand, its elapsed seconds and whether the binary found no test to run.
type Result struct {
	Package string    `json:"package"`
	Output  []byte    `json:"-"`
	Elapsed float64   `json:"elapsed"`
	Out     cache.Key `json:"out,omitzero"`
	NoTests bool      `json:"no_tests,omitempty"`
	// Profile is the package's part of the coverage profile, compressed by the caller; Get leaves it to Profile.
	Profile []byte    `json:"-"`
	Prof    cache.Key `json:"profile,omitzero"`
}

// Results keeps results in a kit/cache Store; Root is the root input paths are relative to, Getenv reads the
// environment, Ignore names the variables whose value never counts, which go test counts.
type Results struct {
	Store cache.Store
	Root  string
	// Modules are the module directories of tested packages that are not below Root: go test looks at their files too.
	Modules []string
	Ignore  []string
	Getenv  func(string) (string, bool)
	// Ignored digests the git-ignored files, or reports false when they are too many.
	Ignored func() (string, bool)
}

// MachineLocal lists the variables that differ between machines and are not keyed for a child process, whose reads of the environment no
// log shows. What the test itself asks for is keyed whatever its name, as go test does.
var MachineLocal = []string{"HOME", "USER", "LOGNAME", "PATH", "PWD", "OLDPWD", "TMPDIR", "TEMP", "TMP", "SHELL", "TERM",
	"GOCACHE", "GOCACHEPROG", "GOMODCACHE", "GOPATH", "GOTMPDIR", "GOENV", "GOTELEMETRY", "GOTELEMETRYDIR", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "HOSTNAME", "RUNNER_TEMP"}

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
	return sum(append([]string{"vxtest-args-v2", k.String()}, args...)...)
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

// WholeKey is the key of a test binary keyed by its sources, k, whose result stays valid while nothing at all changes below
// the repository root: state is what treestat tells of it.
func WholeKey(k cache.Key, state string) cache.Key {
	return sum("vxtest-whole-v1", k.String(), state)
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

// BinaryKey is the first-level key: the content hash of the test binary and its arguments.
func BinaryKey(binary string, args []string) (cache.Key, error) {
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

// ContentKey is BinaryKey without the Go and GNU build ID notes of an ELF binary, the only bytes two links of the same
// code differ in, as go test keys its results; any other file is hashed whole.
func ContentKey(binary string, args []string) (cache.Key, error) {
	f, err := os.Open(binary)
	if err != nil {
		return cache.Key{}, err
	}
	defer f.Close()
	h := sha256.New()
	skip := buildIDRanges(f)
	var at int64
	buf := make([]byte, 1<<20)
	for {
		n, rerr := f.ReadAt(buf, at)
		chunk := buf[:n]
		blank(chunk, at, skip)
		h.Write(chunk)
		at += int64(n)
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return cache.Key{}, rerr
		}
	}
	return sum(append([]string{"vxtest-content-v1", hex.EncodeToString(h.Sum(nil))}, args...)...), nil
}

const compareBlock = 128 << 10

// SameContent reports whether two open binaries would have one ContentKey, and where they differ if not. It looks at first
// before the rest: a binary mostly differs from all its earlier versions in the one place being edited.
func SameContent(a, b *os.File, first int64) (same bool, at int64, err error) {
	ia, err := a.Stat()
	if err != nil {
		return false, 0, err
	}
	ib, err := b.Stat()
	if err != nil || ia.Size() != ib.Size() {
		return false, first, err
	}
	if os.SameFile(ia, ib) {
		return true, 0, nil
	}
	skipA, skipB := buildIDRanges(a), buildIDRanges(b)
	x, y := make([]byte, compareBlock), make([]byte, compareBlock)
	block := func(at int64) (bool, error) {
		n := int(min(compareBlock, ia.Size()-at))
		if _, err := a.ReadAt(x[:n], at); err != nil {
			return false, err
		}
		if _, err := b.ReadAt(y[:n], at); err != nil {
			return false, err
		}
		blank(x[:n], at, skipA)
		blank(y[:n], at, skipB)
		return bytes.Equal(x[:n], y[:n]), nil
	}
	if first = first / compareBlock * compareBlock; first > 0 && first < ia.Size() {
		if same, err := block(first); err != nil || !same {
			return false, first, err
		}
	}
	for at := int64(0); at < ia.Size(); at += compareBlock {
		if same, err := block(at); err != nil || !same {
			return false, at, err
		}
	}
	return true, 0, nil
}

func blank(chunk []byte, at int64, skip [][2]int64) {
	for _, r := range skip {
		lo, hi := max(r[0], at), min(r[0]+r[1], at+int64(len(chunk)))
		if lo < hi {
			clear(chunk[lo-at : hi-at])
		}
	}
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
			ins = append(ins, Input{Op: op, Name: name})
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
	if err != nil || !within(rel) && !slices.ContainsFunc(s.Modules, func(dir string) bool {
		below, err := filepath.Rel(dir, name)
		return err == nil && within(below)
	}) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

func within(rel string) bool {
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (s Results) inputsKey(key cache.Key, ins []Input) (cache.Key, error) {
	hashes, err := s.hashInputs(ins)
	if err != nil {
		return cache.Key{}, err
	}
	parts := []string{"vxtest-inputs-v6", key.String()}
	for i, in := range ins {
		parts = append(parts, in.Op+" "+in.Name+" "+hashes[i])
	}
	return sum(parts...), nil
}

func (s Results) hashInputs(ins []Input) ([]string, error) {
	known := map[Input]bool{}
	for _, in := range ins {
		known[in] = true
	}
	out := make([]string, len(ins))
	for i, in := range ins {
		read := known[Input{Op: "open", Name: in.Name}]
		if in.Op == opRead && read || in.Op == opStatBody && (read || known[Input{Op: opRead, Name: in.Name}]) {
			continue
		}
		v, err := s.hashInput(in)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// IgnoredFiles is the input of a run nobody traced: the git-ignored files, which the key of its work tree leaves out.
func IgnoredFiles() Input { return Input{Op: opIgnored, Name: "."} }

const opIgnored = "ignored"

// ErrUnkeyed is returned for a result whose inputs cannot all be named, so nothing is stored or served.
var ErrUnkeyed = errors.New("result cache: too many ignored files to key the result by")

func (s Results) hashInput(in Input) (string, error) {
	if in.Op == opIgnored {
		if s.Ignored != nil {
			if sum, ok := s.Ignored(); ok {
				return sum, nil
			}
		}
		return "", ErrUnkeyed
	}
	if in.Op == "getenv" {
		if slices.Contains(s.Ignore, in.Name) {
			return "ignored", nil
		}
		if in.Name == "PWD" {
			return sum("set", s.Root).String(), nil
		}
		v, ok := s.Getenv(in.Name)
		if !ok {
			return "unset", nil
		}
		return sum("set", v).String(), nil
	}
	p := filepath.Join(s.Root, filepath.FromSlash(in.Name))
	if v, ok, err := s.hashModuleInput(in, p); ok {
		return v, err
	}
	if in.Op == "stat" {
		return statAnswer(p)
	}
	if in.Op == opLstat {
		return hashUnfollowed(p)
	}
	link, err := linkText(p)
	if err != nil {
		return "", err
	}
	v, err := hashContent(in.Op, p)
	if err != nil || link == "" {
		return v, err
	}
	return sum("link", link, v).String(), nil
}

func hashContent(op, p string) (string, error) {
	info, err := os.Stat(p)
	if absent(err) {
		return "missing", nil
	}
	if err != nil {
		return "", err
	}
	kind := kindOf(info.Mode())
	switch {
	case info.IsDir() && (op == "open" || op == opRead):
		return hashListing(p, kind, op == "open")
	case info.IsDir():
		return sum(kind, "true").String(), nil
	case op == opStatBody || op == "chdir":
		return hashStated(p, kind, info)
	}
	b, err := os.ReadFile(filepath.Clean(p))
	if err != nil {
		return "", err
	}
	return sumKindBody(kind, b).String(), nil
}

func absent(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.EINVAL) || errors.Is(err, syscall.ENAMETOOLONG)
}

const gitDir = ".git"

func statAnswer(p string) (string, error) {
	to, err := os.Stat(p)
	if err != nil && !absent(err) {
		return "", err
	}
	self, lerr := os.Lstat(p)
	switch {
	case absent(lerr):
		return "missing", nil
	case lerr != nil:
		return "", lerr
	}
	link, err := linkText(p)
	if err != nil {
		return "", err
	}
	return sum("stat", infoText(to), infoText(self), link).String(), nil
}

func hashUnfollowed(p string) (string, error) {
	info, err := os.Lstat(p)
	switch {
	case absent(err):
		return "missing", nil
	case err != nil:
		return "", err
	case info.Mode()&fs.ModeSymlink == 0:
		return hashContent(opStatBody, p)
	}
	link, err := linkText(p)
	return sum("link", link).String(), err
}

func infoText(info fs.FileInfo) string {
	switch {
	case info == nil:
		return "missing"
	case info.Name() == gitDir:
		return info.Mode().Type().String()
	}
	return fmt.Sprintf("%d %o %d", info.Size(), uint32(info.Mode()), info.ModTime().UnixNano())
}

func linkText(p string) (string, error) {
	info, err := os.Lstat(p)
	switch {
	case absent(err):
		return "", nil
	case err != nil:
		return "", err
	case info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) == 0:
		return "", nil
	}
	to, err := os.Readlink(p)
	if absent(err) {
		return "", nil
	}
	return to, err
}

func hashListing(p, kind string, told bool) (string, error) {
	entries, err := os.ReadDir(p)
	if err != nil {
		return "", err
	}
	names := []string{kind}
	for _, e := range entries {
		text, err := entryText(p, e, told)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		names = append(names, e.Name(), text)
	}
	return sum(names...).String(), nil
}

func entryText(dir string, e fs.DirEntry, told bool) (string, error) {
	text := e.Type().String()
	if e.Type()&fs.ModeSymlink != 0 {
		link, err := linkText(filepath.Join(dir, e.Name()))
		if err != nil {
			return "", err
		}
		text += " " + link
	}
	if !told {
		return text, nil
	}
	info, err := e.Info()
	if err != nil {
		return "", err
	}
	return text + " " + infoText(info), nil
}

const statedMax = 32 << 20

func hashStated(p, kind string, info fs.FileInfo) (string, error) {
	if info.Mode().IsRegular() && info.Size() <= statedMax {
		if b, err := os.ReadFile(filepath.Clean(p)); err == nil {
			return sumKindBody("stat "+kind, b).String(), nil
		}
	}
	return sum(kind, "false", strconv.FormatInt(info.Size(), 10), strconv.FormatInt(info.ModTime().UnixNano(), 10)).String(), nil
}

func kindOf(m fs.FileMode) string {
	return fmt.Sprintf("%s %o", m.Type(), m.Perm()&^0o022)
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
		ok2 := outputKey(k2)
		if r.Out != (cache.Key{}) {
			ok2 = r.Out
		}
		b, ok, err := s.Store.Get(ok2)
		if err != nil || !ok {
			return Result{}, ErrMiss
		}
		r.Output = b
	}
	return r, nil
}

// Profile reads the part of the coverage profile stored with r; false when its run kept none.
func (s Results) Profile(r Result) ([]byte, bool) {
	if r.Prof == (cache.Key{}) {
		return nil, false
	}
	b, ok, err := s.Store.Get(r.Prof)
	return b, ok && err == nil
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
	return s.put(key, k2, ins, r)
}

// PutUnchanged is Put for a run that began at start. It stores nothing and names the input when one of ins changed after
// that: the run read it before or after the change, and no hash taken now says which.
func (s Results) PutUnchanged(key cache.Key, ins []Input, r Result, start Start) (changed string, err error) {
	write, changed, err := s.CheckUnchanged(key, ins, r, start)
	if err != nil || changed != "" {
		return changed, err
	}
	return "", write()
}

// CheckUnchanged is PutUnchanged without the writing, which write does: a caller that does not know yet whether the key is
// right can take the state of the inputs now and store later.
func (s Results) CheckUnchanged(key cache.Key, ins []Input, r Result, start Start) (write func() error, changed string, err error) {
	k2, err := s.inputsKey(key, ins)
	if err != nil {
		return nil, "", err
	}
	if changed := s.changed(ins, start); changed != "" {
		return nil, changed, nil
	}
	return func() error { return s.put(key, k2, ins, r) }, "", nil
}

func (s Results) put(key, k2 cache.Key, ins []Input, r Result) error {
	if err := s.Store.Put(outputKey(k2), r.Output); err != nil {
		return err
	}
	if len(r.Profile) > 0 {
		r.Prof = sum("vxtest-profile-v1", k2.String())
		if err := s.Store.Put(r.Prof, r.Profile); err != nil {
			return err
		}
	}
	if err := s.write(k2, r); err != nil {
		return err
	}
	return s.write(key, ins)
}

// Alias makes the result stored under from answer to as well, sharing its output entry instead of storing it again.
func (s Results) Alias(from, to cache.Key) error {
	ins, ok := s.Inputs(from)
	if !ok {
		return ErrMiss
	}
	kf, err := s.inputsKey(from, ins)
	if err != nil {
		return err
	}
	var r Result
	if err := s.read(kf, &r); err != nil {
		return err
	}
	if r.Out == (cache.Key{}) {
		r.Out = outputKey(kf)
	}
	kt, err := s.inputsKey(to, ins)
	if err != nil {
		return err
	}
	if err := s.write(kt, r); err != nil {
		return err
	}
	return s.write(to, ins)
}

// Copy is Alias with an output and a profile of its own, for a result that can be dropped while the one under to stays.
func (s Results) Copy(from, to cache.Key) error {
	ins, ok := s.Inputs(from)
	if !ok {
		return ErrMiss
	}
	r, err := s.Get(from, true)
	if err != nil {
		return err
	}
	if r.Prof != (cache.Key{}) {
		if r.Profile, ok = s.Profile(r); !ok {
			return ErrMiss
		}
	}
	r.Out, r.Prof = cache.Key{}, cache.Key{}
	return s.Put(to, ins, r)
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
