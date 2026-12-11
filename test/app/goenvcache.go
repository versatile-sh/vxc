package app

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const goEnvCacheKeep = 256

var goEnvPrefixes = []string{"GO", "CGO_", "PKG_CONFIG", "MISE_", "ASDF_"}

var goEnvNames = []string{"CC", "CXX", "AR", "FC", "HOME", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "APPDATA", "LOCALAPPDATA", "USERPROFILE"}

func goEnvDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "vxc", "goenv")
}

func goEnvKey(dir string) (string, bool) {
	if os.Getenv("VXTEST_GOENV_CACHE") == "off" {
		return "", false
	}
	bin, err := exec.LookPath("go")
	if err != nil {
		return "", false
	}
	h := sha256.New()
	put := func(parts ...string) {
		for _, p := range parts {
			h.Write([]byte(strconv.Itoa(len(p))))
			h.Write([]byte{':'})
			h.Write([]byte(p))
		}
	}
	put("vxtest-goenv-v1", dir, bin)
	real := resolveLinks(bin)
	info, err := os.Stat(real)
	if err != nil {
		return "", false
	}
	put(real, strconv.FormatInt(info.Size(), 10), strconv.FormatInt(info.ModTime().UnixNano(), 10))
	var vars []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if slices.Contains(goEnvNames, name) || slices.ContainsFunc(goEnvPrefixes, func(p string) bool { return strings.HasPrefix(name, p) }) {
			vars = append(vars, kv)
		}
	}
	slices.Sort(vars)
	put(vars...)
	put(fileOrAbsent(goEnvFile()))
	put(nearest(dir, "go.mod"), nearest(dir, "go.work"))
	return hex.EncodeToString(h.Sum(nil)), true
}

func goEnvFile() string {
	if p := os.Getenv("GOENV"); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "go", "env")
}

func fileOrAbsent(path string) string {
	b, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return "absent"
	}
	return "present " + string(b)
}

func nearest(dir, name string) string {
	for d := dir; ; {
		if b, err := os.ReadFile(filepath.Clean(filepath.Join(d, name))); err == nil {
			return d + "\x00" + string(b)
		}
		up := filepath.Dir(d)
		if up == d {
			return "none"
		}
		d = up
	}
}

func readGoEnv(key string) ([]byte, bool) {
	root := goEnvDir()
	if root == "" {
		return nil, false
	}
	b, err := os.ReadFile(filepath.Clean(filepath.Join(root, key)))
	return b, err == nil && len(b) > 0
}

func writeGoEnv(key string, raw []byte) {
	root := goEnvDir()
	if root == "" || os.MkdirAll(root, 0o750) != nil {
		return
	}
	tmp, err := os.CreateTemp(root, ".tmp-")
	if err != nil {
		return
	}
	_, werr := tmp.Write(raw)
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), filepath.Join(root, key)) != nil {
		_ = os.Remove(tmp.Name())
		return
	}
	trimGoEnv(root)
}

func trimGoEnv(root string) {
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) <= goEnvCacheKeep {
		return
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int {
		ia, _ := a.Info()
		ib, _ := b.Info()
		if ia == nil || ib == nil {
			return 0
		}
		return ia.ModTime().Compare(ib.ModTime())
	})
	for _, e := range entries[:len(entries)-goEnvCacheKeep] {
		_ = os.Remove(filepath.Join(root, e.Name()))
	}
}
