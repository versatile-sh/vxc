// Package golangcisettings decodes the linters and formatters settings of a golangci-lint configuration as golangci-lint
// 2.15.0 does, with viper 1.12 and mapstructure 1.5.0 onto its defaults, and a version 1 one as its migrate does.
package golangcisettings

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/golangcisettings/internal/toml"
	viperhooks "github.com/versatile-sh/vxc/kit/golangcisettings/internal/upstream/go-viper/mapstructure"
	"github.com/versatile-sh/vxc/kit/golangcisettings/internal/upstream/mitchellh/mapstructure"
)

// Section names a settings mapping of a golangci-lint configuration.
type Section string

// The settings mappings golangci-lint decodes.
const (
	Linters    Section = "linters.settings"
	Formatters Section = "formatters.settings"
	V1         Section = "linters-settings"
)

// Formatter reports whether a version 1 linters-settings entry belongs to formatters.settings in version 2.
func Formatter(name string) bool {
	return slices.Contains([]string{"gci", "gofmt", "gofumpt", "goimports", "golines"}, name)
}

//go:embed schema.json
var schemaJSON []byte

// Node is one type of golangci-lint's settings structs: a kind, the element of a pointer, slice or map, and the fields
// of a struct by their mapstructure keys.
type Node struct {
	Kind   string  `json:"kind"`
	Name   string  `json:"name,omitempty"`
	Text   bool    `json:"text,omitempty"`
	Elem   *Node   `json:"elem,omitempty"`
	Fields []Field `json:"fields,omitempty"`
}

// Field is one field of a struct Node.
type Field struct {
	Key  string `json:"key"`
	Go   string `json:"go"`
	Tag  string `json:"tag"`
	Type *Node  `json:"type"`
}

// Schema is golangci-lint 2.15.0's settings structs and their defaults, as the golangci-lint probe of lint/migrate prints them.
type Schema struct {
	V2 struct {
		Linters    *Node `json:"linters"`
		Formatters *Node `json:"formatters"`
	} `json:"v2"`
	V1 struct {
		Linters *Node `json:"linters"`
	} `json:"v1"`
	Defaults struct {
		Linters    map[string]any `json:"linters"`
		Formatters map[string]any `json:"formatters"`
	} `json:"defaults"`
}

type compiled struct {
	schema   Schema
	types    map[Section]reflect.Type
	text     map[reflect.Type]bool
	typ      map[*Node]reflect.Type
	nodes    map[Section]*Node
	defaults map[Section]map[string]any
}

var load = sync.OnceValues(func() (*compiled, error) {
	c := &compiled{types: map[Section]reflect.Type{}, text: map[reflect.Type]bool{}, typ: map[*Node]reflect.Type{}, nodes: map[Section]*Node{}, defaults: map[Section]map[string]any{}}
	if err := json.Unmarshal(schemaJSON, &c.schema); err != nil {
		return nil, err
	}
	c.nodes[Linters], c.nodes[Formatters], c.nodes[V1] = c.schema.V2.Linters, c.schema.V2.Formatters, c.schema.V1.Linters
	c.defaults[Linters], c.defaults[Formatters] = c.schema.Defaults.Linters, c.schema.Defaults.Formatters
	for s, n := range c.nodes {
		if n == nil {
			return nil, fmt.Errorf("golangci-lint settings schema: no %s", s)
		}
		t, err := c.typeOf(n)
		if err != nil {
			return nil, err
		}
		c.types[s] = rooted(s, t)
	}
	return c, nil
})

// Load returns golangci-lint 2.15.0's settings schema.
func Load() (Schema, error) {
	c, err := load()
	if err != nil {
		return Schema{}, err
	}
	return c.schema, nil
}

func rooted(s Section, t reflect.Type) reflect.Type {
	keys := strings.Split(string(s), ".")
	for i := len(keys) - 1; i >= 0; i-- {
		t = reflect.StructOf([]reflect.StructField{{Name: "F", Type: t, Tag: reflect.StructTag(`mapstructure:"` + keys[i] + `"`)}})
	}
	return t
}

var scalars = map[string]reflect.Type{
	"string":   reflect.TypeFor[string](),
	"bool":     reflect.TypeFor[bool](),
	"int":      reflect.TypeFor[int](),
	"int8":     reflect.TypeFor[int8](),
	"int16":    reflect.TypeFor[int16](),
	"int32":    reflect.TypeFor[int32](),
	"int64":    reflect.TypeFor[int64](),
	"uint":     reflect.TypeFor[uint](),
	"uint8":    reflect.TypeFor[uint8](),
	"uint16":   reflect.TypeFor[uint16](),
	"uint32":   reflect.TypeFor[uint32](),
	"uint64":   reflect.TypeFor[uint64](),
	"float32":  reflect.TypeFor[float32](),
	"float64":  reflect.TypeFor[float64](),
	"duration": reflect.TypeFor[time.Duration](),
	"any":      reflect.TypeFor[any](),
}

func (c *compiled) typeOf(n *Node) (reflect.Type, error) {
	t, err := c.structural(n)
	if err != nil {
		return nil, err
	}
	if n.Text {
		c.text[t] = true
	}
	c.typ[n] = t
	return t, nil
}

func (c *compiled) structural(n *Node) (reflect.Type, error) {
	if t, ok := scalars[n.Kind]; ok {
		return t, nil
	}
	var elem reflect.Type
	if n.Elem != nil {
		var err error
		if elem, err = c.typeOf(n.Elem); err != nil {
			return nil, err
		}
	}
	switch n.Kind {
	case "ptr":
		return reflect.PointerTo(elem), nil
	case "slice":
		return reflect.SliceOf(elem), nil
	case "map":
		return reflect.MapOf(reflect.TypeFor[string](), elem), nil
	case "struct":
		fields := make([]reflect.StructField, 0, len(n.Fields))
		for _, f := range n.Fields {
			t, err := c.typeOf(f.Type)
			if err != nil {
				return nil, err
			}
			fields = append(fields, reflect.StructField{Name: f.Go, Type: t, Tag: reflect.StructTag(f.Tag)})
		}
		return reflect.StructOf(fields), nil
	}
	return nil, fmt.Errorf("golangci-lint settings schema: unknown kind %q", n.Kind)
}

// Error is a settings value golangci-lint cannot decode; Messages are mapstructure's, one per value.
type Error struct {
	Section  Section
	Messages []string
}

// Error words it as golangci-lint 2.15.0 run and golangci-lint migrate do.
func (e *Error) Error() string {
	if e.Section == V1 {
		return "decoding configuration file: decoding failed due to the following error(s):\n\n" + strings.Join(e.Messages, "\n")
	}
	points := make([]string, len(e.Messages))
	for i, m := range e.Messages {
		points[i] = "* " + m
	}
	slices.Sort(points)
	return fmt.Sprintf("can't load config: can't unmarshal config by viper (flags, file): %d error(s) decoding:\n\n%s", len(points), strings.Join(points, "\n"))
}

// Names returns the settings entries, linters or formatters, that hold a value golangci-lint cannot decode.
func (e *Error) Names() []string {
	var out []string
	for _, m := range e.Messages {
		_, name, ok := strings.Cut(m, "'")
		if !ok {
			continue
		}
		for _, s := range []Section{Linters, Formatters, V1} {
			if rest, ok := strings.CutPrefix(name, string(s)+"."); ok {
				if i := strings.IndexAny(rest, ".['"); i >= 0 {
					rest = rest[:i]
				}
				if !slices.Contains(out, rest) {
					out = append(out, rest)
				}
				break
			}
		}
	}
	slices.Sort(out)
	return out
}

func (c *compiled) hook() viperhooks.DecodeHookFunc {
	return viperhooks.ComposeDecodeHookFunc(
		viperhooks.StringToTimeDurationHookFunc(),
		viperhooks.StringToSliceHookFunc(","),
		viperhooks.TextUnmarshallerHookFunc(),
		func(from, to reflect.Type, data any) (any, error) {
			if from.Kind() == reflect.String && c.text[to] {
				return reflect.Zero(to).Interface(), nil
			}
			return data, nil
		},
	)
}

var typedMessages = sync.OnceValue(func() []*regexp.Regexp {
	return []*regexp.Regexp{
		regexp.MustCompile(`^'([^']*)' expected type '(.*)', got`),
		regexp.MustCompile(`^'([^']*)' cannot assign type "[^"]*" to map value field of type "(.*)"$`),
	}
})

func (c *compiled) rename(section Section, msg string) string {
	for _, re := range typedMessages() {
		m := re.FindStringSubmatchIndex(msg)
		if m == nil {
			continue
		}
		name, want := msg[m[2]:m[3]], msg[m[4]:m[5]]
		for {
			for _, n := range c.candidates(section, name) {
				if n.Name != "" && c.typ[n].String() == want {
					return msg[:m[4]] + n.Name + msg[m[5]:]
				}
			}
			i := strings.LastIndexAny(name, ".[")
			if i < 0 {
				return msg
			}
			name = name[:i]
		}
	}
	return msg
}

func (c *compiled) candidates(section Section, name string) []*Node {
	n := c.at(section, name)
	if n == nil {
		return nil
	}
	out := []*Node{n}
	if n.Elem != nil {
		out = append(out, n.Elem)
	}
	return out
}

func (c *compiled) at(section Section, name string) *Node {
	rest, ok := strings.CutPrefix(name, string(section))
	if !ok {
		return nil
	}
	n := c.nodes[section]
	for rest != "" {
		for n != nil && n.Kind == "ptr" {
			n = n.Elem
		}
		if n == nil {
			return nil
		}
		switch rest[0] {
		case '.':
			end := strings.IndexAny(rest[1:], ".[")
			if end < 0 {
				end = len(rest) - 1
			}
			i, ok := fieldFor(n, rest[1:1+end])
			if n.Kind != "struct" || !ok {
				return nil
			}
			n, rest = n.Fields[i].Type, rest[1+end:]
		case '[':
			end := strings.IndexByte(rest, ']')
			if end < 0 {
				return nil
			}
			n, rest = n.Elem, rest[end+1:]
		default:
			return nil
		}
	}
	for n != nil && n.Kind == "ptr" {
		n = n.Elem
	}
	return n
}

// Decode returns the settings mapping m of section as golangci-lint 2.15.0 reads it: a key it declares holds the value it
// decodes, in its spelling, and another key is kept as written; a version 1 mapping goes through migrate first.
func Decode(section Section, m map[string]any) (map[string]any, error) {
	if len(m) == 0 {
		return m, nil
	}
	m = localTimes(m).(map[string]any)
	if section == V1 {
		return decodeV1(m)
	}
	return decodeV2(section, Viper(m))
}

func localTimes(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = localTimes(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = localTimes(e)
		}
		return out
	}
	if t, ok := toml.From(v); ok {
		return t
	}
	return v
}

func decodeV2(section Section, m map[string]any) (map[string]any, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	root := reflect.New(c.types[section])
	defaults := map[string]any{}
	for k := range m {
		if i, ok := fieldFor(c.nodes[section], k); ok {
			key := c.nodes[section].Fields[i].Key
			defaults[key] = c.defaults[section][key]
		}
	}
	if err := seed(root.Interface(), wrap(section, defaults)); err != nil {
		return nil, err
	}
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{WeaklyTypedInput: true, DecodeHook: c.hook(), Result: root.Interface()})
	if err != nil {
		return nil, err
	}
	var errs []string
	if err := dec.Decode(wrap(section, m)); err != nil {
		var me *mapstructure.Error
		if !errors.As(err, &me) {
			return nil, err
		}
		for _, m := range me.Errors {
			errs = append(errs, c.rename(section, m))
		}
	}
	out := export(unwrap(root.Elem()), c.nodes[section], m, false)
	if len(errs) > 0 {
		return out, &Error{Section: section, Messages: errs}
	}
	return out, nil
}

func decodeV1(m map[string]any) (map[string]any, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	root := reflect.New(c.types[V1])
	dec, err := viperhooks.NewDecoder(&viperhooks.DecoderConfig{WeaklyTypedInput: true, DecodeHook: c.hook(), Result: root.Interface()})
	if err != nil {
		return nil, err
	}
	var v1Err error
	if err := dec.Decode(wrap(V1, m)); err != nil {
		v1Err = &Error{Section: V1, Messages: v1Messages(c, err.Error())}
	}
	migrated := migrated(export(unwrap(root.Elem()), c.nodes[V1], m, true), c.nodes[V1])
	linters, formatters := map[string]any{}, map[string]any{}
	for k, v := range migrated {
		target, section := linters, Linters
		if Formatter(strings.ToLower(k)) {
			target, section = formatters, Formatters
		}
		if i, ok := fieldFor(c.nodes[V1], k); ok {
			if j, ok := fieldFor(c.nodes[section], k); ok {
				v = splitLists(v, c.nodes[V1].Fields[i].Type, c.nodes[section].Fields[j].Type)
			}
		}
		target[k] = v
	}
	out := map[string]any{}
	var errs []string
	for _, part := range []struct {
		s Section
		m map[string]any
	}{{Linters, linters}, {Formatters, formatters}} {
		got, err := decodeV2(part.s, Viper(part.m))
		var de *Error
		if errors.As(err, &de) {
			errs = append(errs, de.Messages...)
		} else if err != nil {
			return nil, err
		}
		for k, v := range got {
			out[k] = v
		}
	}
	if v1Err != nil {
		return out, v1Err
	}
	if len(errs) > 0 {
		return out, &Error{Section: Linters, Messages: errs}
	}
	return out, nil
}

func splitLists(v any, from, to *Node) any {
	for from.Kind == "ptr" {
		from = from.Elem
	}
	for to.Kind == "ptr" {
		to = to.Elem
	}
	m, ok := v.(map[string]any)
	if !ok || from.Kind != "struct" || to.Kind != "struct" {
		return v
	}
	out := map[string]any{}
	for k, e := range m {
		i, ok1 := fieldFor(from, k)
		j, ok2 := fieldFor(to, k)
		if ok1 && ok2 {
			f, t := from.Fields[i].Type, to.Fields[j].Type
			for f.Kind == "ptr" {
				f = f.Elem
			}
			if s, ok := e.(string); ok && s == "" && f.Kind == "string" && t.Kind == "slice" {
				continue
			}
			e = splitLists(e, f, t)
		}
		out[k] = e
	}
	return out
}

func v1Messages(c *compiled, text string) []string {
	if _, rest, ok := strings.Cut(text, "\n\n"); ok {
		text = rest
	}
	out := strings.Split(text, "\n")
	for i, m := range out {
		out[i] = c.rename(V1, m)
	}
	return out
}

func migrated(m map[string]any, n *Node) map[string]any {
	out, _ := omitEmpty(m, n)
	if out == nil {
		return map[string]any{}
	}
	return out.(map[string]any)
}

func omitEmpty(v any, n *Node) (any, bool) {
	for n != nil && n.Kind == "ptr" {
		n = n.Elem
	}
	if v == nil || n == nil {
		return v, v != nil
	}
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			switch n.Kind {
			case "struct":
				i, ok := fieldFor(n, k)
				if !ok {
					out[k] = e
				} else if e, keep := omitEmpty(e, n.Fields[i].Type); keep {
					out[k] = e
				}
			case "map":
				out[k] = element(e, n.Elem)
			default:
				out[k] = e
			}
		}
		return out, len(out) > 0
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = e
			if n.Kind == "slice" {
				out[i] = element(e, n.Elem)
			}
		}
		return out, len(out) > 0
	}
	return v, true
}

func element(v any, n *Node) any {
	if m, ok := v.(map[string]any); ok {
		out, _ := omitEmpty(m, n)
		return out
	}
	return v
}

func wrap(section Section, m map[string]any) map[string]any {
	keys := strings.Split(string(section), ".")
	out := m
	for i := len(keys) - 1; i >= 0; i-- {
		out = map[string]any{keys[i]: out}
	}
	return out
}

func unwrap(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Struct && v.NumField() == 1 && v.Type().Field(0).Name == "F" {
		v = v.Field(0)
	}
	return v
}

func seed(out any, defaults map[string]any) error {
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{WeaklyTypedInput: true, Result: out})
	if err != nil {
		return err
	}
	return dec.Decode(defaults)
}

// Viper returns m as viper 1.12 hands it to mapstructure: keys lowercased (a mixed-case key wins over its lowercase
// twin), a dotted key nested, null values and empty mappings dropped, lists kept as written.
func Viper(m map[string]any) map[string]any {
	out := map[string]any{}
	var walk func(prefix []string, m map[string]any)
	walk = func(prefix []string, m map[string]any) {
		for _, k := range sortedKeys(m) {
			path := append(slices.Clone(prefix), strings.Split(k, ".")...)
			switch x := m[k].(type) {
			case map[string]any:
				walk(path, x)
			case nil:
			default:
				deepSet(out, path, x)
			}
		}
	}
	walk(nil, insensitive(m))
	return out
}

func insensitive(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	keys := sortedKeys(m)
	slices.SortStableFunc(keys, func(a, b string) int {
		la, lb := a == strings.ToLower(a), b == strings.ToLower(b)
		switch {
		case la == lb:
			return 0
		case la:
			return -1
		}
		return 1
	})
	for _, k := range keys {
		v := m[k]
		if sub, ok := v.(map[string]any); ok {
			v = insensitive(sub)
		}
		out[strings.ToLower(k)] = v
	}
	return out
}

func deepSet(m map[string]any, path []string, v any) {
	for _, k := range path[:len(path)-1] {
		sub, ok := m[k].(map[string]any)
		if !ok {
			sub = map[string]any{}
			m[k] = sub
		}
		m = sub
	}
	m[path[len(path)-1]] = v
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func fieldFor(n *Node, key string) (int, bool) {
	for i, f := range n.Fields {
		if f.Key == key {
			return i, true
		}
	}
	for i, f := range n.Fields {
		if strings.EqualFold(f.Key, key) {
			return i, true
		}
	}
	return 0, false
}

func export(v reflect.Value, n *Node, user map[string]any, mig bool) map[string]any {
	out := map[string]any{}
	for _, k := range sortedKeys(user) {
		i, ok := fieldFor(n, k)
		if !ok {
			out[k] = user[k]
			continue
		}
		f := n.Fields[i]
		if e, keep := value(v.Field(i), f.Type, user[k], mig); keep {
			out[f.Key] = e
		}
	}
	return out
}

func value(v reflect.Value, n *Node, user any, mig bool) (any, bool) {
	if _, ok := user.(string); ok && n.Text {
		return user, true
	}
	switch n.Kind {
	case "ptr":
		if v.IsNil() {
			return nil, false
		}
		return value(v.Elem(), n.Elem, user, mig)
	case "struct":
		if m, ok := user.(map[string]any); ok {
			return export(v, n, m, mig), true
		}
		return full(v, n, mig), true
	case "slice":
		if v.IsNil() {
			return nil, true
		}
		items, _ := user.([]any)
		out := make([]any, v.Len())
		for i := range v.Len() {
			var u any
			if i < len(items) {
				u = items[i]
			}
			out[i], _ = value(v.Index(i), n.Elem, u, mig)
			if mig && out[i] == nil && (n.Elem.Kind == "map" || n.Elem.Kind == "slice") {
				out[i] = map[string]any{}
				if n.Elem.Kind == "slice" {
					out[i] = []any{}
				}
			}
		}
		return out, true
	case "map":
		if v.IsNil() {
			return nil, true
		}
		um, _ := user.(map[string]any)
		out := map[string]any{}
		for _, k := range v.MapKeys() {
			out[k.String()], _ = value(v.MapIndex(k), n.Elem, um[k.String()], mig)
		}
		return out, true
	case "any":
		if v.IsNil() {
			return nil, true
		}
		return v.Elem().Interface(), true
	}
	return scalar(v), true
}

func full(v reflect.Value, n *Node, mig bool) map[string]any {
	out := map[string]any{}
	for i, f := range n.Fields {
		if e, keep := value(v.Field(i), f.Type, nil, mig); keep {
			out[f.Key] = e
		}
	}
	return out
}

func scalar(v reflect.Value) any {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		return int(v.Int())
	case reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint()
	case reflect.Float32, reflect.Float64:
		return v.Float()
	}
	return v.Interface()
}
