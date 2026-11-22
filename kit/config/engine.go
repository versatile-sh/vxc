package config

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Engines are the places the typed analyzers can run, the values of typed-engine; auto, the default, is inprocess when
// the binary links the typed engine and subprocess when it does not.
var Engines = []string{"auto", "inprocess", "subprocess", "daemon", "off"}

// Engine is a typed-engine value, one of Engines.
type Engine string

// UnmarshalYAML reads one of Engines.
func (e *Engine) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.ScalarNode || !slices.Contains(Engines, n.Value) {
		return problem(n, "typed-engine takes one of %s", strings.Join(Engines, ", "))
	}
	*e = Engine(n.Value)
	return nil
}
