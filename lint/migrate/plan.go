package migrate

import (
	"slices"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/config"
	"github.com/versatile-sh/vxc/kit/nolint"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/rules/declgroups"
	"github.com/versatile-sh/vxc/lint/rules/fileheader"
	"github.com/versatile-sh/vxc/lint/rules/namedresult"
)

// Status says how much of a source setting vxlint reproduces.
type Status string

// The three outcomes of mapping one setting.
const (
	Migrated    Status = "migrated"
	Partial     Status = "partial"
	Unsupported Status = "unsupported"
)

// Item is one setting of a source config and what happened to it.
type Item struct {
	Source string `json:"source"`
	Linter string `json:"linter"`
	Rule   string `json:"rule,omitempty"`
	Status Status `json:"status"`
	Note   string `json:"note,omitempty"`
}

type denied struct{ pkg, message string }

type denyList struct {
	name, files string
	skipDirs    []string
	deny        []denied
}

type plan struct {
	delegateGaps bool
	timeout      time.Duration
	concurrency  int
	mod          string
	cfgDir       string
	modRoot      string
	pathMode     string
	typedOpts    map[string]map[string]any
	delegate     []string
	levels       map[string]string
	denyOn       bool
	policy       *outImportPolicy
	deny         []denyList
	exclude      []string
	excludeRE    []string
	drops        []outExclusion
	severities   []outSeverity
	applied      map[string]string
	items        []Item
	typed        []string
	noUniq       bool
	maxSame      *int
	longLines    *lineLimits
	blankMax     *int64
	maxPer       *int
	buildTags    []string
	nolint       *nolint.Options
	declGroups   *declgroups.Options
	namedResult  *namedresult.Options
	fileHeader   *fileheader.Options
	configDir    string
	baseDir      string
	generated    string
	newCode      config.NewCode
	v1           bool
}

var ruleOrder = sync.OnceValue(func() []string { return append(rules.Names(), "nolint-unused") })

func (p *plan) add(source, linter, rule string, st Status, note string) {
	p.items = append(p.items, Item{Source: source, Linter: linter, Rule: rule, Status: st, Note: note})
}

func (p *plan) enable(rule, level string) {
	if p.levels == nil {
		p.levels = map[string]string{}
	}
	if p.levels[rule] != "error" {
		p.levels[rule] = level
	}
}

func (p *plan) addExclude(globs ...string) {
	for _, g := range globs {
		if !slices.Contains(p.exclude, g) {
			p.exclude = append(p.exclude, g)
		}
	}
}

func (p *plan) addExcludeRegexp(res ...string) {
	for _, r := range res {
		if !slices.Contains(p.excludeRE, r) {
			p.excludeRE = append(p.excludeRE, r)
		}
	}
}

func (p *plan) mapped() bool {
	for _, it := range p.items {
		if it.Status != Unsupported && it.Rule != "" {
			return true
		}
	}
	return false
}

type lineLimits struct{ length, tab *int64 }
