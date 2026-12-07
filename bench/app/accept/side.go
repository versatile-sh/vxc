package accept

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/bench/measure"
	"github.com/versatile-sh/vxc/kit/port"
)

const (
	golangciVersion = "2.15.0"
	golangciModule  = "github.com/golangci/golangci-lint/v2"
	golangciSum     = "h1:w94zf8HAYI7hm3164kwKsvZRuqXvY+YxeFoTbu1OLg8="
	stepTimeout     = 90 * time.Minute
)

var formatterLinters = []string{"gci", "gofmt", "gofumpt", "goimports", "golines", "swaggo"}

var vxlintRuleLinter = map[string]string{
	"no-init":         "gochecknoinits",
	"forbid-call":     "forbidigo",
	"deny-import":     "depguard",
	"import-policy":   "depguard",
	"max-line-length": "lll",
	"named-result":    "nonamedreturns",
	"blank-assign":    "dogsled",
	"file-header":     "goheader",
	"decl-groups":     "grouper",
	"nolint-unused":   "nolintlint",
}

type harness struct {
	root   string
	cache  string
	home   string
	now    port.Clock
	getenv func(string) string
	log    io.Writer

	current string
	slug    string
	repoEnv map[string]string

	hostOnce sync.Once
	host     hostGo
	hostErr  error

	salt     []byte
	secretMu sync.Mutex
	secrets  map[string]string

	buildOnce sync.Once
	vxc       vxcTools
	buildErr  error

	golangciMu    sync.Mutex
	golangciBuilt map[string]Tool

	reuseFailed bool
	replay      bool
	selfSHA     string
}

type vxcTools struct {
	commit             string
	vxc, vxlint, vxfmt Tool
}

func (h *harness) hostEnv() []string {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	maps.Copy(env, map[string]string{"GOTOOLCHAIN": "local", "GOWORK": "off", "GOFLAGS": "", "GOOS": "", "GOARCH": "", "GOEXPERIMENT": ""})
	for k, v := range h.repoEnv {
		if !slices.Contains(reservedEnv, k) {
			env[k] = v
		}
	}
	env["PATH"], env["TMPDIR"] = h.getenv("PATH"), h.tmpDir()
	out := make([]string, 0, len(env))
	for _, k := range slices.Sorted(maps.Keys(env)) {
		out = append(out, k+"="+env[k])
	}
	return out
}

func (h *harness) golangciBuildEnv(bin string) []string {
	env := []string{"GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=", "GOOS=", "GOARCH=", "GOEXPERIMENT=", "CGO_ENABLED=", "TMPDIR=" + h.tmpDir(), "GOBIN=" + bin}
	if v, ok := h.repoEnv["GOTOOLCHAIN"]; ok {
		env = append(env, "GOTOOLCHAIN="+v)
	}
	return env
}

func (h *harness) tmpDir() string {
	dir := filepath.Join(h.cache, "tmp", h.slug)
	_ = os.MkdirAll(dir, 0o750)
	return dir
}

func (h *harness) public(s string) string {
	s = h.redact(s)
	s = strings.ReplaceAll(s, h.cache, "$ACCEPT_CACHE")
	s = strings.ReplaceAll(s, h.root, "$VXC")
	if h.home != "" {
		s = strings.ReplaceAll(s, h.home, "~")
	}
	return s
}

func (h *harness) publicArgv(argv []string) []string {
	out := make([]string, len(argv))
	for i, a := range argv {
		out[i] = h.public(a)
	}
	if len(out) > 0 {
		out[0] = filepath.Base(argv[0])
	}
	return out
}

func (h *harness) run(ctx context.Context, e execEnv, logPath, name, dir, label string, stdout io.Writer, argv ...string) Step {
	st := Step{Name: name, Command: h.publicArgv(argv), Dir: label, Env: e.shown}
	if err := os.MkdirAll(filepath.Dir(logPath), 0o750); err != nil {
		st.Exit, st.Error = -1, err.Error()
		return st
	}
	lf, err := os.Create(logPath)
	if err != nil {
		st.Exit, st.Error = -1, err.Error()
		return st
	}
	defer lf.Close()
	if stdout == nil {
		stdout = lf
	}
	ctx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()
	s, err := measure.RunIsolated(ctx, h.now, dir, e.environ, stdout, lf, argv...)
	if rerr := h.redactFile(logPath); rerr != nil && err == nil {
		err = rerr
	}
	if err != nil {
		st.Exit, st.Error = -1, h.public(err.Error())
		return st
	}
	st.Exit, st.WallMs, st.CPUMs = s.Exit, s.Wall.Milliseconds(), (s.User + s.Sys).Milliseconds()
	st.MaxRSSKiB, st.TreeRSSKiB = s.MaxRSSKiB, s.TreeRSSKiB
	return st
}

func (h *harness) output(ctx context.Context, dir string, argv ...string) (string, error) {
	return h.outputEnv(ctx, dir, h.hostEnv(), argv...)
}

func (h *harness) outputEnv(ctx context.Context, dir string, env []string, argv ...string) (string, error) {
	bin, err := lookPath(argv[0], env, dir)
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, bin, argv[1:]...)
	cmd.Dir = dir
	cmd.Env = env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w: %s", strings.Join(argv, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

func (h *harness) clone(ctx context.Context, r Repo) (string, error) {
	dir := filepath.Join(h.cache, "repos", slug(r.Repo))
	if head, err := h.output(ctx, dir, "git", "rev-parse", "HEAD"); err == nil && head == r.Commit {
		if st, err := h.output(ctx, dir, "git", "status", "--porcelain"); err == nil && st == "" {
			return dir, nil
		}
	}
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	for _, argv := range [][]string{
		{"git", "init", "-q"},
		{"git", "remote", "add", "origin", "https://github.com/" + r.Repo + ".git"},
		{"git", "fetch", "-q", "--depth", "1", "origin", r.Commit},
		{"git", "-c", "advice.detachedHead=false", "checkout", "-q", "--detach", "FETCH_HEAD"},
	} {
		if _, err := h.output(ctx, dir, argv...); err != nil {
			return "", err
		}
	}
	head, err := h.output(ctx, dir, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	if head != r.Commit {
		return "", fmt.Errorf("%s: checked out %s, want %s", r.Repo, head, r.Commit)
	}
	goBin := "go"
	if hg, err := h.hostGo(ctx); err == nil {
		goBin = filepath.Join(hg.root, "bin", "go")
	}
	if _, err := h.output(ctx, dir, goBin, "mod", "download"); err != nil {
		fmt.Fprintf(h.log, "accept: %s: go mod download: %v\n", r.Repo, h.public(err.Error()))
	}
	return dir, nil
}

func (h *harness) copyTree(ctx context.Context, src, dst string) error {
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	_, err := h.output(ctx, "", "cp", "-a", "--reflink=auto", src, dst)
	return err
}

func fileSHA(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func (h *harness) tool(ctx context.Context, name, path string, versionArgs ...string) (Tool, error) {
	sum, err := fileSHA(path)
	if err != nil {
		return Tool{}, err
	}
	v, err := h.output(ctx, "", append([]string{path}, versionArgs...)...)
	if err != nil {
		return Tool{}, err
	}
	first, _, _ := strings.Cut(v, "\n")
	return Tool{Name: name, Version: first, SHA256: sum, Go: h.buildGo(ctx, path), Path: path}, nil
}

func (h *harness) buildGo(ctx context.Context, path string) string {
	v, err := h.output(ctx, "", "go", "version", path)
	if err != nil {
		return ""
	}
	_, after, ok := strings.Cut(v, ": ")
	if !ok {
		return ""
	}
	return strings.TrimSpace(after)
}

func (h *harness) golangciTool(ctx context.Context) (Tool, error) {
	h.golangciMu.Lock()
	defer h.golangciMu.Unlock()
	run := h.goVersion(ctx, h.root)
	t, ok := h.golangciBuilt[run]
	if !ok {
		var err error
		if t, err = h.findGolangci(ctx, run); err != nil {
			return Tool{}, err
		}
		if h.golangciBuilt == nil {
			h.golangciBuilt = map[string]Tool{}
		}
		h.golangciBuilt[run] = t
	}
	return t, nil
}

func (h *harness) findGolangci(ctx context.Context, run string) (Tool, error) {
	path := h.getenv("ACCEPT_GOLANGCI")
	if path == "" {
		p, err := h.buildGolangci(ctx, run)
		if err != nil {
			return Tool{}, err
		}
		path = p
	}
	if strings.Contains(path, "/shims/") {
		p, err := h.output(ctx, h.root, "mise", "which", "golangci-lint")
		if err != nil {
			return Tool{}, err
		}
		path = p
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return Tool{}, err
	}
	t, err := h.tool(ctx, "golangci-lint", real, "version")
	if err != nil {
		return Tool{}, err
	}
	if !strings.Contains(t.Version, " "+golangciVersion+" ") {
		return Tool{}, fmt.Errorf("golangci-lint at %s is %q, want %s", h.public(real), t.Version, golangciVersion)
	}
	if t.Go != run {
		fmt.Fprintf(h.log, "vxaccept: golangci-lint at %s was built with %s, the run uses %s\n", h.public(real), cmp.Or(t.Go, "an unknown Go"), run)
	}
	return t, nil
}

func (h *harness) buildGolangci(ctx context.Context, goVersion string) (string, error) {
	bin := filepath.Join(h.cache, "golangci-bin", golangciVersion+"-"+goVersion)
	path := filepath.Join(bin, "golangci-lint")
	if _, err := os.Stat(path); err == nil && h.buildGo(ctx, path) == goVersion {
		return path, nil
	}
	mod := golangciModule + "@v" + golangciVersion
	out, err := h.output(ctx, h.cache, "go", "mod", "download", "-json", mod)
	if err != nil {
		return "", err
	}
	var dl struct{ Sum string }
	if err := json.Unmarshal([]byte(out), &dl); err != nil {
		return "", fmt.Errorf("go mod download %s: %w", mod, err)
	}
	if dl.Sum != golangciSum {
		return "", fmt.Errorf("go mod download %s: sum %s, want %s", mod, dl.Sum, golangciSum)
	}
	if err := os.MkdirAll(bin, 0o750); err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, "go", "install", "-trimpath", golangciModule+"/cmd/golangci-lint@v"+golangciVersion)
	cmd.Dir = h.cache
	cmd.Env = append(cmd.Environ(), h.golangciBuildEnv(bin)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go install golangci-lint %s: %w: %s", golangciVersion, err, out)
	}
	return path, nil
}

func (h *harness) buildVxc(ctx context.Context) (vxcTools, error) {
	h.buildOnce.Do(func() {
		h.vxc, h.buildErr = h.build(ctx)
	})
	return h.vxc, h.buildErr
}

var vxcBinaries = []string{"vxc", "vxlint", "vxfmt"}

func (h *harness) build(ctx context.Context) (vxcTools, error) {
	if dir := h.getenv("ACCEPT_VXC_BIN"); dir != "" {
		bin, err := filepath.Abs(dir)
		if err != nil {
			return vxcTools{}, err
		}
		commit := h.getenv("ACCEPT_VXC_COMMIT")
		if commit == "" {
			return vxcTools{}, errors.New("ACCEPT_VXC_BIN needs ACCEPT_VXC_COMMIT, the vxc commit its tools were built from")
		}
		if !allExist(bin, vxcBinaries) {
			return vxcTools{}, fmt.Errorf("ACCEPT_VXC_BIN %s must hold %s", h.public(bin), strings.Join(vxcBinaries, ", "))
		}
		return h.vxcVersions(ctx, bin, commit)
	}
	src := h.root
	if v := h.getenv("ACCEPT_VXC"); v != "" {
		src = v
	}
	commit, err := h.output(ctx, src, "git", "rev-parse", "HEAD")
	if err != nil {
		return vxcTools{}, err
	}
	dirty := false
	if st, err := h.output(ctx, src, "git", "status", "--porcelain", "--untracked-files=no"); err == nil && st != "" {
		commit += "-dirty"
		dirty = true
	}
	bin := filepath.Join(h.cache, "bin", commit)
	if err := os.MkdirAll(bin, 0o750); err != nil {
		return vxcTools{}, err
	}
	if dirty || !allExist(bin, vxcBinaries) {
		cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-buildvcs=false", "-o", bin+string(filepath.Separator), "./cmd/vxc", "./lint/cmd/vxlint", "./fmt/cmd/vxfmt")
		cmd.Dir = src
		cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=local", "GOFLAGS=", "GOOS=", "GOARCH=", "GOEXPERIMENT=")
		if out, err := cmd.CombinedOutput(); err != nil {
			return vxcTools{}, fmt.Errorf("go build vxc: %w: %s", err, out)
		}
	}
	return h.vxcVersions(ctx, bin, commit)
}

func (h *harness) vxcVersions(ctx context.Context, bin, commit string) (vxcTools, error) {
	t := vxcTools{commit: commit}
	for _, x := range []struct {
		dst        *Tool
		name, flag string
	}{{&t.vxc, "vxc", "version"}, {&t.vxlint, "vxlint", "-version"}, {&t.vxfmt, "vxfmt", "version"}} {
		tl, err := h.tool(ctx, x.name, filepath.Join(bin, x.name), x.flag)
		if err != nil {
			return vxcTools{}, err
		}
		tl.Version = strings.TrimSpace(tl.Version + " (commit " + commit + ")")
		*x.dst = tl
	}
	return t, nil
}

func allExist(dir string, names []string) bool {
	for _, n := range names {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			return false
		}
	}
	return true
}

func (h *harness) goVersion(ctx context.Context, dir string) string {
	v, err := h.output(ctx, dir, "go", "env", "GOVERSION")
	if err != nil {
		return "unknown"
	}
	return v
}
