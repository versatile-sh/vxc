package probe

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/kit/port"
)

// KitLoaded is the outcome of one kit/load run: package counts and the time of go env and of the load itself.
type KitLoaded struct {
	Packages int
	Roots    int
	Errors   int
	Env      time.Duration
	Elapsed  time.Duration
}

// KitLoadOptions selects test variants, the worker count and the kit/load cache directory.
type KitLoadOptions struct {
	Test     bool
	Workers  int
	CacheDir string
}

// KitLoad runs go env -json in dir for the build settings, then kit/load on pattern, timed with now.
func KitLoad(ctx context.Context, now port.Clock, dir, pattern string, o KitLoadOptions) (KitLoaded, error) {
	start := now()
	cmd := exec.CommandContext(ctx, "go", "env", "-json")
	cmd.Dir = dir
	raw, err := cmd.Output()
	if err != nil {
		return KitLoaded{}, fmt.Errorf("go env: %w", err)
	}
	env := map[string]string{}
	if err := json.Unmarshal(raw, &env); err != nil {
		return KitLoaded{}, err
	}
	cfg := load.FromGoEnv(env, dir)
	cfg.Tests, cfg.Workers, cfg.CacheDir = o.Test, o.Workers, o.CacheDir
	out := KitLoaded{Env: now().Sub(start)}
	res, err := load.Load(cfg, pattern)
	if err != nil {
		return KitLoaded{}, err
	}
	out.Elapsed = now().Sub(start) - out.Env
	out.Packages, out.Roots = len(res.Packages), len(res.Roots)
	for _, p := range res.Packages {
		if p.Err != nil {
			out.Errors++
		}
	}
	return out, nil
}
