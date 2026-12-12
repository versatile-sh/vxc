package build

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/versatile-sh/vxc/kit/load"
)

type embedConfig struct {
	Patterns map[string][]string
	Files    map[string]string
}

func resolveEmbed(dir string, patterns []string) (embedConfig, error) {
	byPattern, err := load.ResolveEmbedPatterns(dir, patterns)
	if err != nil {
		return embedConfig{}, fmt.Errorf("%w: //go:embed: %w", ErrUnsupported, err)
	}
	cfg := embedConfig{Patterns: byPattern, Files: map[string]string{}}
	for _, files := range byPattern {
		for _, rel := range files {
			cfg.Files[rel] = filepath.Join(dir, filepath.FromSlash(rel))
		}
	}
	return cfg, nil
}

func (c compiler) embedcfg(name string, cfg embedConfig) ([]string, error) {
	if len(cfg.Patterns) == 0 {
		return nil, nil
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	file := filepath.Join(c.work, name+".embedcfg")
	if err := os.WriteFile(file, data, 0o600); err != nil {
		return nil, err
	}
	return []string{"-embedcfg", file}, nil
}
