package config

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// KeyError is a mapping key the target does not declare, with the closest key it does declare.
type KeyError struct {
	Line int
	Key  string
	Hint string
}

// Error returns the key and, when one is close, the suggestion.
func (e KeyError) Error() string {
	if e.Hint == "" {
		return fmt.Sprintf("unknown key %q", e.Key)
	}
	return fmt.Sprintf("unknown key %q; did you mean %q?", e.Key, e.Hint)
}

var (
	unmarshaler = reflect.TypeFor[yaml.Unmarshaler]()
	nodeType    = reflect.TypeFor[yaml.Node]()
)

// UnknownKeys walks n against the yaml tags of t and returns every mapping key t does not declare, in file order.
func UnknownKeys(n *yaml.Node, t reflect.Type) []KeyError {
	var out []KeyError
	walk(n, t, &out)
	return out
}

// UnknownIn returns the keys of the mapping n that are not in known, in file order.
func UnknownIn(n *yaml.Node, known []string) []KeyError {
	var out []KeyError
	for _, k := range mappingKeys(n) {
		if !slices.Contains(known, k.Value) {
			out = append(out, KeyError{Line: k.Line, Key: k.Value, Hint: Suggest(k.Value, known)})
		}
	}
	return out
}

func walk(n *yaml.Node, t reflect.Type, out *[]KeyError) {
	if n == nil {
		return
	}
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		n = n.Content[0]
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nodeType || reflect.PointerTo(t).Implements(unmarshaler) {
		return
	}
	switch t.Kind() {
	case reflect.Struct:
		fields, known := tagged(t)
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			ft, ok := fields[k.Value]
			if !ok {
				*out = append(*out, KeyError{Line: k.Line, Key: k.Value, Hint: Suggest(k.Value, known)})
				continue
			}
			walk(n.Content[i+1], ft, out)
		}
	case reflect.Map:
		for i := 0; i+1 < len(n.Content); i += 2 {
			walk(n.Content[i+1], t.Elem(), out)
		}
	case reflect.Slice, reflect.Array:
		if n.Kind == yaml.SequenceNode {
			for _, c := range n.Content {
				walk(c, t.Elem(), out)
			}
		}
	}
}

func tagged(t reflect.Type) (map[string]reflect.Type, []string) {
	out := map[string]reflect.Type{}
	var names []string
	for i := range t.NumField() {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		if name == "-" || !f.IsExported() {
			continue
		}
		if name == "" {
			name = strings.ToLower(f.Name)
		}
		out[name] = f.Type
		names = append(names, name)
	}
	slices.Sort(names)
	return out, names
}

func mappingKeys(n *yaml.Node) []*yaml.Node {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		n = n.Content[0]
	}
	var out []*yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		out = append(out, n.Content[i])
	}
	return out
}

// Suggest returns the name of known closest to name by edit distance, or "" when none is within a third of its length (at
// least two edits).
func Suggest(name string, known []string) string {
	best, bestD := "", max(2, len(name)/3)+1
	for _, k := range known {
		if d := distance(name, k); d < bestD {
			best, bestD = k, d
		}
	}
	return best
}

func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}
