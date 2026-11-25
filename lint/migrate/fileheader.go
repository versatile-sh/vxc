package migrate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/lint/rules/fileheader"
)

func (p *plan) goheader(d *doc, s map[string]any, use func(string, string, Status, string)) {
	var o fileheader.Options
	var ok bool
	if o.Template, ok = looseString(d, s, "template"); !ok {
		return
	}
	path, ok := looseString(d, s, "template-path")
	if !ok {
		return
	}
	if o.Template == "" && path != "" {
		body, err := os.ReadFile(p.templatePath(path))
		if err != nil {
			d.failf("template-path", "goheader: %v", unwrapPath(path, err))
			return
		}
		o.Template = strings.TrimSpace(string(body))
	}
	if o.Values, ok = p.goheaderValues(d, s["values"]); !ok {
		return
	}
	p.fileHeader = &o
	use("goheader", fileheader.Name, Migrated, "")
}

func (p *plan) templatePath(path string) string {
	if strings.Contains(path, "${config-path}") || strings.Contains(path, "${base-path}") {
		cfg := p.configDir
		if abs, err := filepath.Abs(cfg); err == nil {
			cfg = abs
		}
		return strings.NewReplacer("${config-path}", cfg, "${base-path}", cfg).Replace(path)
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(p.baseDir, path)
	}
	return path
}

func unwrapPath(path string, err error) error {
	var pe *os.PathError
	if errors.As(err, &pe) {
		return fmt.Errorf("open %s: %w", path, pe.Err)
	}
	return err
}

func (p *plan) goheaderValues(d *doc, v any) (fileheader.Values, bool) {
	var out fileheader.Values
	switch m := v.(type) {
	case nil:
		return out, true
	case map[string]any:
		for kind, raw := range m {
			var dst *map[string]string
			switch kind {
			case "const":
				dst = &out.Const
			case "regexp":
				dst = &out.Regexp
			default:
				d.failf("values", "goheader: unknown value type %s", kind)
				return out, false
			}
			vals, ok := d.valueMap(kind, raw)
			if !ok {
				return out, false
			}
			*dst = vals
		}
		return out, true
	}
	d.failf("values", "'linters.settings.goheader.values' expected a map, got '%T'", v)
	return out, false
}

func (d *doc) valueMap(kind string, raw any) (map[string]string, bool) {
	switch m := raw.(type) {
	case nil:
		return nil, true
	case map[string]any:
		out := map[string]string{}
		for k, v := range m {
			if v == nil {
				continue
			}
			s, err := scalarString(v)
			if err != nil {
				d.failf(k, "'linters.settings.goheader.values[%s][%s]' %v", kind, strings.ToLower(k), err)
				return nil, false
			}
			out[k] = s
		}
		return out, true
	case []any:
		if len(m) > 0 {
			d.failf(kind, "'linters.settings.goheader.values[%s][0]' expected a map, got '%T'", kind, m[0])
			return nil, false
		}
		return nil, true
	}
	d.failf(kind, "'linters.settings.goheader.values[%s]' expected a map, got '%T'", kind, raw)
	return nil, false
}

func looseString(d *doc, s map[string]any, key string) (string, bool) {
	v, ok := s[key]
	if !ok || v == nil {
		return "", true
	}
	out, err := scalarString(v)
	if err != nil {
		d.failf(key, "'linters.settings.goheader.%s' %v, value: '%v'", key, err, v)
		return "", false
	}
	return out, true
}

func scalarString(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	case bool:
		if x {
			return "1", nil
		}
		return "0", nil
	case int:
		return strconv.Itoa(x), nil
	case int64:
		return strconv.FormatInt(x, 10), nil
	case uint64:
		return strconv.FormatUint(x, 10), nil
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	}
	return "", fmt.Errorf("expected type 'string', got unconvertible type '%T'", v)
}
