package config

import "slices"

// V1Formatters are the formatters of golangci-lint v1, in golangci-lint migrate's order.
var V1Formatters = []string{"gci", "gofmt", "gofumpt", "goimports"}

// V1DefaultExcludeDirs are the directory regexes golangci-lint v1 skips unless issues.exclude-dirs-use-default is false,
// which golangci-lint migrate writes into formatters.exclusions.paths.
var V1DefaultExcludeDirs = []string{"third_party$", "builtin$", "examples$"}

// V1Linters is the linters section of a golangci-lint v1 configuration.
type V1Linters struct {
	EnableAll, DisableAll, Fast bool
	Enable, Disable, Presets    []string
}

// V1Migration is what golangci-lint migrate 2.15.0 writes for a v1 linters section, each list sorted; Gosimple and
// Stylecheck tell whether the section had those linters on before migrate folded them into staticcheck.
type V1Migration struct {
	Default                     string
	Enable, Disable, Formatters []string
	Gosimple, Stylecheck        bool
}

// On reports whether the version 2 linter name runs under the migrated selection; standard are the linters of the
// standard default set.
func (m V1Migration) On(name string, standard []string) bool {
	if slices.Contains(m.Disable, name) {
		return false
	}
	return m.Default == "all" || slices.Contains(m.Enable, name) || m.Default == "" && slices.Contains(standard, name)
}

type v1Linter struct {
	name           string
	presets        []string
	slow, standard bool
	alt            []string
}

func (l v1Linter) is(name string) bool { return name == l.name || slices.Contains(l.alt, name) }

var v1Deprecated = []string{
	"deadcode", "execinquery", "exhaustivestruct", "exportloopref", "golint", "ifshort", "interfacer", "maligned",
	"nosnakecase", "scopelint", "structcheck", "tenv", "typecheck", "varcheck",
}

// MigrateV1Linters returns the selection golangci-lint migrate 2.15.0 writes for a v1 linters section, as recorded in
// testdata/v1linters.jsonl.
func MigrateV1Linters(l V1Linters) V1Migration {
	enabled := func(x v1Linter) bool { return slices.ContainsFunc(l.Enable, x.is) }
	disabled := func(x v1Linter) bool { return slices.ContainsFunc(l.Disable, x.is) }
	preset := func(x v1Linter) bool {
		return (!l.Fast || !x.slow) && slices.ContainsFunc(x.presets, func(p string) bool { return slices.Contains(l.Presets, p) })
	}
	var m V1Migration
	var enable, disable []string
	switch {
	case l.DisableAll:
		m.Default = "none"
		enable = append(v1Names(func(x v1Linter) bool { return preset(x) || enabled(x) }), v1Unknown(l.Enable)...)
	case l.EnableAll:
		m.Default = "all"
		disable = append(v1Names(func(x v1Linter) bool { return l.Fast && x.slow && !enabled(x) || disabled(x) }), v1Unknown(l.Disable)...)
	default:
		off := func(x v1Linter) bool { return x.standard && l.Fast && x.slow && !enabled(x) || disabled(x) }
		disable = append(v1Names(off), v1Unknown(l.Disable)...)
		enable = append(v1Names(func(x v1Linter) bool { return !x.standard && !off(x) && (preset(x) || enabled(x)) }), v1Unknown(l.Enable)...)
	}
	for _, f := range V1Formatters {
		if l.EnableAll && !slices.Contains(disable, f) || !l.EnableAll && slices.Contains(enable, f) {
			m.Formatters = append(m.Formatters, f)
		}
	}
	m.Gosimple = !slices.Contains(disable, "gosimple") && (m.Default != "none" || slices.Contains(enable, "gosimple"))
	m.Stylecheck = !slices.Contains(disable, "stylecheck") && (m.Default == "all" || slices.Contains(enable, "stylecheck"))
	for _, n := range enable {
		switch {
		case n == "gosimple" || n == "stylecheck":
			m.Enable = append(m.Enable, "staticcheck")
		case !slices.Contains(V1Formatters, n):
			m.Enable = append(m.Enable, n)
		}
	}
	for _, n := range disable {
		if n != "gosimple" && n != "stylecheck" && !slices.Contains(V1Formatters, n) {
			m.Disable = append(m.Disable, n)
		}
	}
	slices.Sort(m.Enable)
	slices.Sort(m.Disable)
	m.Enable, m.Disable = slices.Compact(m.Enable), slices.Compact(m.Disable)
	return m
}

func v1Names(keep func(v1Linter) bool) []string {
	var out []string
	for _, x := range v1Catalog {
		if keep(x) {
			out = append(out, x.name)
		}
	}
	return out
}

func v1Unknown(names []string) []string {
	var out []string
	for _, n := range names {
		known := slices.ContainsFunc(v1Catalog, func(x v1Linter) bool { return x.is(n) })
		if !known && !slices.Contains(v1Deprecated, n) && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

var v1Catalog = []v1Linter{
	{name: "asasalint", presets: []string{"bugs"}, slow: true},
	{name: "asciicheck", presets: []string{"bugs", "style"}},
	{name: "bidichk", presets: []string{"bugs"}},
	{name: "bodyclose", presets: []string{"performance", "bugs"}, slow: true},
	{name: "canonicalheader", presets: []string{"style"}, slow: true},
	{name: "containedctx", presets: []string{"style"}, slow: true},
	{name: "contextcheck", presets: []string{"bugs"}, slow: true},
	{name: "copyloopvar", presets: []string{"style"}},
	{name: "cyclop", presets: []string{"complexity"}},
	{name: "decorder", presets: []string{"style"}},
	{name: "depguard", presets: []string{"style", "import", "module"}},
	{name: "dogsled", presets: []string{"style"}},
	{name: "dupl", presets: []string{"style"}},
	{name: "dupword", presets: []string{"comment"}},
	{name: "durationcheck", presets: []string{"bugs"}, slow: true},
	{name: "err113", presets: []string{"style", "error"}, slow: true, alt: []string{"goerr113"}},
	{name: "errcheck", presets: []string{"bugs", "error"}, slow: true, standard: true},
	{name: "errchkjson", presets: []string{"bugs"}, slow: true},
	{name: "errname", presets: []string{"style"}, slow: true},
	{name: "errorlint", presets: []string{"bugs", "error"}, slow: true},
	{name: "exhaustive", presets: []string{"bugs"}, slow: true},
	{name: "exhaustruct", presets: []string{"style", "test"}, slow: true},
	{name: "exptostd", presets: []string{"style"}, slow: true},
	{name: "fatcontext", presets: []string{"performance"}, slow: true},
	{name: "forbidigo", presets: []string{"style"}, slow: true},
	{name: "forcetypeassert", presets: []string{"style"}, slow: true},
	{name: "funlen", presets: []string{"complexity"}},
	{name: "gci", presets: []string{"format", "import"}},
	{name: "ginkgolinter", presets: []string{"style"}, slow: true},
	{name: "gocheckcompilerdirectives", presets: []string{"bugs"}},
	{name: "gochecknoglobals", presets: []string{"style"}, slow: true},
	{name: "gochecknoinits", presets: []string{"style"}},
	{name: "gochecksumtype", presets: []string{"bugs"}, slow: true},
	{name: "gocognit", presets: []string{"complexity"}},
	{name: "goconst", presets: []string{"style"}},
	{name: "gocritic", presets: []string{"style", "metalinter"}, slow: true},
	{name: "gocyclo", presets: []string{"complexity"}},
	{name: "godot", presets: []string{"style", "comment"}},
	{name: "godox", presets: []string{"style", "comment"}},
	{name: "gofmt", presets: []string{"format"}},
	{name: "gofumpt", presets: []string{"format"}},
	{name: "goheader", presets: []string{"style"}},
	{name: "goimports", presets: []string{"format", "import"}},
	{name: "gomoddirectives", presets: []string{"style", "module"}},
	{name: "gomodguard", presets: []string{"style", "import", "module"}},
	{name: "goprintffuncname", presets: []string{"style"}},
	{name: "gosec", presets: []string{"bugs"}, slow: true, alt: []string{"gas"}},
	{name: "gosimple", presets: []string{"style"}, slow: true, standard: true, alt: []string{"megacheck"}},
	{name: "gosmopolitan", presets: []string{"bugs"}, slow: true},
	{name: "govet", presets: []string{"bugs", "metalinter"}, slow: true, standard: true, alt: []string{"vet", "vetshadow"}},
	{name: "grouper", presets: []string{"style"}},
	{name: "iface", presets: []string{"style"}, slow: true},
	{name: "import" + "as", presets: []string{"style"}, slow: true},
	{name: "inamedparam", presets: []string{"style"}},
	{name: "ineffassign", presets: []string{"unused"}, standard: true},
	{name: "interfacebloat", presets: []string{"style"}},
	{name: "intrange", presets: []string{"style"}, slow: true},
	{name: "ireturn", presets: []string{"style"}, slow: true},
	{name: "lll", presets: []string{"style"}},
	{name: "loggercheck", presets: []string{"style", "bugs"}, slow: true, alt: []string{"logrlint"}},
	{name: "maintidx", presets: []string{"complexity"}},
	{name: "makezero", presets: []string{"style", "bugs"}, slow: true},
	{name: "mirror", presets: []string{"style"}, slow: true},
	{name: "misspell", presets: []string{"style", "comment"}},
	{name: "mnd", presets: []string{"style"}, alt: []string{"gomnd"}},
	{name: "musttag", presets: []string{"style", "bugs"}, slow: true},
	{name: "nakedret", presets: []string{"style"}},
	{name: "nestif", presets: []string{"complexity"}},
	{name: "nilerr", presets: []string{"bugs"}, slow: true},
	{name: "nilnesserr", presets: []string{"bugs"}, slow: true},
	{name: "nilnil", presets: []string{"style"}, slow: true},
	{name: "nlreturn", presets: []string{"style"}},
	{name: "noctx", presets: []string{"performance", "bugs"}, slow: true},
	{name: "nolintlint", presets: []string{"style"}},
	{name: "nonamedreturns", presets: []string{"style"}, slow: true},
	{name: "nosprintfhostport", presets: []string{"style"}},
	{name: "paralleltest", presets: []string{"style", "test"}, slow: true},
	{name: "perfsprint", presets: []string{"performance"}, slow: true},
	{name: "prealloc", presets: []string{"performance"}},
	{name: "predeclared", presets: []string{"style"}},
	{name: "promlinter", presets: []string{"style"}},
	{name: "protogetter", presets: []string{"bugs"}, slow: true},
	{name: "reassign", presets: []string{"bugs"}, slow: true},
	{name: "recvcheck", presets: []string{"bugs"}, slow: true},
	{name: "revive", presets: []string{"style", "metalinter"}, slow: true},
	{name: "rowserrcheck", presets: []string{"bugs", "sql"}, slow: true},
	{name: "sloglint", presets: []string{"style"}, slow: true},
	{name: "spancheck", presets: []string{"bugs"}, slow: true},
	{name: "sqlclosecheck", presets: []string{"bugs", "sql"}, slow: true},
	{name: "staticcheck", presets: []string{"bugs", "metalinter"}, slow: true, standard: true, alt: []string{"megacheck"}},
	{name: "stylecheck", presets: []string{"style"}, slow: true},
	{name: "tagalign", presets: []string{"style"}},
	{name: "tagliatelle", presets: []string{"style"}, slow: true},
	{name: "testableexamples", presets: []string{"test"}},
	{name: "testifylint", presets: []string{"test", "bugs"}, slow: true},
	{name: "testpackage", presets: []string{"style", "test"}},
	{name: "thelper", presets: []string{"test"}, slow: true},
	{name: "tparallel", presets: []string{"style", "test"}, slow: true},
	{name: "unconvert", presets: []string{"style"}, slow: true},
	{name: "unparam", presets: []string{"unused"}, slow: true},
	{name: "unused", presets: []string{"unused"}, slow: true, standard: true, alt: []string{"megacheck"}},
	{name: "usestdlibvars", presets: []string{"style"}},
	{name: "usetesting", presets: []string{"test"}, slow: true},
	{name: "varnamelen", presets: []string{"style"}, slow: true},
	{name: "wastedassign", presets: []string{"style"}, slow: true},
	{name: "whitespace", presets: []string{"style"}},
	{name: "wrapcheck", presets: []string{"style", "error"}, slow: true},
	{name: "wsl", presets: []string{"style"}},
	{name: "zerologlint", presets: []string{"bugs"}, slow: true},
}
