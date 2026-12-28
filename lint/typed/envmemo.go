package typed

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/versatile-sh/vxc/kit/goenv"
)

func memoEnv(ctx context.Context, cacheDir, dir string, environ []string, run func(context.Context, string) (Env, error)) (Env, error) {
	key, ok := goenv.Key(dir, environ)
	if !ok || cacheDir == "" {
		return run(ctx, dir)
	}
	file := filepath.Join(cacheDir, "env", key)
	if raw, err := os.ReadFile(filepath.Clean(file)); err == nil {
		var env Env
		if json.Unmarshal(raw, &env) == nil {
			return env, nil
		}
	}
	env, err := run(ctx, dir)
	if err != nil {
		return env, err
	}
	if raw, err := json.Marshal(env); err == nil && os.MkdirAll(filepath.Dir(file), 0o750) == nil {
		if tmp, err := os.CreateTemp(filepath.Dir(file), "tmp-"); err == nil {
			_, werr := tmp.Write(raw)
			if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), file) != nil {
				_ = os.Remove(tmp.Name())
			}
		}
	}
	return env, nil
}
