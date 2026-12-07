package migrate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
	"go.yaml.in/yaml/v3"

	"github.com/versatile-sh/vxc/kit/golangcisettings"
)

var yamlLine = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`line (\d+): `) })

func decode(path string, data []byte) (map[string]any, error) {
	var out map[string]any
	var err error
	switch {
	case strings.HasSuffix(path, ".toml"), strings.HasSuffix(path, ".conf"):
		_, err = toml.NewDecoder(bytes.NewReader(data)).Decode(&out)
		var pe toml.ParseError
		if errors.As(err, &pe) {
			return nil, fmt.Errorf("%s:%d: %s", path, pe.Position.Line, pe.Message)
		}
		out = golangcisettings.TOML(out, data)
	case strings.HasSuffix(path, ".json"):
		err = json.Unmarshal(data, &out)
		var se *json.SyntaxError
		if errors.As(err, &se) {
			return nil, fmt.Errorf("%s:%d: %s", path, 1+bytes.Count(data[:se.Offset], []byte("\n")), se.Error())
		}
		if err == nil && !golangcisettings.HasVersion(out) {
			out = nil
			err = yaml.Unmarshal(data, &out)
		}
	default:
		err = yaml.Unmarshal(data, &out)
		if err != nil {
			line := 1
			if m := yamlLine().FindStringSubmatch(err.Error()); m != nil {
				line, _ = strconv.Atoi(m[1])
			}
			return nil, fmt.Errorf("%s:%d: %s", path, line, strings.TrimPrefix(yamlLine().ReplaceAllString(err.Error(), ""), "yaml: "))
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%s:1: %w", path, err)
	}
	if out == nil {
		out = map[string]any{}
	}
	return out, nil
}

func (d *doc) load(m map[string]any) map[string]any {
	out, err := golangcisettings.DecodeConfig(m, golangcisettings.Run)
	if err != nil && d.err == nil {
		d.err = err
		if _, ok := errors.AsType[*golangcisettings.Error](err); !ok {
			d.err = fmt.Errorf("%s:1: %w", d.path, err)
		}
	}
	if out == nil {
		return m
	}
	return out
}

type doc struct {
	path string
	data []byte
	err  error
}

func (d *doc) fail(key, want string) { d.failf(key, "%s must be %s", key, want) }

func (d *doc) failf(key, format string, a ...any) {
	if d.err != nil {
		return
	}
	line := 1
	re := regexp.MustCompile(`(^|[\s"'\[{,])` + regexp.QuoteMeta(key) + `["']?\s*[:=]`)
	for i, l := range strings.Split(string(d.data), "\n") {
		if re.MatchString(l) {
			line = i + 1
			break
		}
	}
	d.err = fmt.Errorf("%s:%d: %s", d.path, line, fmt.Sprintf(format, a...))
}

func (d *doc) obj(m map[string]any, key string) map[string]any {
	switch v := m[key].(type) {
	case nil:
		return nil
	case map[string]any:
		return v
	}
	d.fail(key, "a mapping")
	return nil
}

func (d *doc) list(m map[string]any, key string) []any {
	switch v := m[key].(type) {
	case nil:
		return nil
	case []any:
		return v
	default:
		return []any{v}
	}
}

func (d *doc) strs(m map[string]any, key string) []string {
	var elems []any
	switch v := m[key].(type) {
	case nil:
		return nil
	case string:
		if v == "" {
			return nil
		}
		elems = []any{v}
	case map[string]any:
		if len(v) > 0 {
			d.fail(key, "a list of strings")
			return nil
		}
	case []any:
		elems = v
	default:
		elems = []any{v}
	}
	out := make([]string, 0, len(elems))
	for _, e := range elems {
		s, ok := weakString(e)
		if !ok {
			d.fail(key, "a list of strings")
			return nil
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (d *doc) weakStrs(m map[string]any, key string) []string {
	var items []any
	switch v := m[key].(type) {
	case nil:
		return nil
	case []any:
		items = v
	case map[string]any:
		if len(v) > 0 {
			d.fail(key, "a list of strings")
		}
		return nil
	default:
		items = []any{v}
	}
	out := make([]string, 0, len(items))
	for _, e := range items {
		switch x := e.(type) {
		case nil:
			out = append(out, "")
		case string:
			out = append(out, x)
		case bool:
			out = append(out, map[bool]string{true: "1", false: "0"}[x])
		case int:
			out = append(out, strconv.Itoa(x))
		case int64:
			out = append(out, strconv.FormatInt(x, 10))
		case uint64:
			out = append(out, strconv.FormatUint(x, 10))
		case float64:
			out = append(out, strconv.FormatFloat(x, 'f', -1, 64))
		default:
			d.fail(key, "a list of strings")
			return nil
		}
	}
	return out
}

func (d *doc) str(m map[string]any, key string) string {
	switch v := m[key].(type) {
	case nil:
		return ""
	case string:
		return v
	case int64, float64, int:
		return fmt.Sprint(v)
	}
	d.fail(key, "a string")
	return ""
}

func (d *doc) flag(m map[string]any, key string) bool {
	if e, ok := m[key].(map[string]any); ok && len(e) == 0 {
		return false
	}
	return d.flagStrict(m, key)
}

func (d *doc) flagStrict(m map[string]any, key string) bool {
	v, err := looseBool(m[key])
	if err != nil {
		d.fail(key, "true or false")
	}
	return v
}
