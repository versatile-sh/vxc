package config

import (
	"testing"

	"go.yaml.in/yaml/v3"
)

type cloneOptions struct {
	Tests *bool    `yaml:"tests"`
	Dirs  []string `yaml:"dirs"`
	Nest  *struct {
		Names map[string][]string `yaml:"names"`
	} `yaml:"nest"`
}

func TestOptionsForDoesNotWriteThroughTheSharedOptions(t *testing.T) {
	var base, override yaml.Node
	if err := yaml.Unmarshal([]byte("tests: false\ndirs: [a]\nnest: {names: {x: [1]}}\n"), &base); err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal([]byte("tests: true\ndirs: [b]\nnest: {names: {x: [2]}}\n"), &override); err != nil {
		t.Fatal(err)
	}
	var o cloneOptions
	if err := base.Decode(&o); err != nil {
		t.Fatal(err)
	}
	c := &Config[cloneOptions]{Options: o, Overrides: []Override{{Files: []Glob{"*_test.go"}, options: override.Content[0]}}}
	got := c.OptionsFor("a/x_test.go")
	if got.Tests == nil || !*got.Tests || got.Dirs[0] != "b" || got.Nest.Names["x"][0] != "2" {
		t.Fatalf("override not applied: %+v", got)
	}
	if again := c.OptionsFor("a/x.go"); again.Tests == nil || *again.Tests || again.Dirs[0] != "a" || again.Nest.Names["x"][0] != "1" {
		t.Fatalf("the override leaked into the file options: tests=%v dirs=%v", *again.Tests, again.Dirs)
	}
	if *o.Tests || o.Dirs[0] != "a" {
		t.Fatalf("the top-level options were written through: %+v", o)
	}
}
