package migrate_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/versatile-sh/vxc/lint/migrate"
)

type schemaKey struct {
	path  string
	types []string
	enums []string
}

func readKeys(t *testing.T, name string) []schemaKey {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "keys", name))
	if err != nil {
		t.Fatal(err)
	}
	if name == "keys-v2.tsv" {
		assertPin(t, name, string(data))
	}
	var out []schemaKey
	for _, l := range strings.Split(string(data), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, "\t")
		if len(f) != 3 {
			t.Fatalf("%s: malformed line %q", name, l)
		}
		k := schemaKey{path: f[0], types: strings.Split(f[1], "|")}
		if f[2] != "" {
			k.enums = strings.Split(f[2], "|")
		}
		out = append(out, k)
	}
	return out
}

func assertPin(t *testing.T, name, data string) {
	t.Helper()
	mise, err := os.ReadFile(filepath.Join("..", "..", "mise.toml"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^golangci-lint\s*=\s*"([^"]+)"`).FindStringSubmatch(string(mise))
	if m == nil {
		t.Fatal("mise.toml has no golangci-lint pin")
	}
	want := "# golangci-lint " + m[1] + " configuration schema"
	if head, _, _ := strings.Cut(data, "\n"); head != want {
		t.Fatalf("%s header %q does not name the pin: want %q; regenerate with bun tools/golangci-keys.ts", name, head, want)
	}
}

func readIgnored(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "keys", "ignored.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, l := range strings.Split(string(data), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.SplitN(l, "\t", 4)
		if len(f) != 4 || !strings.HasPrefix(f[2], "#") || f[3] == "" {
			t.Fatalf("ignored.tsv: want version, path, #issue, reason: %q", l)
		}
		if _, dup := out[f[0]+"\t"+f[1]]; dup {
			t.Fatalf("ignored.tsv: %s %s listed twice", f[0], f[1])
		}
		out[f[0]+"\t"+f[1]] = f[2]
	}
	return out
}

func isLeaf(k schemaKey, all []schemaKey) bool {
	for _, o := range all {
		if strings.HasPrefix(o.path, k.path+".") || strings.HasPrefix(o.path, k.path+"[]") {
			return false
		}
	}
	return true
}

func nest(path string, v any) any {
	tok := strings.Split(path, ".")
	for i := len(tok) - 1; i >= 0; i-- {
		name, list := strings.CutSuffix(tok[i], "[]")
		if name == "<k>" {
			name = "probe-key"
		}
		if list {
			v = []any{v}
		}
		v = map[string]any{name: v}
	}
	return v
}

func merge(dst, src map[string]any) map[string]any {
	for k, v := range src {
		sm, ok := v.(map[string]any)
		dm, dok := dst[k].(map[string]any)
		switch {
		case ok && dok:
			dst[k] = merge(dm, sm)
		default:
			dst[k] = v
		}
	}
	return dst
}

func candidates(k schemaKey) []any {
	var out []any
	for _, ty := range k.types {
		switch ty {
		case "boolean", "?":
			out = append(out, true, false)
		case "integer":
			out = append(out, 7, 0)
		case "number":
			out = append(out, 0.5)
		case "string":
			out = append(out, "probe", "gochecknoinits")
		case "enum":
		case "array":
			out = append(out, []any{"probe"}, []any{"gochecknoinits"})
		case "object":
			out = append(out, map[string]any{"probe": "x"})
		}
	}
	for _, e := range k.enums {
		out = append(out, e)
		if slices.Contains(k.types, "array") {
			out = append(out, []any{e})
		}
	}
	return out
}

func owner(path string) (linter, formatter string) {
	for _, p := range []string{"linters.settings.", "linters-settings."} {
		if r, ok := strings.CutPrefix(path, p); ok {
			return strings.Split(r, ".")[0], ""
		}
	}
	if r, ok := strings.CutPrefix(path, "formatters.settings."); ok {
		return "", strings.Split(r, ".")[0]
	}
	return "", ""
}

func enabled(linter string) string {
	if linter != "" {
		return linter
	}
	return "gochecknoinits"
}

func baseConfig(v2 bool, linter, formatter, path string) map[string]any {
	if !v2 {
		l := map[string]any{"disable-all": true}
		if slices.Contains([]string{"linters.enable-all", "linters.presets", "linters.fast", "linters.disable"}, path) {
			l = map[string]any{}
		}
		l["enable"] = []any{enabled(linter)}
		return map[string]any{"linters": l}
	}
	l := map[string]any{"default": "none"}
	l["enable"] = []any{enabled(linter)}
	cfg := map[string]any{"version": "2", "linters": l}
	if formatter != "" {
		cfg["formatters"] = map[string]any{"enable": []any{formatter}}
	}
	return cfg
}

type outcome struct {
	config      string
	fingerprint string
	err         error
	delegate    []string
}

func probe(t *testing.T, cfg map[string]any) outcome {
	t.Helper()
	dir := t.TempDir()
	data, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	res, ok, err := migrate.Golangci(dir, dir)
	if err != nil {
		return outcome{err: err}
	}
	if !ok {
		t.Fatalf("no golangci-lint config read for %v", cfg)
	}
	return outcome{config: res.Config, fingerprint: fmt.Sprintf("%+v\n%v\nexit=%d generated=%q output=%+v", res.Items, res.Delegate, res.ExitCode, res.Generated, res.Output), delegate: res.Delegate}
}

const (
	read      = "read"
	noted     = "noted"
	rejected  = "rejected"
	delegated = "delegated"
	ignored   = "ignored"
)

func classifyCustom(t *testing.T, v2 bool, k schemaKey) string {
	t.Helper()
	cfg := merge(baseConfig(v2, "", "", k.path), nest(k.path, "probe").(map[string]any))
	l := cfg["linters"].(map[string]any)
	l["enable"] = append(l["enable"].([]any), "probe-key")
	if got := probe(t, cfg); got.err == nil && slices.Contains(got.delegate, "probe-key") {
		return delegated
	}
	return ignored
}

func classify(t *testing.T, v2 bool, k schemaKey) string {
	t.Helper()
	linter, formatter := owner(k.path)
	if linter == "custom" {
		return classifyCustom(t, v2, k)
	}
	base := baseConfig(v2, linter, formatter, k.path)
	baseline := probe(t, base)
	if baseline.err != nil {
		t.Fatalf("baseline of %s: %v", k.path, baseline.err)
	}
	verdict := ignored
	for _, v := range candidates(k) {
		cfg := merge(baseConfig(v2, linter, formatter, k.path), nest(k.path, v).(map[string]any))
		applyCompanion(cfg, k.path)
		got := probe(t, cfg)
		switch {
		case got.err != nil:
			if verdict == ignored {
				verdict = rejected
			}
		case got.config != baseline.config:
			return read
		case got.fingerprint != baseline.fingerprint:
			verdict = noted
		}
	}
	if verdict != ignored {
		return verdict
	}
	if linter != "" && slices.Contains(baseline.delegate, linter) || formatter != "" && slices.Contains(baseline.delegate, formatter) {
		return delegated
	}
	return ignored
}

func TestEveryConfigKeyIsReadOrFailsLoudly(t *testing.T) {
	ignoredKeys := readIgnored(t)
	seen := map[string]bool{}
	for _, tc := range []struct {
		version, file string
		v2            bool
	}{{"v2", "keys-v2.tsv", true}, {"v1", "keys-v1.tsv", false}} {
		t.Run(tc.version, func(t *testing.T) {
			all := readKeys(t, tc.file)
			counts, total := map[string]int{}, 0
			var unclassified, stale []string
			for _, k := range all {
				if !isLeaf(k, all) {
					continue
				}
				id := tc.version + "\t" + k.path
				got := classify(t, tc.v2, k)
				counts[got]++
				total++
				_, listed := ignoredKeys[id]
				seen[id] = true
				switch {
				case got == ignored && !listed:
					unclassified = append(unclassified, k.path)
				case got != ignored && listed:
					stale = append(stale, k.path)
				}
			}
			t.Logf("%s: %d leaf keys: read %d, noted %d, rejected %d, delegated %d, ignored %d", tc.version, total, counts[read], counts[noted], counts[rejected], counts[delegated], counts[ignored])
			sort.Strings(unclassified)
			sort.Strings(stale)
			if len(unclassified) > 0 {
				t.Errorf("keys that vxlint neither reads, notes, rejects nor delegates; read them, or list them in testdata/keys/ignored.tsv with an issue:\n  %s", strings.Join(unclassified, "\n  "))
			}
			if len(stale) > 0 {
				t.Errorf("keys listed in testdata/keys/ignored.tsv that vxlint now reads, notes, rejects or delegates; remove them:\n  %s", strings.Join(stale, "\n  "))
			}
		})
	}
	for id := range ignoredKeys {
		if !seen[id] {
			t.Errorf("testdata/keys/ignored.tsv lists %q, which is not a leaf key of its schema", id)
		}
	}
}

type companion struct {
	list, key string
	extra     map[string]any
}

var companions = []companion{
	{"linters.exclusions.rules[]", "", map[string]any{"linters": []any{"gochecknoinits"}}},
	{"linters.exclusions.rules[]", "linters", map[string]any{"path": "probe"}},
	{"issues.exclude-rules[]", "", map[string]any{"linters": []any{"gochecknoinits"}}},
	{"issues.exclude-rules[]", "linters", map[string]any{"path": "probe"}},
	{"severity.rules[]", "", map[string]any{"linters": []any{"gochecknoinits"}}},
	{"severity.rules[]", "linters", map[string]any{"severity": "warning"}},
	{"output.formats[]", "path", map[string]any{"format": "line-number"}},
}

var siblings = map[string]map[string]any{
	"linters.settings.nolintlint.allow-no-explanation": {"require-explanation": true},
	"linters-settings.nolintlint.allow-no-explanation": {"require-explanation": true},
	"output.print-issued-lines":                        {"formats": []any{map[string]any{"format": "line-number"}}},
	"output.print-linter-name":                         {"formats": []any{map[string]any{"format": "line-number"}}},
}

func applySiblings(cfg map[string]any, path string) {
	extra, ok := siblings[path]
	if !ok {
		return
	}
	parts := strings.Split(path, ".")
	node := cfg
	for _, p := range parts[:len(parts)-1] {
		next, _ := node[p].(map[string]any)
		if next == nil {
			next = map[string]any{}
			node[p] = next
		}
		node = next
	}
	for k, v := range extra {
		if _, set := node[k]; !set {
			node[k] = v
		}
	}
}

func applyCompanion(cfg map[string]any, path string) {
	applySiblings(cfg, path)
	for _, c := range companions {
		rest, ok := strings.CutPrefix(path, c.list+".")
		if !ok || (c.key == "") == (rest == c.key) {
			continue
		}
		node := cfg
		parts := strings.Split(strings.TrimSuffix(c.list, "[]"), ".")
		for _, p := range parts[:len(parts)-1] {
			node = node[p].(map[string]any)
		}
		item := node[parts[len(parts)-1]].([]any)[0].(map[string]any)
		for k, v := range c.extra {
			if _, set := item[k]; !set {
				item[k] = v
			}
		}
	}
}
