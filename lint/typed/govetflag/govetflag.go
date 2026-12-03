// Package govetflag sets a golangci-lint govet.settings entry on the flags of a go vet pass, hosted or native.
package govetflag

import (
	"flag"
	"fmt"
	"reflect"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

type flagDefault struct {
	value flag.Value
	text  string
	set   reflect.Value
}

// For returns the Configure of the go vet pass a: each call resets the flags of a to their values when For ran, then
// sets the ones settings names, as golangci-lint does.
func For(a *analysis.Analyzer) func(settings map[string]any) (*analysis.Analyzer, error) {
	defaults := snapshot(a)
	return func(settings map[string]any) (*analysis.Analyzer, error) {
		flags, err := typedapi.GovetFlags(a.Name, settings)
		if err != nil {
			return nil, err
		}
		reset(defaults)
		for k, v := range flags {
			if err := a.Flags.Set(k, v); err != nil {
				return nil, fmt.Errorf("govet analyzer %s setting %s: %w", a.Name, k, err)
			}
		}
		return a, nil
	}
}

func snapshot(a *analysis.Analyzer) []flagDefault {
	var out []flagDefault
	a.Flags.VisitAll(func(f *flag.Flag) {
		d := flagDefault{value: f.Value, text: f.Value.String()}
		if m := reflect.ValueOf(f.Value); m.Kind() == reflect.Map {
			c := reflect.MakeMapWithSize(m.Type(), m.Len())
			for _, k := range m.MapKeys() {
				c.SetMapIndex(k, m.MapIndex(k))
			}
			d.set = c
		}
		out = append(out, d)
	})
	return out
}

func reset(defaults []flagDefault) {
	for _, d := range defaults {
		if d.set.IsValid() {
			m := reflect.ValueOf(d.value)
			m.Clear()
			for _, k := range d.set.MapKeys() {
				m.SetMapIndex(k, d.set.MapIndex(k))
			}
			continue
		}
		_ = d.value.Set(d.text)
	}
}
