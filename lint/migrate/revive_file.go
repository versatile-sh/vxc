package migrate

import (
	"encoding/json"
	"path/filepath"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// ReviveFile translates a revive configuration file, read as revive 1.17.1 reads it with -config, into a vxlint configuration
// that runs the hosted revive with those settings and no other rule.
func ReviveFile(path string, s typedapi.ReviveSettings) (*Result, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var opts map[string]any
	if err := json.Unmarshal(raw, &opts); err != nil {
		return nil, err
	}
	p := plan{typedOpts: map[string]map[string]any{"revive": opts}}
	p.useTyped(filepath.Base(path), "revive", []string{"revive"}, Migrated, "")
	cfg, err := p.render()
	if err != nil {
		return nil, err
	}
	return &Result{Sources: []Source{{Path: path, Kind: "revive"}}, Config: cfg}, nil
}
