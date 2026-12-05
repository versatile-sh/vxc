package migrate

import "slices"

const importAs = "import" + "as"

var v1SlowLinters = []string{
	"asasalint", "bodyclose", "canonicalheader", "containedctx", "contextcheck", "durationcheck", "err113", "errcheck",
	"errchkjson", "errname", "errorlint", "exhaustive", "exhaustruct", "exptostd", "fatcontext", "forbidigo",
	"forcetypeassert", "ginkgolinter", "gochecknoglobals", "gochecksumtype", "gocritic", "gosec", "gosimple",
	"gosmopolitan", "govet", "iface", importAs, "intrange", "ireturn", "loggercheck", "makezero", "mirror", "musttag",
	"nilerr", "nilnesserr", "nilnil", "noctx", "nonamedreturns", "paralleltest", "perfsprint", "protogetter", "reassign",
	"recvcheck", "revive", "rowserrcheck", "sloglint", "spancheck", "sqlclosecheck", "staticcheck", "stylecheck",
	"tagliatelle", "testifylint", "thelper", "tparallel", "unconvert", "unparam", "unused", "usetesting", "varnamelen",
	"wastedassign", "wrapcheck", "zerologlint",
}

var v1PresetMembers = map[string][]string{
	"bugs": {
		"asasalint", "asciicheck", "bidichk", "bodyclose", "contextcheck", "durationcheck", "errcheck", "errchkjson",
		"errorlint", "exhaustive", "gocheckcompilerdirectives", "gochecksumtype", "gosec", "gosmopolitan", "govet",
		"loggercheck", "makezero", "musttag", "nilerr", "nilnesserr", "noctx", "protogetter", "reassign", "recvcheck",
		"rowserrcheck", "spancheck", "sqlclosecheck", "staticcheck", "testifylint", "zerologlint",
	},
	"comment":     {"dupword", "godot", "godox", "misspell"},
	"complexity":  {"cyclop", "funlen", "gocognit", "gocyclo", "maintidx", "nestif"},
	"error":       {"err113", "errcheck", "errorlint", "wrapcheck"},
	"format":      {},
	"import":      {"depguard", "gomodguard"},
	"metalinter":  {"gocritic", "govet", "revive", "staticcheck"},
	"module":      {"depguard", "gomoddirectives", "gomodguard"},
	"performance": {"bodyclose", "fatcontext", "noctx", "perfsprint", "prealloc"},
	"sql":         {"rowserrcheck", "sqlclosecheck"},
	"style": {
		"asciicheck", "canonicalheader", "containedctx", "copyloopvar", "decorder", "depguard", "dogsled", "dupl", "err113",
		"errname", "exhaustruct", "exptostd", "forbidigo", "forcetypeassert", "ginkgolinter", "gochecknoglobals",
		"gochecknoinits", "goconst", "gocritic", "godot", "godox", "goheader", "gomoddirectives", "gomodguard",
		"goprintffuncname", "gosimple", "grouper", "iface", importAs, "inamedparam", "interfacebloat", "intrange", "ireturn",
		"lll", "loggercheck", "makezero", "mirror", "misspell", "mnd", "musttag", "nakedret", "nilnil", "nlreturn",
		"nolintlint", "nonamedreturns", "nosprintfhostport", "paralleltest", "predeclared", "promlinter", "revive",
		"sloglint", "staticcheck", "stylecheck", "tagalign", "tagliatelle", "testpackage", "tparallel", "unconvert",
		"usestdlibvars", "varnamelen", "wastedassign", "whitespace", "wrapcheck", "wsl",
	},
	"test":   {"exhaustruct", "paralleltest", "testableexamples", "testifylint", "testpackage", "thelper", "tparallel", "usetesting"},
	"unused": {"ineffassign", "unparam", "unused"},
}

func v1PresetLinters(presets []string) []string {
	var out []string
	for _, p := range presets {
		out = append(out, v1PresetMembers[p]...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}
