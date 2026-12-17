package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
)

var moduleEnv = []string{"GO111MODULE", "GOPROXY", "GOSUMDB", "GONOSUMDB", "GONOPROXY", "GOPRIVATE", "GOINSECURE", "GOVCS"}

func (o options) goAccepts(ctx context.Context, dir string, res *load.Result, cfg load.Config, env map[string]string) error {
	known := ""
	if state := res.ModuleState(); state != "" && cfg.CacheDir != "" {
		h := sha256.New()
		fmt.Fprintf(h, "go accepts 1\x00%s\x00", state)
		for _, k := range append([]string{"GOVERSION", "GOFLAGS", "GOWORK", "GOMODCACHE"}, moduleEnv...) {
			fmt.Fprintf(h, "%s=%s\x00", k, env[k])
		}
		known = filepath.Join(cfg.CacheDir, "accepted", hex.EncodeToString(h.Sum(nil)))
		if fileExists(known) {
			touch(known)
			return nil
		}
	}
	args := []string{"list", "-e", "-deps", "-test", "-buildvcs=false", "-f", "{{if .Error}}{{.ImportPath}}{{end}}"}
	if len(cfg.Tags) > 0 {
		args = append(args, "-tags="+strings.Join(cfg.Tags, ","))
	}
	out, err := command(ctx, dir, "go", append(args, o.patterns...)...).Output()
	if err != nil {
		return fmt.Errorf("go list: %w", err)
	}
	ours := res.Failed()
	for line := range strings.Lines(string(out)) {
		if path, _, _ := strings.Cut(strings.TrimSpace(line), " ["); path != "" && !slices.Contains(ours, strings.TrimSuffix(path, ".test")) {
			return fmt.Errorf("go list refuses %s", path)
		}
	}
	if known != "" && os.MkdirAll(filepath.Dir(known), 0o750) == nil && os.WriteFile(known, nil, 0o600) == nil {
		trimGoEnv(filepath.Dir(known))
	}
	return nil
}
