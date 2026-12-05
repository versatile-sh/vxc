package typedapi

import "encoding/json"

// MusttagSettings are the linters.settings.musttag keys of golangci-lint 2.15.0.
type MusttagSettings struct {
	Functions []MusttagFunction `json:"functions"`
}

// MusttagFunction is one functions entry: a function whose argument at ArgPos must carry the struct tag Tag.
type MusttagFunction struct {
	Name   string `json:"name"`
	Tag    string `json:"tag"`
	ArgPos int    `json:"arg-pos"`
}

// DecodeMusttag decodes a linters.settings.musttag block as golangci-lint does: a key a functions entry does not declare is ignored.
func DecodeMusttag(m map[string]any) (MusttagSettings, error) {
	return DecodeSettings[MusttagSettings]("musttag", musttagKnownKeys(m))
}

func musttagKnownKeys(m map[string]any) map[string]any {
	if raw, err := json.Marshal(m); err == nil {
		var norm map[string]any
		if json.Unmarshal(raw, &norm) == nil {
			m = norm
		}
	}
	fns, ok := m["functions"].([]any)
	if !ok {
		return m
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	kept := make([]any, len(fns))
	for i, f := range fns {
		entry, ok := f.(map[string]any)
		if !ok {
			kept[i] = f
			continue
		}
		e := map[string]any{}
		for _, k := range []string{"name", "tag", "arg-pos"} {
			if v, ok := entry[k]; ok {
				e[k] = v
			}
		}
		kept[i] = e
	}
	out["functions"] = kept
	return out
}
