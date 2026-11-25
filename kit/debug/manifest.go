package debug

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	rtdebug "runtime/debug"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/memory"
	"github.com/zeebo/xxh3"
)

// Manifest is what a bundle needs to reproduce its run: the call, the allowlisted environment, the build, the input
// tree and the machine; never file contents or secrets.
type Manifest struct {
	Argv            []string          `json:"argv"`
	Cwd             string            `json:"cwd"`
	Env             map[string]string `json:"env"`
	Build           Build             `json:"build"`
	TreeXXH3        string            `json:"tree_xxh3,omitempty"`
	TreeFiles       int               `json:"tree_files,omitempty"`
	CPUModel        string            `json:"cpu_model"`
	NumCPU          int               `json:"num_cpu"`
	CgroupMemoryMax string            `json:"cgroup_memory_max,omitempty"`
	Config          []ConfigRow       `json:"config,omitempty"`
}

// Build identifies the binary of a run.
type Build struct {
	GoVersion      string `json:"go_version"`
	Path           string `json:"path"`
	Version        string `json:"version"`
	Revision       string `json:"revision,omitempty"`
	Modified       bool   `json:"modified,omitempty"`
	ExecutableXXH3 string `json:"executable_xxh3,omitempty"`
}

// ConfigRow is one configuration a run resolved: where it came from and the settings in effect.
type ConfigRow struct {
	Source   string          `json:"source"`
	Resolved json.RawMessage `json:"resolved"`
}

var configs []ConfigRow

// RecordConfig sets the resolved configuration of source in the manifest of an active debug run; the last call wins.
func RecordConfig(source string, resolved any) {
	if !on.Load() {
		return
	}
	b, err := json.Marshal(resolved)
	if err != nil {
		b, _ = json.Marshal(map[string]string{"error": err.Error()})
	}
	row := ConfigRow{Source: source, Resolved: json.RawMessage(redactUserinfo(string(b)))}
	mu.Lock()
	defer mu.Unlock()
	if i := slices.IndexFunc(configs, func(c ConfigRow) bool { return c.Source == source }); i >= 0 {
		configs[i] = row
		return
	}
	configs = append(configs, row)
}

func newManifest(environ []string, readfile func(string) ([]byte, error)) Manifest {
	cwd, _ := os.Getwd()
	m := Manifest{
		Argv:            redactAll(os.Args),
		Cwd:             cwd,
		Env:             allowedEnv(environ),
		Build:           buildInfo(),
		CPUModel:        cpuModel(readfile),
		NumCPU:          runtime.NumCPU(),
		CgroupMemoryMax: memory.CgroupMemoryMax(readfile),
	}
	return m
}

func (m *Manifest) complete() {
	m.TreeXXH3, m.TreeFiles = TreeHash(m.Cwd)
	if exe, err := os.Executable(); err == nil {
		m.Build.ExecutableXXH3 = FileHash(exe)
	}
	mu.Lock()
	m.Config = slices.Clone(configs)
	mu.Unlock()
}

var envPrefixes = []string{"GO", "CGO_", "VXC_"}

var envDenied = []string{"TOKEN", "SECRET", "PASSWORD", "PASSWD", "CREDENTIAL", "AUTH", "KEY", "COOKIE", "GOOGLE"}

func allowedEnv(environ []string) map[string]string {
	env := map[string]string{}
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok && RecordsEnv(k) {
			env[k] = redactUserinfo(v)
		}
	}
	return env
}

// RecordsEnv reports whether a manifest records the environment variable key: GO*, CGO_* and VXC_* names that do not
// look like a secret.
func RecordsEnv(key string) bool {
	if !slices.ContainsFunc(envPrefixes, func(p string) bool { return strings.HasPrefix(key, p) }) {
		return false
	}
	up := strings.ToUpper(key)
	return !slices.ContainsFunc(envDenied, func(d string) bool { return strings.Contains(up, d) })
}

func redactAll(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = redactUserinfo(a)
	}
	return out
}

// Redacted reports whether v held a URL credential that a manifest replaced.
func Redacted(v string) bool { return strings.Contains(v, redactedUserinfo) }

const redactedUserinfo = "://REDACTED@"

func redactUserinfo(v string) string {
	var b strings.Builder
	for {
		i := strings.Index(v, "://")
		if i < 0 {
			b.WriteString(v)
			return b.String()
		}
		b.WriteString(v[:i+3])
		v = v[i+3:]
		end := strings.IndexAny(v, "/,|; \t")
		if end < 0 {
			end = len(v)
		}
		if at := strings.LastIndexByte(v[:end], '@'); at >= 0 {
			b.WriteString("REDACTED")
			v = v[at:]
		}
	}
}

func buildInfo() Build {
	b := Build{GoVersion: runtime.Version()}
	info, ok := rtdebug.ReadBuildInfo()
	if !ok {
		return b
	}
	b.Path, b.Version = info.Main.Path, info.Main.Version
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			b.Revision = s.Value
		case "vcs.modified":
			b.Modified = s.Value == "true"
		}
	}
	return b
}

func cpuModel(readfile func(string) ([]byte, error)) string {
	info, err := readfile("/proc/cpuinfo")
	if err != nil {
		return runtime.GOARCH
	}
	for line := range strings.Lines(string(info)) {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == "model name" {
			return strings.TrimSpace(v)
		}
	}
	return runtime.GOARCH
}

// TreeHash hashes the Go inputs under root (Go files, module and workspace files, lint configs) as the go tool walks
// them; it returns the hash and the file count, or empty when the walk fails.
func TreeHash(root string) (string, int) {
	if root == "" {
		return "", 0
	}
	h := xxh3.New()
	n := 0
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !treeInput(name) {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		_, _ = io.WriteString(h, filepath.ToSlash(rel))
		_, _ = io.WriteString(h, "\x00"+FileHash(p)+"\n")
		n++
		return nil
	})
	if err != nil {
		return "", 0
	}
	sum := h.Sum128().Bytes()
	return hex.EncodeToString(sum[:]), n
}

func treeInput(name string) bool {
	switch {
	case strings.HasSuffix(name, ".go"), name == "go.mod", name == "go.sum", name == "go.work", name == "go.work.sum":
		return true
	case name == "vxc.yml", name == "vxc.yaml", name == "staticcheck.conf":
		return true
	default:
		return strings.HasPrefix(name, ".golangci.") || strings.HasPrefix(name, ".vx")
	}
}

// FileHash is the xxh3-128 of a file's content in hex, empty when it cannot be read.
func FileHash(path string) string {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	h := xxh3.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	sum := h.Sum128().Bytes()
	return hex.EncodeToString(sum[:])
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}
