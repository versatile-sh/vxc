// Package optionparity proves that each setting golangci-lint accepts for a linter vxlint runs natively changes vxlint's
// output as it changes golangci-lint's: a settings inventory, a recorder of the live ones and a gate that replays them.
package optionparity

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/versatile-sh/vxc/lint/coverage"
)

// Peer is the golangci-lint release whose schema the inventory is built from.
const Peer = "golangci-lint 2.15.0"

// SchemaModule and SchemaFile locate the schema in the module cache.
const (
	SchemaModule = "github.com/golangci/golangci-lint/v2@v2.15.0"
	SchemaFile   = "jsonschema/golangci.jsonschema.json"
)

// Point is one setting key of a linter, or one value of an enum key. Path joins keys with ".", "[]" marks the items of
// a list and "*" any key of a map; ID is the path, then "=" and the value for an enum value.
type Point struct {
	ID      string          `json:"id"`
	Path    string          `json:"path"`
	Type    string          `json:"type"`
	Value   *string         `json:"value,omitempty"`
	Default json.RawMessage `json:"default,omitempty"`
	Origin  string          `json:"origin,omitempty"`
}

// Linter is a linter or formatter vxlint covers itself, with every point golangci-lint's schema accepts for it.
type Linter struct {
	Name    string  `json:"name"`
	Kind    string  `json:"kind"`
	Status  string  `json:"status"`
	Section string  `json:"section"`
	Points  []Point `json:"points"`
}

// Inventory is the generated inventory.json.
type Inventory struct {
	Peer    string   `json:"peer"`
	Schema  string   `json:"schema"`
	SHA256  string   `json:"sha256"`
	Linters []Linter `json:"linters"`
}

//go:embed inventory.json
var inventoryJSON []byte

// Load returns the committed inventory.
func Load() (Inventory, error) {
	var inv Inventory
	err := json.Unmarshal(inventoryJSON, &inv)
	return inv, err
}

// Find returns the linter of the inventory named name.
func (inv Inventory) Find(name string) (Linter, bool) {
	i := slices.IndexFunc(inv.Linters, func(l Linter) bool { return l.Name == name })
	if i < 0 {
		return Linter{}, false
	}
	return inv.Linters[i], true
}

// Gated reports whether the inventory lists l: a linter the coverage table marks native or that runs vxc's own code by
// default (Ported), or a formatter vxfmt reproduces.
func Gated(l coverage.Linter, ported map[string]bool) bool {
	return (l.Kind == "linter" && (l.Status == coverage.Native || ported[l.Name])) || (l.Kind == "formatter" && l.Status == coverage.Vxfmt)
}

// Build derives the inventory from golangci-lint's schema, settings structs and runtime value lists, for every linter and
// formatter Gated lists.
func Build(src Sources, cov coverage.Inventory, ported map[string]bool) (Inventory, error) {
	var doc map[string]any
	if err := json.Unmarshal(src.Schema, &doc); err != nil {
		return Inventory{}, err
	}
	structs, err := parseStructs(src.Structs)
	if err != nil {
		return Inventory{}, err
	}
	sum := sha256.Sum256(src.Schema)
	inv := Inventory{Peer: Peer, Schema: SchemaModule + "/" + SchemaFile, SHA256: hex.EncodeToString(sum[:])}
	for _, l := range cov.Linters {
		if !Gated(l, ported) {
			continue
		}
		section := "linters"
		if l.Kind == "formatter" {
			section = "formatters"
		}
		settings, err := lookup(doc, "properties", section, "properties", "settings", "properties")
		if err != nil {
			return Inventory{}, err
		}
		entry := Linter{Name: l.Name, Kind: l.Kind, Status: string(l.Status), Section: section, Points: []Point{}}
		if node, ok := settings.(map[string]any)[l.Name]; ok {
			w := walker{doc: doc, seen: map[string]bool{}}
			if err := w.walk(node, ""); err != nil {
				return Inventory{}, fmt.Errorf("%s: %w", l.Name, err)
			}
			entry.Points = w.points
		}
		entry.Points = append(entry.Points, structs.missing(l.Name, entry.Points)...)
		extra, err := runtimeValues(l.Name, src.Values, entry.Points)
		if err != nil {
			return Inventory{}, err
		}
		entry.Points = append(entry.Points, extra...)
		inv.Linters = append(inv.Linters, entry)
	}
	slices.SortFunc(inv.Linters, func(a, b Linter) int { return strings.Compare(a.Name, b.Name) })
	return inv, nil
}

// Marshal renders the inventory as it is committed.
func (inv Inventory) Marshal() ([]byte, error) {
	b, err := json.MarshalIndent(inv, "", " ")
	return append(b, '\n'), err
}

func lookup(v any, keys ...string) (any, error) {
	for _, k := range keys {
		m, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("schema: %s is not an object", k)
		}
		if v, ok = m[k]; !ok {
			return nil, fmt.Errorf("schema: no %s", k)
		}
	}
	return v, nil
}

type walker struct {
	doc    map[string]any
	seen   map[string]bool
	points []Point
}

func (w *walker) resolve(n map[string]any) (map[string]any, error) {
	for depth := 0; ; depth++ {
		ref, ok := n["$ref"].(string)
		if !ok {
			return n, nil
		}
		if depth > 16 {
			return nil, fmt.Errorf("schema: $ref loop at %s", ref)
		}
		v, err := lookup(w.doc, strings.Split(strings.TrimPrefix(ref, "#/"), "/")...)
		if err != nil {
			return nil, err
		}
		m, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("schema: %s is not an object", ref)
		}
		n = m
	}
}

func (w *walker) add(p Point) {
	if !w.seen[p.ID] {
		w.seen[p.ID] = true
		w.points = append(w.points, p)
	}
}

func (w *walker) walk(v any, path string) error {
	raw, ok := v.(map[string]any)
	if !ok {
		return fmt.Errorf("schema: %s is not an object", path)
	}
	n, err := w.resolve(raw)
	if err != nil {
		return err
	}
	def, err := defaultOf(raw, n)
	if err != nil {
		return err
	}
	if enum, ok := n["enum"].([]any); ok {
		for _, e := range enum {
			s := fmt.Sprint(e)
			w.add(Point{ID: path + "=" + s, Path: path, Type: "enum", Value: &s, Default: def})
		}
		return nil
	}
	props, _ := n["properties"].(map[string]any)
	pattern, _ := n["patternProperties"].(map[string]any)
	for _, key := range []string{"anyOf", "oneOf"} {
		if alts, ok := n[key].([]any); ok && len(props) == 0 && len(pattern) == 0 {
			for _, a := range alts {
				if err := w.walk(a, path); err != nil {
					return err
				}
			}
			return nil
		}
	}
	typ, _ := n["type"].(string)
	switch {
	case len(props) > 0 || len(pattern) > 0:
		for _, k := range sortedKeys(props) {
			if err := w.walk(props[k], join(path, k)); err != nil {
				return err
			}
		}
		for _, k := range sortedKeys(pattern) {
			if err := w.walk(pattern[k], join(path, "*")); err != nil {
				return err
			}
		}
		return nil
	case typ == "array" && n["items"] != nil:
		return w.walk(n["items"], path+"[]")
	}
	if typ == "" {
		typ = "any"
	}
	w.add(Point{ID: path, Path: path, Type: typ, Default: def})
	return nil
}

func defaultOf(nodes ...map[string]any) (json.RawMessage, error) {
	for _, n := range nodes {
		if d, ok := n["default"]; ok {
			return json.Marshal(d)
		}
	}
	return nil, nil
}

func join(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
