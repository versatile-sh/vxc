package migrate

import (
	"bytes"
	"slices"

	"github.com/versatile-sh/vxc/kit/nolint"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/rules/declgroups"
	"github.com/versatile-sh/vxc/lint/rules/fileheader"
	"github.com/versatile-sh/vxc/lint/rules/namedresult"
	"go.yaml.in/yaml/v3"
)

type levelMap struct{ m map[string]string }

func (l levelMap) MarshalYAML() (any, error) {
	n := &yaml.Node{Kind: yaml.MappingNode}
	for _, r := range ruleOrder() {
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

type outLong struct {
	LineLength *int64 `yaml:"line-length,omitempty"`
	TabWidth   *int64 `yaml:"tab-width,omitempty"`
}

type outBlank struct {
	Max *int64 `yaml:"max-blank-identifiers,omitempty"`
}

type outOptions struct {
	ForbidCall   *outForbid           `yaml:"forbid-call,omitempty"`
	DenyImport   *outDeny             `yaml:"deny-import,omitempty"`
	BlankAssign  *outBlank            `yaml:"blank-assign,omitempty"`
	LongLines    *outLong             `yaml:"max-line-length,omitempty"`
	ImportPolicy *outImportPolicy     `yaml:"import-policy,omitempty"`
	Nolint       *nolint.Options      `yaml:"nolint-unused,omitempty"`
	DeclGroups   *declgroups.Options  `yaml:"decl-groups,omitempty"`
	NamedResult  *namedresult.Options `yaml:"named-result,omitempty"`
	FileHeader   *fileheader.Options  `yaml:"file-header,omitempty"`
}

type outFile struct {
	Rules      levelMap                  `yaml:"rules"`
	Options    *outOptions               `yaml:"options,omitempty"`
	Exclude    []string                  `yaml:"exclude,omitempty"`
	ExcludeRE  []string                  `yaml:"exclude-regexp,omitempty"`
	Exclusions []outExclusion            `yaml:"exclusions,omitempty"`
	Severities []outSeverity             `yaml:"severities,omitempty"`
	Typed      []string                  `yaml:"typed,omitempty"`
	TypedOpts  map[string]map[string]any `yaml:"typed-options,omitempty"`
	Uniq       *bool                     `yaml:"uniq-by-line,omitempty"`
	MaxSame    *int                      `yaml:"max-same-issues,omitempty"`
	MaxPer     *int                      `yaml:"max-issues-per-linter,omitempty"`
	BuildTags  []string                  `yaml:"build-tags,omitempty"`
	Generated  string                    `yaml:"generated,omitempty"`
	New        bool                      `yaml:"new,omitempty"`
	FromRev    string                    `yaml:"new-from-rev,omitempty"`
	MergeBase  string                    `yaml:"new-from-merge-base,omitempty"`
	FromPatch  string                    `yaml:"new-from-patch,omitempty"`
	WholeFiles bool                      `yaml:"whole-files,omitempty"`
}

const schemaLine = "# yaml-language-server: $schema=https://raw.githubusercontent.com/versatile-sh/vxc/main/docs/vxlint.schema.json\n"

func (p *plan) render() (string, error) {
	levels := map[string]string{}
	off := rules.Off()
	for _, r := range ruleOrder() {
		if v, ok := p.levels[r]; ok {
			levels[r] = v
		} else if r != "nolint-unused" && !slices.Contains(off, r) {
			levels[r] = "off"
		}
	}
	out := outFile{Rules: levelMap{levels}, Exclude: p.exclude, ExcludeRE: p.excludeRE, Exclusions: p.drops, Severities: p.severities, Typed: p.typed, TypedOpts: p.typedOpts}
	out.MaxSame, out.BuildTags = p.maxSame, p.buildTags
	out.MaxPer = p.maxPer
	out.Generated, out.New, out.FromRev, out.MergeBase, out.FromPatch, out.WholeFiles = p.generated, p.newCode.New, p.newCode.FromRev, p.newCode.FromMergeBase, p.newCode.FromPatch, p.newCode.WholeFiles
	if p.noUniq {
		off := false
		out.Uniq = &off
	}
	var opts outOptions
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
	if p.longLines != nil && (p.longLines.length != nil || p.longLines.tab != nil) {
		opts.LongLines = &outLong{p.longLines.length, p.longLines.tab}
	}
	opts.Nolint = p.nolint
	if p.blankMax != nil {
		opts.BlankAssign = &outBlank{p.blankMax}
	}
	opts.NamedResult = p.namedResult
	opts.ImportPolicy = p.policy
	opts.FileHeader = p.fileHeader
	opts.DeclGroups = p.declGroups
	if opts.ForbidCall != nil || opts.DenyImport != nil || opts.BlankAssign != nil || opts.LongLines != nil || opts.Nolint != nil || opts.NamedResult != nil || opts.ImportPolicy != nil || opts.FileHeader != nil || opts.DeclGroups != nil {
		out.Options = &opts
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

type outSeverity struct {
	outExclusion `yaml:",inline"`
	Level        string `yaml:"level"`
}

type outExclusion struct {
	Linters    []string `yaml:"linters,omitempty"`
	Path       string   `yaml:"path,omitempty"`
	PathExcept string   `yaml:"path-except,omitempty"`
	Text       string   `yaml:"text,omitempty"`
	Source     string   `yaml:"source,omitempty"`
}
