package migrate

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/versatile-sh/vxc/kit/golangcisettings"
)

var recordSettingsDecode = flag.Bool("record", false, "decode every generated settings fixture with golangci-lint 2.15.0's own loader and rewrite testdata/settingsdecode.json")

const settingsDecodeGolden = "testdata/settingsdecode.json"

const migratePanics = "golangci-lint migrate panics"

type valueKind struct{ name, yaml, toml, json string }

var valueKinds = []valueKind{
	{"str", "v", `"v"`, `"v"`},
	{"str-quoted", `"7"`, `'7'`, `"7"`},
	{"str-empty", `""`, `""`, `""`},
	{"str-comma", `"a,b"`, `"a,b"`, `"a,b"`},
	{"str-comma-empty", `"a,"`, `"a,"`, `"a,"`},
	{"str-bool", `"true"`, `"true"`, `"true"`},
	{"str-int", `"0x1f"`, `"0x1f"`, `"0x1f"`},
	{"str-float", `"1.5"`, `"1.5"`, `"1.5"`},
	{"str-upper", "SWITCH", `"SWITCH"`, `"SWITCH"`},
	{"int", "1", "1", "1"},
	{"int-zero", "0", "0", "0"},
	{"int-negative", "-7", "-7", "-7"},
	{"int-large", "9007199254740993", "9007199254740993", "9007199254740993"},
	{"int-huge", "18446744073709551616", "", "18446744073709551616"},
	{"int-hex", "0x1f", "0x1f", ""},
	{"float", "1.5", "1.5", "1.5"},
	{"float-whole", "2.0", "2.0", "2.0"},
	{"float-exponent", "1e3", "1e3", "1e3"},
	{"float-inf", ".inf", "inf", ""},
	{"bool", "true", "true", "true"},
	{"bool-false", "false", "false", "false"},
	{"null", "null", "", "null"},
	{"null-tilde", "~", "", ""},
	{"timestamp", "2020-01-02T03:04:05Z", "2020-01-02T03:04:05Z", ""},
	{"date", "2020-01-02", "2020-01-02", ""},
	{"list", "[v]", `["v"]`, `["v"]`},
	{"list-empty", "[]", "[]", "[]"},
	{"map", "{a: b}", `{a = "b"}`, `{"a": "b"}`},
	{"map-empty", "{}", "{}", "{}"},
	{"map-null", "{a: null}", "", `{"a": null}`},
}

type shape struct {
	name     string
	n, at    int
	listless bool
}

var shapes = []shape{
	{name: "scalar", listless: true},
	{name: "list1-at0", n: 1},
	{name: "list2-at0", n: 2},
	{name: "list2-at1", n: 2, at: 1},
	{name: "list3-at0", n: 3},
	{name: "list3-at2", n: 3, at: 2},
}

type leaf struct {
	section golangcisettings.Section
	linter  string
	keys    []string
	node    *golangcisettings.Node
	class   string
}

func (l leaf) path() string {
	return string(l.section) + "." + l.linter + "." + strings.Join(l.keys, ".")
}

func (l leaf) v2Path() string {
	if l.section != golangcisettings.V1 {
		return l.path()
	}
	s := golangcisettings.Linters
	if golangcisettings.Formatter(l.linter) {
		s = golangcisettings.Formatters
	}
	return string(s) + "." + l.linter + "." + strings.Join(l.keys, ".")
}

func leaves(t *testing.T, s golangcisettings.Schema) map[string][]leaf {
	t.Helper()
	out := map[string][]leaf{}
	var walk func(section golangcisettings.Section, linter string, keys []string, n *golangcisettings.Node, add func(leaf))
	walk = func(section golangcisettings.Section, linter string, keys []string, n *golangcisettings.Node, add func(leaf)) {
		for _, f := range n.Fields {
			k := append(slices.Clone(keys), f.Key)
			ft := f.Type
			if ft.Kind == "ptr" && ft.Elem.Kind == "struct" {
				ft = ft.Elem
			}
			if ft.Kind == "struct" {
				walk(section, linter, k, ft, add)
				continue
			}
			add(leaf{section: section, linter: linter, keys: k, node: f.Type})
		}
	}
	for version, sections := range map[string][]struct {
		s golangcisettings.Section
		n *golangcisettings.Node
	}{
		"2": {{golangcisettings.Linters, s.V2.Linters}, {golangcisettings.Formatters, s.V2.Formatters}},
		"1": {{golangcisettings.V1, s.V1.Linters}},
	} {
		for _, sec := range sections {
			for _, l := range sec.n.Fields {
				walk(sec.s, l.Key, nil, l.Type, func(lf leaf) { out[version] = append(out[version], lf) })
			}
		}
		slices.SortFunc(out[version], func(a, b leaf) int { return strings.Compare(a.path(), b.path()) })
	}
	return out
}

func signature(n *golangcisettings.Node) string {
	if n.Elem != nil {
		return n.Kind + "<" + signature(n.Elem) + ">"
	}
	return n.Kind
}

func bare(n *golangcisettings.Node) string {
	for n.Kind == "ptr" {
		n = n.Elem
	}
	if n.Elem != nil {
		return n.Kind + "<" + bare(n.Elem) + ">"
	}
	return n.Kind
}

func defaultAt(s golangcisettings.Schema, v2Path string) any {
	parts := strings.Split(v2Path, ".")
	var cur any = s.Defaults.Linters
	if parts[0] == "formatters" {
		cur = s.Defaults.Formatters
	}
	for _, k := range parts[2:] {
		m, _ := cur.(map[string]any)
		cur = m[k]
	}
	return cur
}

func classify(s golangcisettings.Schema, all map[string][]leaf, v2 map[string]*golangcisettings.Node) {
	for version, ls := range all {
		for i, l := range ls {
			def, _ := json.Marshal(defaultAt(s, l.v2Path()))
			sig := signature(l.node)
			if n, ok := v2[l.v2Path()]; ok && version == "1" {
				sig += "→" + signature(n)
			}
			all[version][i].class = "v" + version + " " + sig + " default " + string(def)
		}
	}
}

type fixture struct {
	name, file, config string
	version            string
}

type tree struct {
	keys []string
	sub  map[string]*tree
	lit  string
}

func (t *tree) set(path []string, lit string) {
	cur := t
	for _, k := range path {
		if cur.sub == nil {
			cur.sub = map[string]*tree{}
		}
		next, ok := cur.sub[k]
		if !ok {
			next = &tree{}
			cur.sub[k] = next
			cur.keys = append(cur.keys, k)
		}
		cur = next
	}
	cur.lit = lit
}

func (t *tree) yaml(b *strings.Builder, indent string) {
	for _, k := range t.keys {
		s := t.sub[k]
		if s.sub == nil {
			fmt.Fprintf(b, "%s%s: %s\n", indent, k, s.lit)
			continue
		}
		fmt.Fprintf(b, "%s%s:\n", indent, k)
		s.yaml(b, indent+"  ")
	}
}

func (t *tree) json(b *strings.Builder) {
	b.WriteByte('{')
	for i, k := range t.keys {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(b, "%q: ", k)
		if s := t.sub[k]; s.sub == nil {
			b.WriteString(s.lit)
		} else {
			s.json(b)
		}
	}
	b.WriteByte('}')
}

func (t *tree) toml(b *strings.Builder, table []string) {
	var subs []string
	for _, k := range t.keys {
		if t.sub[k].sub == nil {
			fmt.Fprintf(b, "%s = %s\n", k, t.sub[k].lit)
		} else {
			subs = append(subs, k)
		}
	}
	for _, k := range subs {
		name := append(slices.Clone(table), k)
		fmt.Fprintf(b, "\n[%s]\n", strings.Join(name, "."))
		t.sub[k].toml(b, name)
	}
}

func filler(n *golangcisettings.Node, format string, i int) string {
	for n.Kind == "ptr" || n.Kind == "slice" {
		n = n.Elem
	}
	switch n.Kind {
	case "bool":
		return "true"
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64", "duration":
		return "7"
	case "struct", "map":
		return "{}"
	}
	if format == "yml" {
		return fmt.Sprintf("f%d", i)
	}
	return fmt.Sprintf(`"f%d"`, i)
}

func render(format, version string, ls []leaf, value func(leaf) string, upper bool) string {
	root := &tree{}
	if version == "2" {
		root.set([]string{"version"}, `"2"`)
	}
	for _, l := range ls {
		lit := value(l)
		if lit == "" {
			continue
		}
		linter, keys := l.linter, slices.Clone(l.keys)
		if upper {
			linter = strings.ToUpper(linter)
			for i := range keys {
				keys[i] = strings.ToUpper(keys[i])
			}
		}
		root.set(append(strings.Split(string(l.section), "."), append([]string{linter}, keys...)...), lit)
	}
	var b strings.Builder
	switch format {
	case "yml":
		b.WriteString("anchors: [&str v, &map {a: b}]\n")
		root.yaml(&b, "")
	case "json":
		root.json(&b)
		b.WriteByte('\n')
	default:
		root.toml(&b, nil)
	}
	return b.String()
}

func settingsFixtures(all map[string][]leaf) []fixture {
	kinds := append(slices.Clone(valueKinds), valueKind{"alias", "*str", "", ""}, valueKind{"merge", "{<<: *map}", "", ""})
	var out []fixture
	for _, version := range []string{"1", "2"} {
		for _, format := range []string{"yml", "toml", "json"} {
			prefix := "v" + version + "." + format + "."
			for _, k := range kinds {
				lit := map[string]string{"yml": k.yaml, "toml": k.toml, "json": k.json}[format]
				if lit == "" {
					continue
				}
				for _, sh := range shapes {
					value := func(l leaf) string {
						if sh.listless {
							return lit
						}
						items := make([]string, sh.n)
						for i := range items {
							items[i] = filler(l.node, format, i)
						}
						items[sh.at] = lit
						return "[" + strings.Join(items, ", ") + "]"
					}
					out = append(out, fixture{name: prefix + k.name + "." + sh.name, version: version, file: ".golangci." + format, config: render(format, version, all[version], value, false)})
				}
			}
			upper := func(l leaf) string { return "[" + filler(l.node, format, 0) + "]" }
			out = append(out, fixture{name: prefix + "keys-upper", version: version, file: ".golangci." + format, config: render(format, version, all[version], upper, true)})
		}
	}
	return out
}

type outcome struct {
	value  string
	errors []string
}

func (o outcome) String() string {
	return o.value + "\n" + strings.Join(o.errors, "\n")
}

func canonical(v any) string {
	var fix func(any) any
	fix = func(v any) any {
		switch x := v.(type) {
		case float64:
			if math.IsNaN(x) || math.IsInf(x, 0) {
				return fmt.Sprint(x)
			}
		case []any:
			out := make([]any, len(x))
			for i, e := range x {
				out[i] = fix(e)
			}
			return out
		case map[string]any:
			out := map[string]any{}
			for k, e := range x {
				out[k] = fix(e)
			}
			return out
		}
		return v
	}
	raw, err := json.Marshal(fix(v))
	if err != nil {
		return "unencodable: " + err.Error()
	}
	var back any
	_ = json.Unmarshal(raw, &back)
	raw, _ = json.Marshal(back)
	return string(raw)
}

func lookup(m map[string]any, keys []string) (any, bool) {
	var cur any = m
	for _, k := range keys {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		if cur, ok = mm[k]; !ok {
			return nil, false
		}
	}
	return cur, true
}

func attribute(messages []string, l leaf) []string {
	var out []string
	for _, m := range messages {
		for _, p := range []string{l.path(), l.v2Path()} {
			i := strings.Index(m, "'"+p)
			if i < 0 {
				continue
			}
			if rest := m[i+1+len(p):]; rest == "" || !strings.ContainsAny(rest[:1], "'[.") {
				continue
			}
			out = append(out, strings.ReplaceAll(strings.ReplaceAll(m, l.path(), "<path>"), l.v2Path(), "<path>"))
			break
		}
	}
	slices.Sort(out)
	return out
}

func zero(n *golangcisettings.Node) any {
	switch n.Kind {
	case "string":
		return ""
	case "bool":
		return false
	case "struct":
		return complete(map[string]any{}, n)
	case "ptr", "slice", "map", "any":
		return nil
	}
	return 0
}

func complete(v any, n *golangcisettings.Node) any {
	if v == nil || n == nil {
		return v
	}
	switch n.Kind {
	case "ptr":
		return complete(v, n.Elem)
	case "slice":
		items, ok := v.([]any)
		if !ok {
			return v
		}
		out := make([]any, len(items))
		for i, e := range items {
			out[i] = complete(e, n.Elem)
		}
		return out
	case "map":
		m, ok := v.(map[string]any)
		if !ok {
			return v
		}
		out := map[string]any{}
		for k, e := range m {
			out[k] = complete(e, n.Elem)
		}
		return out
	case "struct":
		m, ok := v.(map[string]any)
		if !ok {
			return v
		}
		out := map[string]any{}
		for _, f := range n.Fields {
			if e, ok := m[f.Key]; ok {
				out[f.Key] = complete(e, f.Type)
			} else {
				out[f.Key] = zero(f.Type)
			}
		}
		return out
	}
	return v
}

func vxlintOutcomes(s golangcisettings.Schema, f fixture, ls []leaf, v2 map[string]*golangcisettings.Node) (map[string]outcome, error) {
	out := map[string]outcome{}
	var failed error
	m, err := decode(f.file, []byte(f.config))
	if err != nil {
		for _, l := range ls {
			out[l.path()] = outcome{value: "parse error"}
		}
		return out, nil
	}
	var decoded map[string]any
	var messages []string
	collect := func(got map[string]any, err error) {
		if de := (*golangcisettings.Error)(nil); errors.As(err, &de) {
			messages = append(messages, de.Messages...)
		} else if err != nil {
			failed = fmt.Errorf("%s: %w", f.name, err)
		}
		maps.Copy(decoded, got)
	}
	decoded = map[string]any{}
	if f.version == "1" {
		section, _ := m["linters-settings"].(map[string]any)
		collect(golangcisettings.Decode(golangcisettings.V1, section))
	} else {
		for _, sec := range []golangcisettings.Section{golangcisettings.Linters, golangcisettings.Formatters} {
			top, _ := m[strings.Split(string(sec), ".")[0]].(map[string]any)
			section, _ := top["settings"].(map[string]any)
			got, err := golangcisettings.Decode(sec, section)
			collect(map[string]any{string(sec): got}, err)
		}
	}
	for _, l := range ls {
		var v any
		var ok bool
		if f.version == "1" {
			v, ok = lookup(decoded, append([]string{l.linter}, l.keys...))
		} else {
			v, ok = lookup(decoded, append([]string{string(l.section), l.linter}, l.keys...))
		}
		if !ok {
			v = defaultAt(s, l.v2Path())
		}
		out[l.path()] = outcome{value: canonical(complete(v, v2[l.v2Path()])), errors: attribute(messages, l)}
	}
	return out, failed
}

type probeResult struct {
	File       string         `json:"file"`
	Error      string         `json:"error"`
	Panics     []string       `json:"panics"`
	Linters    map[string]any `json:"linters"`
	Formatters map[string]any `json:"formatters"`
}

func peerOutcomes(r probeResult, ls []leaf) map[string]outcome {
	out := map[string]outcome{}
	var messages []string
	if r.Linters == nil && r.Formatters == nil {
		for _, l := range ls {
			out[l.path()] = outcome{value: "parse error"}
		}
		return out
	}
	for line := range strings.SplitSeq(r.Error, "\n") {
		messages = append(messages, strings.TrimPrefix(line, "* "))
	}
	for _, l := range ls {
		if slices.Contains(r.Panics, l.linter) {
			out[l.path()] = outcome{value: migratePanics}
			continue
		}
		parts := strings.Split(l.v2Path(), ".")
		tree := r.Linters
		if parts[0] == "formatters" {
			tree = r.Formatters
		}
		v, _ := lookup(tree, parts[2:])
		out[l.path()] = outcome{value: canonical(v), errors: attribute(messages, l)}
	}
	return out
}

type settingsGolden struct {
	Peer     string                    `json:"peer"`
	Texts    []string                  `json:"texts"`
	Classes  []string                  `json:"classes"`
	Fixtures map[string]string         `json:"fixtures"`
	Cases    map[string]map[string]int `json:"cases"`
}

func unsignedOverflow(f fixture, l leaf) bool {
	if f.version != "1" || strings.HasPrefix(f.name, "v1.yml.") || bare(l.node) != "uint" {
		return false
	}
	return strings.Contains(f.name, ".int-negative.") || strings.Contains(f.name, ".float-inf.")
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:5])
}

func TestSettingsDecodeMatchesGolangciLint(t *testing.T) {
	s, err := golangcisettings.Load()
	if err != nil {
		t.Fatal(err)
	}
	all := leaves(t, s)
	v2 := map[string]*golangcisettings.Node{}
	for _, l := range all["2"] {
		v2[l.path()] = l.node
	}
	all["1"] = slices.DeleteFunc(all["1"], func(l leaf) bool { return v2[l.v2Path()] == nil })
	classify(s, all, v2)
	fixtures := settingsFixtures(all)
	if *recordSettingsDecode {
		recordSettingsPeer(t, fixtures, all)
	}
	data, err := os.ReadFile(settingsDecodeGolden)
	if err != nil {
		t.Fatalf("%v: record it with go test ./migrate -run TestSettingsDecodeMatchesGolangciLint -record", err)
	}
	var golden settingsGolden
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatal(err)
	}
	class := map[string]string{}
	for i, c := range golden.Classes {
		class[c] = strconv.Itoa(i)
	}
	recorded := func(fixture string, l leaf) (string, bool) {
		id, ok := golden.Cases[fixture][l.path()]
		if !ok {
			id, ok = golden.Cases[fixture][class[l.class]]
		}
		if !ok || id < 0 || id >= len(golden.Texts) {
			return "", false
		}
		return golden.Texts[id], true
	}
	rewritten := map[string]bool{}
	byPath := map[string]leaf{}
	for _, l := range all["2"] {
		byPath[l.path()] = l
	}
	for _, l := range all["1"] {
		for _, f := range fixtures {
			name, ok := strings.CutPrefix(f.name, "v1.yml.")
			if !ok || strings.Contains(name, "null") || strings.Contains(name, "empty") {
				continue
			}
			v1Text, _ := recorded(f.name, l)
			v2Text, _ := recorded("v2.yml."+name, byPath[l.v2Path()])
			same := bare(l.node) == bare(byPath[l.v2Path()].node)
			v1Value, v1Errors, _ := strings.Cut(v1Text, "\n")
			v2Value, v2Errors, _ := strings.Cut(v2Text, "\n")
			if same && v1Errors == "" && v2Errors == "" && v1Value != v2Value {
				rewritten[l.path()] = true
			}
		}
	}
	if len(rewritten) > 0 {
		t.Logf("golangci-lint migrate rewrites these version 1 settings beyond decoding them, so lint/migrate carries them on its own: %s", strings.Join(slices.Sorted(maps.Keys(rewritten)), ", "))
	}
	outcomes := make([]map[string]outcome, len(fixtures))
	errs := make([]error, len(fixtures))
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i, f := range fixtures {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			outcomes[i], errs[i] = vxlintOutcomes(s, f, all[f.version], v2)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	failures, compared := 0, 0
	for i, f := range fixtures {
		if golden.Fixtures[f.name] != shortHash(f.config) {
			t.Fatalf("%s: the recording is stale; rerun with -record", f.name)
		}
		got := outcomes[i]
		for _, l := range all[f.version] {
			if rewritten[l.path()] {
				continue
			}
			want, ok := recorded(f.name, l)
			if !ok {
				t.Fatalf("%s: no recording for %s; rerun with -record", f.name, l.path())
			}
			if strings.HasPrefix(want, migratePanics) || unsignedOverflow(f, l) {
				continue
			}
			compared++
			if g := got[l.path()].String(); g != want {
				failures++
				if failures <= 40 {
					t.Errorf("%s %s:\ngolangci-lint 2.15.0:\n%s\nvxlint:\n%s", f.name, l.path(), want, g)
				}
			}
		}
	}
	t.Logf("%d fixtures, %d settings compared with golangci-lint 2.15.0, %d differ", len(fixtures), compared, failures)
	if failures > 40 {
		t.Errorf("%d differences in all", failures)
	}
}

func recordSettingsPeer(t *testing.T, fixtures []fixture, all map[string][]leaf) {
	t.Helper()
	probe := buildProbe(t)
	schema, err := exec.Command(probe, "schema").Output()
	if err != nil {
		t.Fatal(err)
	}
	var indented bytes.Buffer
	if err := json.Indent(&indented, schema, "", " "); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("..", "..", "kit", "golangcisettings", "schema.json"), indented.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var list bytes.Buffer
	for _, f := range fixtures {
		p := filepath.Join(dir, f.name, f.file)
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f.config), 0o600); err != nil {
			t.Fatal(err)
		}
		list.WriteString(p + "\n")
	}
	cmd := exec.Command(probe)
	cmd.Stdin = &list
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	if err != nil {
		t.Fatalf("golangci-lint probe: %v\n%s", err, stderr.String())
	}
	results := map[string]probeResult{}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(nil, 1<<28)
	for sc.Scan() {
		var r probeResult
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		rel, _ := filepath.Rel(dir, r.File)
		results[filepath.Dir(rel)] = r
	}
	golden := settingsGolden{
		Peer:     "golangci-lint 2.15.0's own loader (viper 1.12, mapstructure 1.5.0 onto config.NewDefault) for a version 2 config; its migrate (fakeloader, migrate.ToConfig, parser.Encode) then that loader for a version 1 config",
		Fixtures: map[string]string{},
		Cases:    map[string]map[string]int{},
	}
	texts := map[string]int{}
	classes := map[string]int{}
	intern := func(table map[string]int, list *[]string, s string) int {
		if i, ok := table[s]; ok {
			return i
		}
		table[s] = len(*list)
		*list = append(*list, s)
		return table[s]
	}
	for _, f := range fixtures {
		r, ok := results[f.name]
		if !ok {
			t.Fatalf("the probe printed nothing for %s", f.name)
		}
		golden.Fixtures[f.name] = shortHash(f.config)
		got := peerOutcomes(r, all[f.version])
		count := map[string]map[int]int{}
		for _, l := range all[f.version] {
			id := intern(texts, &golden.Texts, got[l.path()].String())
			if count[l.class] == nil {
				count[l.class] = map[int]int{}
			}
			count[l.class][id]++
		}
		c := map[string]int{}
		for _, l := range all[f.version] {
			best, n := 0, -1
			for _, id := range slices.Sorted(maps.Keys(count[l.class])) {
				if count[l.class][id] > n {
					best, n = id, count[l.class][id]
				}
			}
			key := strconv.Itoa(intern(classes, &golden.Classes, l.class))
			c[key] = best
			if id := texts[got[l.path()].String()]; id != best {
				c[l.path()] = id
			}
		}
		golden.Cases[f.name] = c
	}
	var buf bytes.Buffer
	head, err := json.MarshalIndent(struct {
		Peer     string            `json:"peer"`
		Texts    []string          `json:"texts"`
		Classes  []string          `json:"classes"`
		Fixtures map[string]string `json:"fixtures"`
	}{golden.Peer, golden.Texts, golden.Classes, golden.Fixtures}, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	buf.Write(head[:len(head)-2])
	buf.WriteString(",\n \"cases\": {\n")
	names := slices.Sorted(maps.Keys(golden.Cases))
	for i, name := range names {
		line, err := json.Marshal(golden.Cases[name])
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&buf, "  %q: %s", name, line)
		if i < len(names)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString(" }\n}\n")
	if err := os.WriteFile(settingsDecodeGolden, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func buildProbe(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOMODCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(strings.TrimSpace(string(out)), "github.com/golangci/golangci-lint/v2@v2.15.0")
	mod := filepath.Join(t.TempDir(), "golangci-lint")
	err = filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		dst := filepath.Join(mod, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o750)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o600)
	})
	if err != nil {
		t.Fatalf("golangci-lint 2.15.0 is not in the module cache: %v", err)
	}
	probeSrc, err := os.ReadFile(filepath.Join("testdata", "golangciprobe", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(mod, "pkg", "commands", "vxcprobe")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), probeSrc, 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "probe")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, "./pkg/commands/vxcprobe")
	build.Dir = mod
	build.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the golangci-lint probe: %v\n%s", err, b)
	}
	return bin
}
