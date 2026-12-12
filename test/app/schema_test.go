package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/test/app"
	"github.com/versatile-sh/vxc/test/telemetry"
	"github.com/versatile-sh/vxc/test/trace"
)

type schemaCase struct {
	file   string
	tag    string
	typ    reflect.Type
	title  string
	sample func(t *testing.T) any
}

const updateSchemas = "VXTEST_UPDATE_SCHEMAS"

var schemaCases = []schemaCase{
	{"vxtest.report.v1.schema.json", telemetry.Schema, reflect.TypeFor[telemetry.Run](), "vxtest -report document", sampleReport},
	{"vxtest.plan.v1.schema.json", app.PlanSchema, reflect.TypeFor[app.Plan](), "vxtest -format json dry-run plan", samplePlan},
	{"vxtest.summary.v1.schema.json", app.SummarySchema, reflect.TypeFor[app.Summary](), "vxtest -format agent final line", sampleSummary},
	{"vxtest.run.v1.schema.json", app.RunSchema, reflect.TypeFor[app.Run](), "vxtest last -format json record", sampleRun},
	{"vxtest.trace.v1.schema.json", trace.Schema, reflect.TypeFor[trace.Trace](), "vxtest -trace document", sampleTrace},
}

func schemaOf(t reflect.Type) map[string]any {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice:
		return map[string]any{"type": "array", "items": schemaOf(t.Elem())}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": schemaOf(t.Elem())}
	case reflect.Struct:
		if t == reflect.TypeFor[time.Time]() {
			return map[string]any{"type": "string", "format": "date-time"}
		}
		props, required := map[string]any{}, []string{}
		fields(t, props, &required)
		slices.Sort(required)
		out := map[string]any{"type": "object", "properties": props}
		if len(required) > 0 {
			out["required"] = required
		}
		return out
	}
	return map[string]any{}
}

func fields(t reflect.Type, props map[string]any, required *[]string) {
	for i := range t.NumField() {
		f := t.Field(i)
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		switch {
		case name == "-":
			continue
		case f.Anonymous && name == "":
			ft := f.Type
			for ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				fields(ft, props, required)
			}
			continue
		case !f.IsExported():
			continue
		case name == "":
			name = f.Name
		}
		props[name] = schemaOf(f.Type)
		if !strings.Contains(opts, "omitempty") {
			*required = append(*required, name)
		}
	}
}

func rootSchema(c schemaCase) map[string]any {
	s := schemaOf(c.typ)
	s["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	s["$id"] = "https://raw.githubusercontent.com/versatile-sh/vxc/main/docs/" + c.file
	s["title"] = c.title + " (" + c.tag + ")"
	props := s["properties"].(map[string]any)
	props["schema"] = map[string]any{"type": "string", "const": c.tag}
	return s
}

func encode(v any) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
	return b.Bytes()
}

func removed(old, now any, at string) []string {
	o, ok := old.(map[string]any)
	if !ok {
		return nil
	}
	n, _ := now.(map[string]any)
	var out []string
	if _, has := o["required"]; !has {
		out = append(out, newlyRequired(nil, n["required"], at)...)
	}
	for k, ov := range o {
		switch k {
		case "properties":
			op, _ := ov.(map[string]any)
			np, _ := n["properties"].(map[string]any)
			for name, sub := range op {
				nsub, ok := np[name]
				if !ok {
					out = append(out, at+"."+name+" was removed")
					continue
				}
				out = append(out, removed(sub, nsub, at+"."+name)...)
			}
		case "items", "additionalProperties":
			out = append(out, removed(ov, n[k], at+"[]")...)
		case "required":
			out = append(out, newlyRequired(ov, n["required"], at)...)
		case "type":
			if n["type"] != ov {
				out = append(out, fmt.Sprintf("%s changed type from %v to %v", at, ov, n["type"]))
			}
		case "const":
			if n["const"] != ov {
				out = append(out, fmt.Sprintf("%s changed its constant from %v to %v", at, ov, n["const"]))
			}
		}
	}
	return out
}

func requiredNames(v any, at string, out *[]string) map[string]bool {
	names := map[string]bool{}
	list, _ := v.([]any)
	for _, r := range list {
		name, ok := r.(string)
		if !ok {
			*out = append(*out, fmt.Sprintf("%s has a required entry that is not a string: %v", at, r))
			continue
		}
		names[name] = true
	}
	return names
}

func newlyRequired(old, now any, at string) []string {
	var out []string
	have, want := requiredNames(old, at, &out), requiredNames(now, at, &out)
	for r := range want {
		if !have[r] {
			out = append(out, at+"."+r+" became required")
		}
	}
	for r := range have {
		if !want[r] {
			out = append(out, at+"."+r+" stopped being required")
		}
	}
	slices.Sort(out)
	return out
}

func TestRemovedCatchesAChangeToRequired(t *testing.T) {
	old := map[string]any{"properties": map[string]any{"a": map[string]any{"type": "string"}}, "required": []any{"a"}}
	now := map[string]any{"properties": map[string]any{"a": map[string]any{"type": "string"}}}
	if got := removed(old, now, "x"); !slices.Equal(got, []string{"x.a stopped being required"}) {
		t.Fatalf("dropped required: %v", got)
	}
	now["required"] = []any{"a", "b"}
	now["properties"].(map[string]any)["b"] = map[string]any{"type": "string"}
	if got := removed(old, now, "x"); !slices.Equal(got, []string{"x.b became required"}) {
		t.Fatalf("new required: %v", got)
	}
	bare := map[string]any{"properties": map[string]any{"a": map[string]any{"type": "string"}}}
	if got := removed(bare, old, "x"); !slices.Equal(got, []string{"x.a became required"}) {
		t.Fatalf("required added to a schema that had none: %v", got)
	}
	if got := removed(old, map[string]any{"required": []any{1.0}}, "x"); len(got) == 0 {
		t.Fatal("a non-string required entry must be reported, not panic")
	}
	if got := removed(old, old, "x"); len(got) != 0 {
		t.Fatalf("unchanged: %v", got)
	}
}

func TestLastBackfillsTheSchemaOfARecordWrittenBeforeItWasTagged(t *testing.T) {
	dir, cache := schemaFixtureRun(t)
	run(t, dir, "-all", "-cache", cache, "-format", "agent")
	matches, err := filepath.Glob(filepath.Join(cache, "last", "*.json"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("records %v %v", matches, err)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	delete(doc, "schema")
	if err := os.WriteFile(matches[0], encode(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := app.LastCmd(t.Context(), dir, []string{"-cache", cache, "-format", "json"}, &out, &errOut); code != 0 {
		t.Fatalf("last: %d %s", code, errOut.String())
	}
	if got := decode(t, out.String()).(map[string]any)["schema"]; got != app.RunSchema {
		t.Fatalf("schema is %q, want %q", got, app.RunSchema)
	}
}

func TestSchemaFilesMatchTheTypesAndOnlyGrow(t *testing.T) {
	for _, c := range schemaCases {
		t.Run(c.tag, func(t *testing.T) {
			path := filepath.Join("..", "..", "docs", c.file)
			want := encode(rootSchema(c))
			if os.Getenv(updateSchemas) != "" {
				if err := os.WriteFile(path, want, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(got, want) {
				return
			}
			var old, now any
			_ = json.Unmarshal(got, &old)
			_ = json.Unmarshal(want, &now)
			if breaks := removed(old, now, c.tag); len(breaks) > 0 {
				t.Fatalf("%s breaks %s: %s\nA field removed or retyped needs a new schema version (vxtest.<name>/v2), not an edit of v1.", c.file, c.tag, strings.Join(breaks, "; "))
			}
			t.Fatalf("%s is behind the type (an additive change): regenerate it with %s=1 go test ./test/app -run TestSchemaFilesMatch and say so in the changelog", c.file, updateSchemas)
		})
	}
}

func conforms(doc, schema any, at string) []string {
	s, ok := schema.(map[string]any)
	if !ok || len(s) == 0 {
		return nil
	}
	var out []string
	typ, _ := s["type"].(string)
	switch v := doc.(type) {
	case nil:
		return []string{at + " is null"}
	case bool:
		if typ != "boolean" {
			out = append(out, at+" is a boolean, the schema says "+typ)
		}
	case string:
		if typ != "string" {
			out = append(out, at+" is a string, the schema says "+typ)
		}
		if c, ok := s["const"].(string); ok && c != v {
			out = append(out, fmt.Sprintf("%s is %q, the schema says %q", at, v, c))
		}
	case float64:
		if typ != "number" && !(typ == "integer" && v == float64(int64(v))) {
			out = append(out, fmt.Sprintf("%s is the number %v, the schema says %s", at, v, typ))
		}
	case []any:
		if typ != "array" {
			return []string{at + " is an array, the schema says " + typ}
		}
		for i, e := range v {
			out = append(out, conforms(e, s["items"], fmt.Sprintf("%s[%d]", at, i))...)
		}
	case map[string]any:
		if typ != "object" {
			return []string{at + " is an object, the schema says " + typ}
		}
		props, _ := s["properties"].(map[string]any)
		req, _ := s["required"].([]any)
		for _, r := range req {
			if _, ok := v[r.(string)]; !ok {
				out = append(out, at+"."+r.(string)+" is required and missing")
			}
		}
		for k, e := range v {
			switch {
			case props[k] != nil:
				out = append(out, conforms(e, props[k], at+"."+k)...)
			case s["additionalProperties"] != nil:
				out = append(out, conforms(e, s["additionalProperties"], at+"."+k)...)
			case props != nil:
				out = append(out, at+"."+k+" is in the output and not in the schema")
			}
		}
	}
	return out
}

func schemaFixtureRun(t *testing.T) (dir, cache string) {
	t.Helper()
	dir = repo(t)
	write(t, dir, map[string]string{
		"f/f.go":      "package f\n",
		"f/f_test.go": "package f\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { t.Fatal(\"red\") }\n",
	})
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "fixture")
	return dir, t.TempDir()
}

func decode(t *testing.T, raw string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, raw)
	}
	return v
}

func sampleReport(t *testing.T) any {
	t.Helper()
	dir, cache := schemaFixtureRun(t)
	file := filepath.Join(t.TempDir(), "report.json")
	run(t, dir, "-all", "-cache", cache, "-report", file)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return decode(t, string(raw))
}

func samplePlan(t *testing.T) any {
	t.Helper()
	dir, cache := schemaFixtureRun(t)
	_, out, _ := run(t, dir, "-all", "-cache", cache, "-dry-run", "-format", "json")
	return decode(t, out)
}

func sampleSummary(t *testing.T) any {
	t.Helper()
	dir, cache := schemaFixtureRun(t)
	_, out, _ := run(t, dir, "-all", "-cache", cache, "-format", "agent")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	return decode(t, lines[len(lines)-1])
}

func sampleRun(t *testing.T) any {
	t.Helper()
	dir, cache := schemaFixtureRun(t)
	run(t, dir, "-all", "-cache", cache, "-format", "agent")
	var out, errOut bytes.Buffer
	if code := app.LastCmd(t.Context(), dir, []string{"-cache", cache, "-format", "json"}, &out, &errOut); code != 0 {
		t.Fatalf("last: %d %s", code, errOut.String())
	}
	return decode(t, out.String())
}

func sampleTrace(t *testing.T) any {
	t.Helper()
	dir, cache := schemaFixtureRun(t)
	file := filepath.Join(t.TempDir(), "trace.json")
	run(t, dir, "-all", "-cache", cache, "-trace", file)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return decode(t, string(raw))
}

func TestRealOutputConformsToItsSchemaAndCarriesItsTag(t *testing.T) {
	for _, c := range schemaCases {
		t.Run(c.tag, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("..", "..", "docs", c.file))
			if err != nil {
				t.Fatal(err)
			}
			var schema any
			if err := json.Unmarshal(raw, &schema); err != nil {
				t.Fatal(err)
			}
			doc := c.sample(t)
			if got := doc.(map[string]any)["schema"]; got != c.tag {
				t.Fatalf("schema is %v, want %s", got, c.tag)
			}
			if bad := conforms(doc, schema, c.tag); len(bad) > 0 {
				t.Fatalf("output does not conform to %s:\n%s", c.file, strings.Join(bad, "\n"))
			}
		})
	}
}

func TestJUnitCarriesItsSchemaAsAProperty(t *testing.T) {
	dir, cache := schemaFixtureRun(t)
	file := filepath.Join(t.TempDir(), "j.xml")
	run(t, dir, "-all", "-cache", cache, "-junit", file)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	want := `<property name="vxtest.schema" value="` + telemetry.JUnitSchema + `">`
	if !strings.Contains(string(raw), want) {
		t.Fatalf("the testsuites element must carry %s:\n%.300s", want, raw)
	}
}
