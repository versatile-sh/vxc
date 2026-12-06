package main

import (
	"bufio"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/spf13/viper"

	"github.com/golangci/golangci-lint/v2/pkg/commands/internal/migrate"
	"github.com/golangci/golangci-lint/v2/pkg/commands/internal/migrate/fakeloader"
	"github.com/golangci/golangci-lint/v2/pkg/commands/internal/migrate/parser"
	"github.com/golangci/golangci-lint/v2/pkg/commands/internal/migrate/versionone"
	"github.com/golangci/golangci-lint/v2/pkg/config"
)

type node struct {
	Kind   string  `json:"kind"`
	Name   string  `json:"name,omitempty"`
	Text   bool    `json:"text,omitempty"`
	Elem   *node   `json:"elem,omitempty"`
	Fields []field `json:"fields,omitempty"`
}

type field struct {
	Key  string `json:"key"`
	Go   string `json:"go"`
	Tag  string `json:"tag"`
	Type *node  `json:"type"`
}

func typeNode(t reflect.Type) *node {
	n := kindNode(t)
	if n.Kind != "duration" && n.Kind != t.String() {
		n.Name = t.String()
	}
	n.Text = reflect.PointerTo(t).Implements(reflect.TypeFor[encoding.TextUnmarshaler]())
	return n
}

func kindNode(t reflect.Type) *node {
	switch t.Kind() {
	case reflect.Pointer:
		return &node{Kind: "ptr", Elem: typeNode(t.Elem())}
	case reflect.Slice:
		return &node{Kind: "slice", Elem: typeNode(t.Elem())}
	case reflect.Map:
		return &node{Kind: "map", Elem: typeNode(t.Elem())}
	case reflect.Interface:
		return &node{Kind: "any"}
	case reflect.Struct:
		n := &node{Kind: "struct"}
		var squashed []reflect.Type
		for i := range t.NumField() {
			f := t.Field(i)
			tag := f.Tag.Get("mapstructure")
			name, opts, _ := strings.Cut(tag, ",")
			if name == "-" || !f.IsExported() {
				continue
			}
			if opts == "squash" {
				squashed = append(squashed, f.Type)
				continue
			}
			if name == "" {
				name = f.Name
			}
			n.Fields = append(n.Fields, field{Key: name, Go: f.Name, Tag: string(f.Tag), Type: typeNode(f.Type)})
		}
		for _, t := range squashed {
			n.Fields = append(n.Fields, typeNode(t).Fields...)
		}
		return n
	case reflect.Int64:
		if t.PkgPath() == "time" && t.Name() == "Duration" {
			return &node{Kind: "duration"}
		}
	}
	return &node{Kind: t.Kind().String()}
}

func root(t reflect.Type, sections ...string) *node {
	n := typeNode(t)
	for _, s := range sections {
		cur := n
		keys := strings.Split(s, ".")
		for i, k := range keys {
			for j := range cur.Fields {
				if cur.Fields[j].Key != k {
					continue
				}
				if i == len(keys)-1 {
					cur.Fields[j].Type = &node{Kind: "section", Name: s}
				} else {
					cur = cur.Fields[j].Type
				}
				break
			}
		}
	}
	return n
}

func dump(v reflect.Value) any {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return nil
		}
		return dump(v.Elem())
	case reflect.Slice:
		if v.IsNil() {
			return nil
		}
		out := make([]any, v.Len())
		for i := range v.Len() {
			out[i] = dump(v.Index(i))
		}
		return out
	case reflect.Map:
		if v.IsNil() {
			return nil
		}
		out := map[string]any{}
		for _, k := range v.MapKeys() {
			out[fmt.Sprint(k.Interface())] = dump(v.MapIndex(k))
		}
		return out
	case reflect.Struct:
		out := map[string]any{}
		t := v.Type()
		for i := range t.NumField() {
			f := t.Field(i)
			name, opts, _ := strings.Cut(f.Tag.Get("mapstructure"), ",")
			if name == "-" || !f.IsExported() {
				continue
			}
			if opts == "squash" {
				for k, e := range dump(v.Field(i)).(map[string]any) {
					out[k] = e
				}
				continue
			}
			if name == "" {
				name = f.Name
			}
			out[name] = dump(v.Field(i))
		}
		return out
	case reflect.Float32, reflect.Float64:
		if f := v.Float(); math.IsNaN(f) || math.IsInf(f, 0) {
			return fmt.Sprint(f)
		}
	}
	return v.Interface()
}

type result struct {
	File       string   `json:"file"`
	Error      string   `json:"error,omitempty"`
	Migrate    string   `json:"migrate,omitempty"`
	Panics     []string `json:"panics,omitempty"`
	Linters    any      `json:"linters,omitempty"`
	Formatters any      `json:"formatters,omitempty"`
}

func clone(v reflect.Value) reflect.Value {
	out := reflect.New(v.Type()).Elem()
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			out.Set(clone(v.Elem()).Addr())
		}
	case reflect.Slice:
		if !v.IsNil() {
			out.Set(reflect.MakeSlice(v.Type(), v.Len(), v.Len()))
			for i := range v.Len() {
				out.Index(i).Set(clone(v.Index(i)))
			}
		}
	case reflect.Map:
		if !v.IsNil() {
			out.Set(reflect.MakeMapWithSize(v.Type(), v.Len()))
			for _, k := range v.MapKeys() {
				out.SetMapIndex(k, clone(v.MapIndex(k)))
			}
		}
	case reflect.Struct:
		out.Set(v)
		for i := range v.NumField() {
			if out.Field(i).CanSet() {
				out.Field(i).Set(clone(v.Field(i)))
			}
		}
	case reflect.Interface:
		if !v.IsNil() {
			out.Set(clone(v.Elem()))
		}
	default:
		out.Set(v)
	}
	return out
}

var pristine = func() reflect.Value {
	v := clone(reflect.ValueOf(config.NewDefault()).Elem())
	v.Addr().Interface().(*config.Config).Linters.Settings.Gosec.Concurrency = 0
	return v
}()

func fresh() *config.Config {
	cfg := clone(pristine).Addr().Interface().(*config.Config)
	return cfg
}

func loadV2(path string) (*config.Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	if filepath.Ext(path) == "" {
		v.SetConfigType("yaml")
	}
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("can't read viper config: %w", err)
	}
	cfg := fresh()
	if err := v.Unmarshal(cfg, viper.DecodeHook(config.DecodeHookFunc())); err != nil {
		return cfg, fmt.Errorf("can't unmarshal config by viper (flags, file): %w", err)
	}
	return cfg, nil
}

func fieldByTag(v reflect.Value, tag string) (reflect.Value, bool) {
	t := v.Type()
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("mapstructure"), ",")
		if name == tag {
			return v.Field(i), true
		}
	}
	return reflect.Value{}, false
}

func migrateOne(old *versionone.Config, path string) (cfg *config.Config, err error) {
	defer func() {
		if r := recover(); r != nil {
			cfg, err = nil, fmt.Errorf("panic: %v", r)
		}
	}()
	dst := filepath.Join(filepath.Dir(path), "migrated"+filepath.Ext(path))
	f, err := os.Create(dst)
	if err != nil {
		return nil, err
	}
	err = parser.Encode(migrate.ToConfig(old), f)
	_ = f.Close()
	if err != nil {
		return nil, err
	}
	defer os.Remove(dst)
	return loadV2(dst)
}

func loadV1(path string, r *result) (*config.Config, []string, error) {
	old := versionone.NewConfig()
	loadErr := fakeloader.Load(path, old)
	if loadErr != nil {
		r.Migrate = loadErr.Error()
	}
	if loadErr != nil && !strings.HasPrefix(loadErr.Error(), "decoding configuration file: ") {
		return nil, nil, loadErr
	}
	out := fresh()
	errs := []error{loadErr}
	var panics []string
	settings := reflect.ValueOf(&old.LintersSettings).Elem()
	t := settings.Type()
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("mapstructure"), ",")
		if name == "" || name == "-" || name == "stylecheck" || name == "gosimple" {
			continue
		}
		one := versionone.NewConfig()
		reflect.ValueOf(&one.LintersSettings).Elem().Field(i).Set(settings.Field(i))
		if name == "staticcheck" {
			one.LintersSettings.Stylecheck = old.LintersSettings.Stylecheck
			one.LintersSettings.Gosimple = old.LintersSettings.Gosimple
		}
		cfg, err := migrateOne(one, path)
		if err != nil && strings.HasPrefix(err.Error(), "panic: ") {
			panics = append(panics, name)
			continue
		}
		if err != nil {
			errs = append(errs, err)
		}
		if cfg == nil {
			continue
		}
		for _, side := range []struct{ dst, src reflect.Value }{
			{reflect.ValueOf(&out.Linters.Settings).Elem(), reflect.ValueOf(&cfg.Linters.Settings).Elem()},
			{reflect.ValueOf(&out.Formatters.Settings).Elem(), reflect.ValueOf(&cfg.Formatters.Settings).Elem()},
		} {
			if d, ok := fieldByTag(side.dst, name); ok {
				s, _ := fieldByTag(side.src, name)
				d.Set(s)
			}
		}
	}
	return out, panics, errors.Join(errs...)
}

func main() {
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	enc := json.NewEncoder(out)
	if len(os.Args) > 1 && os.Args[1] == "schema" {
		def := fresh()
		_ = enc.Encode(map[string]any{
			"v2": map[string]any{
				"linters":    typeNode(reflect.TypeFor[config.LintersSettings]()),
				"formatters": typeNode(reflect.TypeFor[config.FormatterSettings]()),
				"config":     root(reflect.TypeFor[config.Config](), "linters.settings", "formatters.settings"),
			},
			"v1": map[string]any{
				"linters": typeNode(reflect.TypeFor[versionone.LintersSettings]()),
				"config":  root(reflect.TypeFor[versionone.Config](), "linters-settings"),
			},
			"defaults": map[string]any{
				"linters":    dump(reflect.ValueOf(def.Linters.Settings)),
				"formatters": dump(reflect.ValueOf(def.Formatters.Settings)),
			},
		})
		return
	}
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(nil, 1<<20)
	var files []string
	for in.Scan() {
		files = append(files, in.Text())
	}
	sort.Strings(files)
	for _, path := range files {
		r := result{File: path}
		var cfg *config.Config
		var err error
		if strings.HasPrefix(filepath.Base(filepath.Dir(path)), "v1.") {
			cfg, r.Panics, err = loadV1(path, &r)
		} else {
			cfg, err = loadV2(path)
		}
		if err != nil {
			r.Error = err.Error()
		}
		if cfg != nil {
			r.Linters = dump(reflect.ValueOf(cfg.Linters.Settings))
			r.Formatters = dump(reflect.ValueOf(cfg.Formatters.Settings))
		}
		_ = enc.Encode(r)
	}
}
