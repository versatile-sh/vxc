package migrate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"go.yaml.in/yaml/v3"
)

var yamlLine = regexp.MustCompile(`line (\d+): `)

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
	case strings.HasSuffix(path, ".json"):
		err = json.Unmarshal(data, &out)
		var se *json.SyntaxError
		if errors.As(err, &se) {
			return nil, fmt.Errorf("%s:%d: %s", path, 1+bytes.Count(data[:se.Offset], []byte("\n")), se.Error())
		}
	default:
		err = yaml.Unmarshal(data, &out)
		if err != nil {
			line := 1
			if m := yamlLine.FindStringSubmatch(err.Error()); m != nil {
				line, _ = strconv.Atoi(m[1])
			}
			return nil, fmt.Errorf("%s:%d: %s", path, line, strings.TrimPrefix(yamlLine.ReplaceAllString(err.Error(), ""), "yaml: "))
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
	}
	d.fail(key, "a list")
	return nil
}

func (d *doc) strs(m map[string]any, key string) []string {
	var out []string
	for _, e := range d.list(m, key) {
		s, ok := e.(string)
		if !ok {
			d.fail(key, "a list of strings")
			return nil
		}
		out = append(out, s)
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
	switch v := m[key].(type) {
	case nil:
		return false
	case bool:
		return v
	}
	d.fail(key, "true or false")
	return false
}
