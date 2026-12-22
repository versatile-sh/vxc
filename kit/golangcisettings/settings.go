// Package golangcisettings decodes the linters and formatters settings of a golangci-lint configuration as golangci-lint
// 2.15.0 does, with viper 1.12 and mapstructure 1.5.0 onto its defaults, and a version 1 one as its migrate does.
package golangcisettings

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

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

//go:generate go run gen.go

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

// Schema is golangci-lint 2.15.0's settings structs and their defaults, as the golangci-lint probe of lint/migrate prints
// them; Load sets the one default that depends on the machine, gosec's concurrency, to GOMAXPROCS as golangci-lint does.
type Schema struct {
	V2 struct {
		Linters    *Node `json:"linters"`
		Formatters *Node `json:"formatters"`
		Config     *Node `json:"config"`
	} `json:"v2"`
	V1 struct {
		Linters *Node `json:"linters"`
		Config  *Node `json:"config"`
	} `json:"v1"`
	Defaults struct {
		Linters    map[string]any `json:"linters"`
		Formatters map[string]any `json:"formatters"`
	} `json:"defaults"`
}

type compiled struct {
	schema   Schema
	types    map[Section]reflect.Type
	inner    map[Section]reflect.Type
	roots    map[bool]reflect.Type
	text     map[reflect.Type]bool
	typ      map[*Node]reflect.Type
	nodes    map[Section]*Node
	defaults map[Section]map[string]any
	elems    map[string][]string
	v1       bool
}

var (
	compiledOnce  sync.Once
	compiledValue *compiled
	errCompile    error
)

func load() (*compiled, error) {
	compiledOnce.Do(func() { compiledValue, errCompile = compile() })
	return compiledValue, errCompile
}

var loadV1 = sync.OnceValues(func() (*compiled, error) {
	v2, err := load()
	if err != nil {
		return nil, err
	}
	c := *v2
	c.types, c.inner, c.roots, c.text, c.typ, c.elems = maps.Clone(c.types), maps.Clone(c.inner), maps.Clone(c.roots), maps.Clone(c.text), maps.Clone(c.typ), maps.Clone(c.elems)
	for k, names := range c.elems {
		c.elems[k] = slices.Clip(names)
	}
	return &c, c.compile(true, v1Config, V1)
})

func compile() (*compiled, error) {
	c := &compiled{types: map[Section]reflect.Type{}, inner: map[Section]reflect.Type{}, roots: map[bool]reflect.Type{}, text: map[reflect.Type]bool{}, typ: map[*Node]reflect.Type{}, nodes: map[Section]*Node{}, defaults: map[Section]map[string]any{}, elems: map[string][]string{}}
	if err := json.Unmarshal([]byte(schemaDefaults), &c.schema.Defaults); err != nil {
		return nil, err
	}
	c.schema.V2.Linters, c.schema.V2.Formatters, c.schema.V2.Config = v2Linters, v2Formatters, v2Config
	c.schema.V1.Linters, c.schema.V1.Config = v1Linters, v1Config
	c.nodes[Linters], c.nodes[Formatters], c.nodes[V1] = v2Linters, v2Formatters, v1Linters
	if gosec, ok := c.schema.Defaults.Linters["gosec"].(map[string]any); ok {
		gosec["concurrency"] = runtime.GOMAXPROCS(0)
	}
	c.defaults[Linters], c.defaults[Formatters] = c.schema.Defaults.Linters, c.schema.Defaults.Formatters
	return c, c.compile(false, v2Config, Linters, Formatters)
}

func (c *compiled) compile(v1 bool, config *Node, sections ...Section) error {
	c.v1 = v1
	for _, s := range sections {
		t, err := c.typeOf(c.nodes[s])
		if err != nil {
			return err
		}
		c.inner[s], c.types[s] = t, rooted(s, t)
	}
	t, err := c.typeOf(config)
	c.roots[v1] = t
	return err
}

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

func scalarType(kind string) (reflect.Type, bool) {
	switch kind {
	case "string":
		return reflect.TypeFor[string](), true
	case "bool":
		return reflect.TypeFor[bool](), true
	case "int":
		return reflect.TypeFor[int](), true
	case "int8":
		return reflect.TypeFor[int8](), true
	case "int16":
		return reflect.TypeFor[int16](), true
	case "int32":
		return reflect.TypeFor[int32](), true
	case "int64":
		return reflect.TypeFor[int64](), true
	case "uint":
		return reflect.TypeFor[uint](), true
	case "uint8":
		return reflect.TypeFor[uint8](), true
	case "uint16":
		return reflect.TypeFor[uint16](), true
	case "uint32":
		return reflect.TypeFor[uint32](), true
	case "uint64":
		return reflect.TypeFor[uint64](), true
	case "float32":
		return reflect.TypeFor[float32](), true
	case "float64":
		return reflect.TypeFor[float64](), true
	case "duration":
		return reflect.TypeFor[time.Duration](), true
	case "any":
		return reflect.TypeFor[any](), true
	}
	return nil, false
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
	if n.Kind == "map" && !c.v1 {
		elem, name := c.typ[n.Elem].String(), n.Elem.Name
		if name == "" {
			name = elem
		}
		if !slices.Contains(c.elems[elem], name) {
			c.elems[elem] = append(c.elems[elem], name)
		}
	}
	return t, nil
}

func (c *compiled) structural(n *Node) (reflect.Type, error) {
	if t, ok := scalarType(n.Kind); ok {
		return t, nil
	}
	if n.Kind == "section" {
		if t, ok := c.inner[Section(n.Name)]; ok {
			return t, nil
		}
		return nil, fmt.Errorf("golangci-lint settings schema: unknown section %q", n.Name)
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

// Error reports a settings value rejected by the decoder or by an analyzer.
type Error struct {
	Section  Section
	Analyzer string
	Messages []string
	Text     string
}

// Error words it as golangci-lint 2.15.0 run and golangci-lint migrate do.
func (e *Error) Error() string {
	if e.Text != "" {
		return e.Text
	}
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

// Declared splits m, the settings of name in section, into the keys golangci-lint 2.15.0 declares and the others,
// which it ignores.
func Declared(section Section, name string, m map[string]any) (map[string]any, []string) {
	c, err := load()
	if err != nil {
		return m, nil
	}
	i, ok := fieldFor(c.nodes[section], name)
	if !ok {
		return m, nil
	}
	n := c.nodes[section].Fields[i].Type
	for n.Kind == "ptr" {
		n = n.Elem
	}
	kept := map[string]any{}
	var dropped []string
	for _, k := range sortedKeys(m) {
		if _, ok := fieldFor(n, k); ok || n.Kind != "struct" {
			kept[k] = m[k]
		} else {
			dropped = append(dropped, k)
		}
	}
	return kept, dropped
}

// Terminated is what golangci-lint 2.15.0 prints on standard error when it stops on e, run for version 2 and migrate
// for version 1.
func (e *Error) Terminated() string {
	msg := e.Error()
	if e.Analyzer != "" {
		detail := e.Analyzer + ": " + msg
		return fmt.Sprintf("level=error msg=%q\nlevel=warning msg=%q\nlevel=error msg=%q\n",
			"[linters_context] create analyzer: "+msg,
			"[runner] Can't run linter goanalysis_metalinter: "+detail,
			"Running error: can't run linter goanalysis_metalinter\n"+detail)
	}
	out := "The command is terminated due to an error: " + msg + "\n"
	if e.Section != V1 {
		out = "Error: " + msg + "\n" + out
	}
	return out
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

var (
	messagesOnce   sync.Once
	typedPatterns  []*regexp.Regexp
	unnamedPattern *regexp.Regexp
)

func compileMessages() {
	messagesOnce.Do(func() {
		typedPatterns = []*regexp.Regexp{
			regexp.MustCompile(`^'([^']*)' expected type '(.*)', got`),
			regexp.MustCompile(`^'([^']*)' cannot assign type "[^"]*" to map value field of type ("(?:[^"\\]|\\.)*")$`),
		}
		unnamedPattern = regexp.MustCompile(`^cannot assign type '[^']*' to map value field of type '(.*)'$`)
	})
}

func typedMessages() []*regexp.Regexp {
	compileMessages()
	return typedPatterns
}

func unnamedMessage() *regexp.Regexp {
	compileMessages()
	return unnamedPattern
}

func (c *compiled) rename(msg string) string {
	if m := unnamedMessage().FindStringSubmatchIndex(msg); m != nil {
		if names := c.elems[msg[m[2]:m[3]]]; len(names) == 1 {
			return msg[:m[2]] + names[0] + msg[m[3]:]
		}
		return msg
	}
	for _, re := range typedMessages() {
		m := re.FindStringSubmatchIndex(msg)
		if m == nil {
			continue
		}
		name, want := msg[m[2]:m[3]], msg[m[4]:m[5]]
		quoted := strings.HasPrefix(want, `"`)
		if quoted {
			want, _ = strconv.Unquote(want)
		}
		for {
			for _, n := range c.candidates(name) {
				if n.Name != "" && c.typ[n].String() == want {
					if quoted {
						return msg[:m[4]] + strconv.Quote(n.Name) + msg[m[5]:]
					}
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

func (c *compiled) candidates(name string) []*Node {
	var n *Node
	for _, s := range []Section{Linters, Formatters, V1} {
		if n = c.at(s, name); n != nil {
			break
		}
	}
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
		out[i] = c.rename(m)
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
func Viper(m map[string]any) map[string]any { return keyed(m, false) }

func keyed(m map[string]any, unset bool) map[string]any {
	out := map[string]any{}
	var walk func(prefix []string, m map[string]any)
	walk = func(prefix []string, m map[string]any) {
		for _, k := range sortedKeys(m) {
			path := append(slices.Clone(prefix), strings.Split(k, ".")...)
			switch x := m[k].(type) {
			case map[string]any:
				if len(x) == 0 && unset {
					setAbsent(out, path, map[string]any{})
				}
				walk(path, x)
			case nil:
				if unset {
					setAbsent(out, path, nil)
				}
			default:
				deepSet(out, path, x)
			}
		}
	}
	walk(nil, insensitive(m))
	return out
}

func setAbsent(m map[string]any, path []string, v any) {
	cur := m
	for _, k := range path[:len(path)-1] {
		sub, ok := cur[k].(map[string]any)
		if !ok {
			if cur[k] != nil {
				return
			}
			sub = map[string]any{}
			cur[k] = sub
		}
		cur = sub
	}
	if _, ok := cur[path[len(path)-1]]; !ok {
		cur[path[len(path)-1]] = v
	}
}

func set(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := map[string]any{}
	for k, e := range m {
		if e = set(e); e != nil {
			out[k] = e
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func insensitiveOrder(m map[string]any) []string {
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
	return keys
}

func insensitive(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for _, k := range insensitiveOrder(m) {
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

type exportMode int

const (
	asWritten exportMode = iota
	knownOnly
	migrating
)

func export(v reflect.Value, n *Node, user map[string]any, mode exportMode) map[string]any {
	out := map[string]any{}
	for _, k := range sortedKeys(user) {
		i, ok := fieldFor(n, k)
		if !ok {
			if mode == asWritten {
				out[k] = user[k]
			}
			continue
		}
		f := n.Fields[i]
		if e, keep := value(v.Field(i), f.Type, user[k], mode); keep {
			out[f.Key] = e
		}
	}
	return out
}

func value(v reflect.Value, n *Node, user any, mode exportMode) (any, bool) {
	if _, ok := user.(string); ok && n.Text {
		return user, true
	}
	switch n.Kind {
	case "ptr":
		if v.IsNil() {
			return nil, false
		}
		return value(v.Elem(), n.Elem, user, mode)
	case "struct":
		if m, ok := user.(map[string]any); ok {
			return export(v, n, m, mode), true
		}
		return full(v, n, mode), true
	case "slice":
		if v.IsNil() {
			return nil, true
		}
		items, ok := user.([]any)
		if !ok && user != nil {
			items = []any{user}
		}
		out := make([]any, v.Len())
		for i := range v.Len() {
			var u any
			if i < len(items) {
				u = items[i]
			}
			out[i], _ = value(v.Index(i), n.Elem, u, mode)
			if mode == migrating && out[i] == nil && (n.Elem.Kind == "map" || n.Elem.Kind == "slice") {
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
			out[k.String()], _ = value(v.MapIndex(k), n.Elem, um[k.String()], mode)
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

func full(v reflect.Value, n *Node, mode exportMode) map[string]any {
	out := map[string]any{}
	for i, f := range n.Fields {
		if e, keep := value(v.Field(i), f.Type, nil, mode); keep {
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
