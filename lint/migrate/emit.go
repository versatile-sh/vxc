package migrate

import (
	"bytes"
	"slices"

	"github.com/versatile-sh/vxc/lint/rules"
	"go.yaml.in/yaml/v3"
)

type levelMap struct{ m map[string]string }

func (l levelMap) MarshalYAML() (any, error) {
	n := &yaml.Node{Kind: yaml.MappingNode}
	for _, r := range ruleOrder {
		if v, ok := l.m[r]; ok {
			k, val := &yaml.Node{}, &yaml.Node{}
			_ = k.Encode(r)
			_ = val.Encode(v)
			n.Content = append(n.Content, k, val)
		}
	}
	return n, nil
}

type outPattern struct {
	Match   string `yaml:"match"`
	Message string `yaml:"message,omitempty"`
}

type outForbid struct {
	Patterns     []outPattern `yaml:"patterns"`
	ExcludeDirs  *[]string    `yaml:"exclude-dirs,omitempty"`
	ExcludeFiles *[]string    `yaml:"exclude-files,omitempty"`
	Tests        *bool        `yaml:"tests,omitempty"`
}

type outDenied struct {
	Pkg     string `yaml:"pkg"`
	Message string `yaml:"message,omitempty"`
}

type outList struct {
	Name     string      `yaml:"name"`
	Files    string      `yaml:"files,omitempty"`
	SkipDirs []string    `yaml:"skip-dirs,omitempty"`
	Deny     []outDenied `yaml:"deny"`
}

type outDeny struct {
	Lists []outList `yaml:"lists"`
}

type outOptions struct {
	ForbidCall *outForbid `yaml:"forbid-call,omitempty"`
	DenyImport *outDeny   `yaml:"deny-import,omitempty"`
}

type outOverride struct {
	Files []string `yaml:"files"`
	Rules levelMap `yaml:"rules"`
}

type outFile struct {
	Rules     levelMap                  `yaml:"rules"`
	Options   *outOptions               `yaml:"options,omitempty"`
	Overrides []outOverride             `yaml:"overrides,omitempty"`
	Exclude   []string                  `yaml:"exclude,omitempty"`
	ExcludeRE []string                  `yaml:"exclude-regexp,omitempty"`
	Typed     []string                  `yaml:"typed,omitempty"`
	TypedOpts map[string]map[string]any `yaml:"typed-options,omitempty"`
	Uniq      *bool                     `yaml:"uniq-by-line,omitempty"`
	MaxSame   *int                      `yaml:"max-same-issues,omitempty"`
	BuildTags []string                  `yaml:"build-tags,omitempty"`
}

const schemaLine = "# yaml-language-server: $schema=https://raw.githubusercontent.com/versatile-sh/vxc/main/docs/vxlint.schema.json\n"

func (p *plan) render() (string, error) {
	levels := map[string]string{}
	off := rules.Off()
	for _, r := range ruleOrder {
		if v, ok := p.levels[r]; ok {
			levels[r] = v
		} else if r != "nolint-unused" && !slices.Contains(off, r) {
			levels[r] = "off"
		}
	}
	out := outFile{Rules: levelMap{levels}, Exclude: p.exclude, ExcludeRE: p.excludeRE, Typed: p.typed, TypedOpts: p.typedOpts}
	out.MaxSame, out.BuildTags = p.maxSame, p.buildTags
	if p.noUniq {
		off := false
		out.Uniq = &off
	}
	var opts outOptions
	if p.forbidSet {
		none := []string{}
		f := &outForbid{ExcludeDirs: &none, ExcludeFiles: &none}
		for _, x := range p.forbid {
			f.Patterns = append(f.Patterns, outPattern{x.match, x.message})
		}
		if p.noTests {
			off := false
			f.Tests = &off
		}
		opts.ForbidCall = f
	}
	if p.denyOn {
		dn := &outDeny{}
		for _, l := range p.deny {
			ol := outList{Name: l.name, Files: l.files, SkipDirs: l.skipDirs}
			if l.files == "all" {
				ol.Files = ""
			}
			for _, x := range l.deny {
				ol.Deny = append(ol.Deny, outDenied{x.pkg, x.message})
			}
			dn.Lists = append(dn.Lists, ol)
		}
		opts.DenyImport = dn
	}
	if opts.ForbidCall != nil || opts.DenyImport != nil {
		out.Options = &opts
	}
	for _, o := range p.overrides {
		out.Overrides = append(out.Overrides, outOverride{o.files, levelMap{o.levels}})
	}
	var buf bytes.Buffer
	buf.WriteString(schemaLine)
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(out); err != nil {
		return "", err
	}
	return buf.String(), enc.Close()
}
