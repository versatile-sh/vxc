package golangcisettings

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/golangcisettings/internal/toml"
	viperhooks "github.com/versatile-sh/vxc/kit/golangcisettings/internal/upstream/go-viper/mapstructure"
	"github.com/versatile-sh/vxc/kit/golangcisettings/internal/upstream/mitchellh/mapstructure"
)

// Command is the golangci-lint 2.15.0 command that reads a configuration: the flags it binds to configuration keys
// change what viper hands to mapstructure.
type Command int

// The commands of golangci-lint 2.15.0 that read a configuration.
const (
	Run Command = iota
	Fmt
)

// Bound returns the configuration keys the flags of cmd are bound to.
func (cmd Command) Bound() []string {
	if cmd == Fmt {
		return []string{"formatters.enable"}
	}
	return slices.Clone(runBound)
}

var runBound = []string{
	"issues.fix", "issues.max-issues-per-linter", "issues.max-same-issues", "issues.new", "issues.new-from-merge-base",
	"issues.new-from-patch", "issues.new-from-rev", "issues.uniq-by-line", "issues.whole-files",
	"linters.default", "linters.fast-only",
	"output.formats.checkstyle.path", "output.formats.code-climate.path", "output.formats.html.path",
	"output.formats.json.path", "output.formats.junit-xml.extended", "output.formats.junit-xml.path",
	"output.formats.sarif.path", "output.formats.tab.colors", "output.formats.tab.path",
	"output.formats.tab.print-linter-name", "output.formats.teamcity.path", "output.formats.text.colors",
	"output.formats.text.path", "output.formats.text.print-issued-lines", "output.formats.text.print-linter-name",
	"output.path-mode", "output.path-prefix", "output.show-stats",
	"run.allow-parallel-runners", "run.allow-serial-runners", "run.concurrency", "run.issues-exit-code",
	"run.modules-download-mode", "run.tests", "run.timeout",
}

// DecodeConfig returns the document m as golangci-lint 2.15.0 cmd reads it, the whole document decoded in one pass:
// version 2 keys as viper reads them, version 1 linters-settings under their own names. A failure is an *Error.
func DecodeConfig(m map[string]any, cmd Command) (map[string]any, error) {
	if m == nil {
		return nil, nil
	}
	m = localTimes(m, nil).(map[string]any)
	if V2(m) {
		doc, err := decodeV2Config(keyed(m, true), cmd)
		if doc != nil {
			doc["version"] = "2"
		}
		if err == nil {
			if verr := validateV2(doc); verr != nil {
				err = &Error{Section: Linters, Text: "can't load config: " + verr.Error()}
			}
		}
		return doc, err
	}
	if v, ok := declaredVersion(m); ok {
		if _, err := decodeV2Config(keyed(m, true), cmd); err != nil {
			return nil, err
		}
		return nil, &Error{Section: Linters, Text: fmt.Sprintf("can't load config: unsupported version of the configuration: %q See https://golangci-lint.run/docs/product/migration-guide for migration instructions", v)}
	}
	if dotted := dottedRoot(m); dotted != nil {
		if _, err := decodeV2Config(keyed(dotted, true), cmd); err != nil {
			return nil, err
		}
	}
	doc, _, _, err := decodeV1Config(m)
	return doc, err
}

// Strings returns v as golangci-lint 2.15.0 decodes a list of strings bound to a flag, and whether it decodes.
func Strings(v any) ([]string, bool) {
	c, err := load()
	if err != nil {
		return nil, false
	}
	var out []string
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{WeaklyTypedInput: true, DecodeHook: c.hook(), Result: &out})
	if err != nil {
		return nil, false
	}
	return out, dec.Decode(v) == nil
}

// Migrated returns linters.settings and formatters.settings as golangci-lint 2.15.0 decodes them from the file
// golangci-lint migrate writes for the version 1 document m: a setting migrate does not carry is not in them.
func Migrated(m map[string]any) (linters, formatters map[string]any, err error) {
	if m == nil {
		return nil, nil, nil
	}
	_, linters, formatters, err = decodeV1Config(localTimes(m, nil).(map[string]any))
	return linters, formatters, err
}

// V2 reports whether m is a version 2 configuration, its version key read as viper reads it; when two non-lowercase
// spellings disagree, viper picks one at random, so it is version 2 when either says "2".
func V2(m map[string]any) bool {
	return Version(m) == "2"
}

// HasVersion reports whether the document m has a version key, in any spelling.
func HasVersion(m map[string]any) bool {
	_, ok := declaredVersion(m)
	return ok || mayBeV2(m)
}

func declaredVersion(m map[string]any) (string, bool) {
	for k, v := range m {
		if strings.EqualFold(k, "version") && v != nil {
			return Version(m), true
		}
	}
	return "", false
}

func dottedRoot(m map[string]any) map[string]any {
	var out map[string]any
	for k, v := range m {
		if strings.Contains(k, ".") {
			if out == nil {
				out = map[string]any{}
			}
			out[k] = v
		}
	}
	return out
}

func mayBeV2(m map[string]any) bool {
	two, other := false, false
	for k, v := range m {
		if strings.EqualFold(k, "version") && k != "version" {
			if versionText(v) == "2" {
				two = true
			} else {
				other = true
			}
		}
	}
	return two && other
}

func versionText(v any) string {
	switch v.(type) {
	case string, bool, int, int64, uint64, float64:
		return text(v)
	}
	return ""
}

// Version returns the version of the document m as golangci-lint 2.15.0 reads it, "" when it has none.
func Version(m map[string]any) string {
	var v any
	for _, k := range insensitiveOrder(m) {
		if strings.EqualFold(k, "version") {
			v = m[k]
		}
	}
	if mayBeV2(m) {
		return "2"
	}
	return versionText(v)
}

type part struct {
	section Section
	m       map[string]any
	misfit  any
}

func partOf(doc map[string]any, s Section, read func(any) any) (part, bool) {
	keys := strings.Split(string(s), ".")
	var cur any = doc
	for i, k := range keys {
		m, ok := cur.(map[string]any)
		if !ok {
			return part{section: s, misfit: nested(keys[1:i], cur)}, true
		}
		if cur = read(m[k]); cur == nil {
			return part{}, false
		}
	}
	m, ok := cur.(map[string]any)
	if !ok {
		return part{section: s, misfit: nested(keys[1:], cur)}, true
	}
	return part{section: s, m: m}, len(m) > 0
}

func nested(keys []string, v any) any {
	for i := len(keys) - 1; i >= 0; i-- {
		v = map[string]any{keys[i]: v}
	}
	return v
}

func written(doc map[string]any, s Section) bool {
	keys := strings.Split(string(s), ".")
	for _, k := range keys[:len(keys)-1] {
		if doc, _ = doc[k].(map[string]any); doc == nil {
			return false
		}
	}
	_, ok := doc[keys[len(keys)-1]]
	return ok
}

func withSection(doc map[string]any, s Section, m map[string]any) map[string]any {
	keys := strings.Split(string(s), ".")
	out := maps.Clone(doc)
	cur := out
	for _, k := range keys[:len(keys)-1] {
		next, _ := cur[k].(map[string]any)
		next = maps.Clone(next)
		if next == nil {
			next = map[string]any{}
		}
		cur[k] = next
		cur = next
	}
	cur[keys[len(keys)-1]] = m
	return out
}

func decodeV2Config(doc map[string]any, cmd Command) (map[string]any, error) {
	c, err := load()
	if err != nil {
		return nil, err
	}
	whole, _ := viperInput(doc, cmd.Bound()).(map[string]any)
	var parts []part
	for _, s := range []Section{Linters, Formatters} {
		if p, ok := partOf(doc, s, set); ok {
			parts = append(parts, p)
		} else if written(doc, s) {
			doc = withSection(doc, s, map[string]any{})
		}
	}
	outs, msgs, err := c.decodeParts(parts, asWritten, whole)
	if err != nil {
		return nil, err
	}
	for i, p := range parts {
		if p.m != nil {
			doc = withSection(doc, p.section, outs[i])
		}
	}
	doc = decodedLists(c.schema.V2.Config, doc)
	if len(msgs) > 0 {
		return doc, &Error{Section: Linters, Messages: msgs}
	}
	return doc, nil
}

func decodedLists(n *Node, m map[string]any) map[string]any {
	for n.Kind == "ptr" {
		n = n.Elem
	}
	if n.Kind != "struct" || m == nil {
		return m
	}
	out := maps.Clone(m)
	for _, f := range n.Fields {
		v, ok := out[f.Key]
		if !ok || v == nil {
			continue
		}
		t := f.Type
		for t.Kind == "ptr" {
			t = t.Elem
		}
		switch {
		case t.Kind == "slice" && t.Elem.Kind == "string":
			if names, ok := Strings(v); ok {
				items := make([]any, len(names))
				for i, s := range names {
					items[i] = s
				}
				out[f.Key] = items
			}
		case t.Kind == "struct":
			if sub, ok := v.(map[string]any); ok {
				out[f.Key] = decodedLists(t, sub)
			}
		}
	}
	return out
}

func decodeV1Config(doc map[string]any) (out, linters, formatters map[string]any, err error) {
	key := string(V1)
	if _, ok := doc[key]; !ok {
		for _, k := range sortedKeys(doc) {
			if strings.EqualFold(k, key) {
				key = k
				break
			}
		}
	}
	rest := maps.Clone(doc)
	delete(rest, key)
	whole := rest
	delete(whole, string(V1))
	p, ok := partOf(map[string]any{string(V1): doc[key]}, V1, func(v any) any { return v })
	if !ok {
		return doc, nil, nil, rootError(whole)
	}
	if p.m == nil {
		whole[string(V1)] = doc[key]
	}
	view, linters, formatters, err := decodeV1(p, whole)
	if view == nil {
		return doc, nil, nil, err
	}
	doc = maps.Clone(doc)
	delete(doc, key)
	doc[string(V1)] = view
	return doc, linters, formatters, err
}

// TOML returns m, a TOML configuration BurntSushi/toml decoded from data, with its dates and times as
// pelletier/go-toml v2 decodes them for golangci-lint 2.15.0, so a decoding message prints them as golangci-lint does.
func TOML(m map[string]any, data []byte) map[string]any {
	if m == nil {
		return nil
	}
	return localTimes(m, toml.Precisions(data)).(map[string]any)
}

func localTimes(v any, precisions map[toml.Clock]int) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = localTimes(e, precisions)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = localTimes(e, precisions)
		}
		return out
	}
	if t, ok := toml.From(v, precisions); ok {
		return t
	}
	return v
}

func (c *compiled) defaultsFor(s Section, m map[string]any) map[string]any {
	out := map[string]any{}
	for k := range m {
		if i, ok := fieldFor(c.nodes[s], k); ok {
			key := c.nodes[s].Fields[i].Key
			out[key] = c.defaults[s][key]
		}
	}
	return out
}

func (c *compiled) decodeParts(parts []part, mode exportMode, whole map[string]any) ([]map[string]any, []string, error) {
	v1 := mode == migrating
	if len(parts) == 0 && whole == nil {
		return nil, nil, nil
	}
	fields := make([]reflect.StructField, len(parts))
	input, defaults := map[string]any{}, map[string]any{}
	if whole != nil {
		input = whole
	}
	for i, p := range parts {
		f := c.types[p.section].Field(0)
		f.Name = "P" + strconv.Itoa(i)
		fields[i] = f
		if p.m == nil {
			if whole == nil {
				input[strings.Split(string(p.section), ".")[0]] = p.misfit
			}
			continue
		}
		if whole != nil {
			input = withSection(input, p.section, p.m)
		} else {
			maps.Copy(input, wrap(p.section, p.m))
		}
		if !v1 {
			defaults = withSection(defaults, p.section, c.defaultsFor(p.section, p.m))
		}
	}
	typ := reflect.StructOf(fields)
	if whole != nil {
		typ = c.roots[v1]
	}
	root := reflect.New(typ)
	if err := seed(root.Interface(), defaults); err != nil {
		return nil, nil, err
	}
	var msgs []string
	if v1 {
		dec, err := viperhooks.NewDecoder(&viperhooks.DecoderConfig{WeaklyTypedInput: true, DecodeHook: c.hook(), Result: root.Interface()})
		if err != nil {
			return nil, nil, err
		}
		if err := dec.Decode(input); err != nil {
			msgs = v1Messages(c, err.Error())
		}
	} else {
		dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{WeaklyTypedInput: true, DecodeHook: c.hook(), Result: root.Interface()})
		if err != nil {
			return nil, nil, err
		}
		if err := dec.Decode(input); err != nil {
			var me *mapstructure.Error
			if !errors.As(err, &me) {
				return nil, nil, err
			}
			for _, m := range me.Errors {
				msgs = append(msgs, c.rename(m))
			}
			msgs = c.nameElems(msgs, parts)
		}
	}
	outs := make([]map[string]any, len(parts))
	for i, p := range parts {
		if p.m == nil {
			continue
		}
		v := unwrap(root.Elem().Field(i))
		if whole != nil {
			v = sectionOf(root.Elem(), p.section)
		}
		outs[i] = export(v, c.nodes[p.section], p.m, mode)
	}
	return outs, msgs, nil
}

func rootError(whole map[string]any) error {
	c, err := loadV1()
	if err != nil {
		return err
	}
	if _, msgs, err := c.decodeParts(nil, migrating, whole); err != nil {
		return err
	} else if len(msgs) > 0 {
		return &Error{Section: V1, Messages: msgs}
	}
	return nil
}

func sectionOf(v reflect.Value, s Section) reflect.Value {
	for _, k := range strings.Split(string(s), ".") {
		for v.Kind() == reflect.Pointer {
			if v.IsNil() {
				v.Set(reflect.New(v.Type().Elem()))
			}
			v = v.Elem()
		}
		t := v.Type()
		for i := range t.NumField() {
			if name, _, _ := strings.Cut(t.Field(i).Tag.Get("mapstructure"), ","); name == k {
				v = v.Field(i)
				break
			}
		}
	}
	return v
}

func viperInput(v any, bound []string) any {
	var walk func(path string, v any) any
	walk = func(path string, v any) any {
		m, ok := v.(map[string]any)
		if !ok {
			return v
		}
		out := map[string]any{}
		for k, e := range m {
			p := k
			if path != "" {
				p = path + "." + k
			}
			if e, isMap := e.(map[string]any); isMap && len(e) == 0 && slices.Contains(bound, p) {
				out[k] = e
				continue
			}
			if e = walk(p, e); e != nil {
				out[k] = e
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	}
	out := walk("", v)
	if out == nil {
		return map[string]any{}
	}
	return out
}

func (c *compiled) ambiguous(msg string) bool {
	m := unnamedMessage().FindStringSubmatch(msg)
	return m != nil && len(c.elems[m[1]]) > 1
}

func (c *compiled) nameElems(msgs []string, parts []part) []string {
	if !slices.ContainsFunc(msgs, c.ambiguous) {
		return msgs
	}
	var named []string
	for _, p := range parts {
		if p.m != nil {
			c.structsIntoMaps(c.nodes[p.section], p.m, &named)
		}
	}
	kept := slices.DeleteFunc(slices.Clone(msgs), c.ambiguous)
	if len(kept)+len(named) != len(msgs) {
		return msgs
	}
	return append(kept, named...)
}

func (c *compiled) structsIntoMaps(n *Node, v any, out *[]string) {
	for n.Kind == "ptr" {
		n = n.Elem
	}
	switch x := v.(type) {
	case nil:
	case map[string]any:
		for k, e := range x {
			if i, ok := fieldFor(n, k); ok && n.Kind == "struct" {
				c.structsIntoMaps(n.Fields[i].Type, e, out)
			} else if n.Kind == "map" {
				c.structsIntoMaps(n.Elem, e, out)
			}
		}
	case []any:
		for _, e := range x {
			switch n.Kind {
			case "slice":
				c.structsIntoMaps(n.Elem, e, out)
			case "map":
				if _, nested := e.([]any); !nested {
					c.structsIntoMaps(n, e, out)
				}
			}
		}
	default:
		if n.Kind == "slice" {
			c.structsIntoMaps(n.Elem, v, out)
			return
		}
		if n.Kind != "map" || reflect.ValueOf(v).Kind() != reflect.Struct {
			return
		}
		elem := c.typ[n.Elem].String()
		name := n.Elem.Name
		if name == "" {
			name = elem
		}
		dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{WeaklyTypedInput: true, DecodeHook: c.hook(), Result: reflect.New(c.typ[n]).Interface()})
		if err != nil {
			return
		}
		if err := dec.Decode(v); err != nil && c.ambiguous(err.Error()) {
			msg := err.Error()
			m := unnamedMessage().FindStringSubmatchIndex(msg)
			*out = append(*out, msg[:m[2]]+name+msg[m[3]:])
		}
	}
}

func (c *compiled) split(written map[string]any) []part {
	linters, formatters := map[string]any{}, map[string]any{}
	for k, v := range written {
		target, section := linters, Linters
		if Formatter(k) {
			target, section = formatters, Formatters
		}
		if i, ok := fieldFor(c.nodes[V1], k); ok {
			if j, ok := fieldFor(c.nodes[section], k); ok {
				v = splitLists(v, c.nodes[V1].Fields[i].Type, c.nodes[section].Fields[j].Type)
			}
		}
		target[k] = v
	}
	var parts []part
	for _, p := range []part{{section: Linters, m: Viper(linters)}, {section: Formatters, m: Viper(formatters)}} {
		if len(p.m) > 0 {
			parts = append(parts, p)
		}
	}
	return parts
}

func decodeV1(p part, whole map[string]any) (view, linters, formatters map[string]any, err error) {
	c, err := loadV1()
	if err != nil {
		return nil, nil, nil, err
	}
	outs, v1Msgs, err := c.decodeParts([]part{p}, migrating, whole)
	if err != nil {
		return nil, nil, nil, err
	}
	if p.m == nil {
		return nil, nil, nil, &Error{Section: V1, Messages: v1Msgs}
	}
	old := migrated(outs[0], c.nodes[V1])
	named, refused, err := c.decodeParts(c.split(old), asWritten, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	view = unknown(p.m, c.nodes[V1], c)
	for _, o := range named {
		view = overlay(view, o)
	}
	for _, name := range (&Error{Messages: refused}).Names() {
		if v, ok := old[name].(map[string]any); ok {
			kept, _ := unknown(p.m, c.nodes[V1], c)[name].(map[string]any)
			view[name] = overlay(kept, v)
		}
	}
	parts := c.split(migrateV1(old))
	outs, msgs, err := c.decodeParts(parts, knownOnly, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	for i, part := range parts {
		if part.section == Formatters {
			formatters = outs[i]
		} else {
			linters = outs[i]
		}
	}
	switch {
	case len(v1Msgs) > 0:
		return view, linters, formatters, &Error{Section: V1, Messages: v1Msgs}
	case len(msgs) > 0:
		return view, linters, formatters, &Error{Section: Linters, Messages: msgs}
	}
	return view, linters, formatters, nil
}

func overlay(dst, src map[string]any) map[string]any {
	out := maps.Clone(dst)
	if out == nil {
		out = map[string]any{}
	}
	for k, v := range src {
		d, dok := out[k].(map[string]any)
		s, sok := v.(map[string]any)
		if dok && sok {
			out[k] = overlay(d, s)
			continue
		}
		out[k] = v
	}
	return out
}
