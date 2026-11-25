package host

import (
	"flag"
	"fmt"
	"reflect"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// ConfigureGovet sets the flags settings names on the govet pass a, as golangci-lint does, and returns it.
func ConfigureGovet(a *analysis.Analyzer, settings map[string]any) (*analysis.Analyzer, error) {
	flags, err := typedapi.GovetFlags(a.Name, settings)
	if err != nil {
		return nil, err
	}
	resetFlags(a)
	for k, v := range flags {
		if err := a.Flags.Set(k, v); err != nil {
			return nil, fmt.Errorf("govet analyzer %s setting %s: %w", a.Name, k, err)
		}
	}
	return a, nil
}

type flagDefault struct {
	value flag.Value
	text  string
	set   reflect.Value
}

var govetDefaults = sync.OnceValue(snapshotGovet)

func snapshotGovet() map[*analysis.Analyzer][]flagDefault {
	out := map[*analysis.Analyzer][]flagDefault{}
	for _, a := range GovetPasses {
		a.Flags.VisitAll(func(f *flag.Flag) {
			d := flagDefault{value: f.Value, text: f.Value.String()}
			if m := reflect.ValueOf(f.Value); m.Kind() == reflect.Map {
				c := reflect.MakeMapWithSize(m.Type(), m.Len())
				for _, k := range m.MapKeys() {
					c.SetMapIndex(k, m.MapIndex(k))
				}
				d.set = c
			}
			out[a] = append(out[a], d)
		})
	}
	return out
}

func resetFlags(a *analysis.Analyzer) {
	for _, d := range govetDefaults()[a] {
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
