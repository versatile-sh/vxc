package typedapi

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

// Entry is one typed analyzer as the command line and the config name it, with the linter that runs it elsewhere.
type Entry struct {
	Name   string
	Linter string
}

var (
	govet = []string{
		"appends", "asmdecl", "assign", "atomic", "atomicalign", "bools", "buildtag", "cgocall", "composites", "copylocks",
		"deepequalerrors", "defers", "directive", "errorsas", "fieldalignment", "findcall", "framepointer", "hostport",
		"httpmux", "httpresponse", "ifaceassert", "inline", "loopclosure", "lostcancel", "nilfunc", "nilness",
		"printf", "reflectvaluecompare", "shadow", "shift", "sigchanyzer", "slog", "sortslice", "stdmethods", "stdversion",
		"stringintconv", "structtag", "testinggoroutine", "tests", "timeformat", "unmarshal", "unreachable", "unsafeptr",
		"unusedresult", "unusedwrite", "waitgroup",
	}
	versatile = []string{"errstring", "noskipenv"}
	hosted    = []string{
		"asasalint", "asciicheck", "err113", "forcetypeassert", "gochecknoglobals", "noinlineerr", "bidichk", "bodyclose", "containedctx", "contextcheck", "copyloopvar", "dupl", "durationcheck", "errcheck", "errchkjson", "errname", "errorlint", "exhaustive", "fatcontext", "forbidigo", "gocheckcompilerdirectives", "gochecksumtype", "goconst", "gocritic", "gocyclo", "godot", "goprintffuncname", "gosec", "gosmopolitan", "importas", "ineffassign", "intrange", "loggercheck", "makezero", "mirror", "misspell", "modernize", "nakedret", "nilerr", "nilnil", "noctx", "nosprintfhostport", "perfsprint", "prealloc", "predeclared", "promlinter", "reassign", "revive", "rowserrcheck", "sloglint", "spancheck", "sqlclosecheck", "testifylint", "thelper", "tparallel", "unconvert", "unparam", "unused", "usestdlibvars", "usetesting", "wastedassign", "whitespace", "ireturn", "mnd", "paralleltest", "varnamelen", "decorder", "dupword", "ginkgolinter", "inamedparam", "cyclop", "funlen", "gocognit", "interfacebloat", "maintidx", "nestif", "godoclint", "iotamixing", "testpackage", "exhaustruct", "exhaustruct_v5", "funcorder", "godox", "nlreturn", "tagalign", "wsl", "wrapcheck", "wsl_v5", "canonicalheader", "exptostd", "nilnesserr", "testableexamples", "embeddedstructfieldcheck", "protogetter", "recvcheck", "unqueryvet", "arangolint", "clickhouselint", "iface", "gomoddirectives", "gomodguard", "gomodguard_v2", "tagliatelle", "zerologlint", "musttag",
	}
	staticcheck = []string{
		"QF1001", "QF1002", "QF1003", "QF1004", "QF1005", "QF1006", "QF1007", "QF1008", "QF1009", "QF1010", "QF1011",
		"QF1012", "S1000", "S1001", "S1002", "S1003", "S1004", "S1005", "S1006", "S1007", "S1008", "S1009", "S1010", "S1011",
		"S1012", "S1016", "S1017", "S1018", "S1019", "S1020", "S1021", "S1023", "S1024", "S1025", "S1028", "S1029", "S1030",
		"S1031", "S1032", "S1033", "S1034", "S1035", "S1036", "S1037", "S1038", "S1039", "S1040", "SA1000", "SA1001",
		"SA1002", "SA1003", "SA1004", "SA1005", "SA1006", "SA1007", "SA1008", "SA1010", "SA1011", "SA1012", "SA1013",
		"SA1014", "SA1015", "SA1016", "SA1017", "SA1018", "SA1019", "SA1020", "SA1021", "SA1023", "SA1024", "SA1025",
		"SA1026", "SA1027", "SA1028", "SA1029", "SA1030", "SA1031", "SA1032", "SA2000", "SA2001", "SA2002", "SA2003",
		"SA3000", "SA3001", "SA4000", "SA4001", "SA4003", "SA4004", "SA4005", "SA4006", "SA4008", "SA4009", "SA4010",
		"SA4011", "SA4012", "SA4013", "SA4014", "SA4015", "SA4016", "SA4017", "SA4018", "SA4019", "SA4020", "SA4021",
		"SA4022", "SA4023", "SA4024", "SA4025", "SA4026", "SA4027", "SA4028", "SA4029", "SA4030", "SA4031", "SA4032",
		"SA5000", "SA5001", "SA5002", "SA5003", "SA5004", "SA5005", "SA5007", "SA5008", "SA5009", "SA5010", "SA5012",
		"SA6000", "SA6001", "SA6002", "SA6003", "SA6005", "SA6006", "SA9001", "SA9002", "SA9003", "SA9004", "SA9005",
		"SA9006", "SA9007", "SA9008", "SA9009", "SA9010", "ST1000", "ST1001", "ST1003", "ST1005", "ST1006", "ST1008",
		"ST1011", "ST1012", "ST1013", "ST1015", "ST1016", "ST1017", "ST1018", "ST1019", "ST1020", "ST1021", "ST1022",
		"ST1023",
	}
)

// GovetDefaults names the passes golangci-lint's govet runs with no settings: go vet's own defaults.
var GovetDefaults = []string{
	"appends", "asmdecl", "assign", "atomic", "bools", "buildtag", "cgocall", "composites", "copylocks", "defers",
	"directive", "errorsas", "framepointer", "hostport", "httpresponse", "ifaceassert", "inline", "loopclosure",
	"lostcancel", "nilfunc", "printf", "shift", "sigchanyzer", "slog", "stdmethods", "stdversion", "stringintconv",
	"structtag", "testinggoroutine", "tests", "timeformat", "unmarshal", "unreachable", "unsafeptr", "unusedresult",
	"waitgroup",
}

var staticcheckOff = []string{"ST1000", "ST1003", "ST1016", "ST1020", "ST1021", "ST1022"}

// Members lists every analyzer of a linter (govet, staticcheck, versatile, a hosted linter), sorted.
var Members = sync.OnceValue(members)

// Groups names the analyzers a linter runs with no settings: golangci-lint's defaults for govet and staticcheck, every
// member for the others.
var Groups = sync.OnceValue(groups)

func members() map[string][]string {
	m := map[string][]string{"govet": govet, "staticcheck": staticcheck, "versatile": versatile}
	one := slices.Clone(hosted)
	for i, n := range hosted {
		m[n] = one[i : i+1 : i+1]
	}
	return m
}

func groups() map[string][]string {
	g := maps.Clone(Members())
	g["govet"] = slices.Sorted(slices.Values(GovetDefaults))
	g["staticcheck"] = slices.DeleteFunc(slices.Clone(staticcheck), func(n string) bool { return slices.Contains(staticcheckOff, n) })
	return g
}

func linterOf(group string) string {
	if group == "versatile" {
		return ""
	}
	return group
}

// Names returns every analyzer name in sorted order.
func Names() []string {
	out := slices.Concat(govet, versatile, hosted, staticcheck)
	slices.Sort(out)
	return out
}

func lookup(name string) (Entry, bool) {
	for g, names := range Members() {
		if slices.Contains(names, name) {
			return Entry{Name: name, Linter: linterOf(g)}, true
		}
	}
	return Entry{}, false
}

// Select returns the analyzers named, a group's analyzers for its name, all of them for "all", sorted by name, or an
// error naming an unknown one.
func Select(names []string) ([]Entry, error) {
	if slices.Contains(names, "all") {
		names = Names()
	}
	var out []Entry
	for _, n := range names {
		expanded, ok := Groups()[n]
		if !ok {
			expanded = []string{n}
		}
		for _, name := range expanded {
			e, ok := lookup(name)
			if !ok {
				return nil, fmt.Errorf("unknown typed analyzer %q; known: the groups govet, staticcheck and versatile, or one of %s", name, strings.Join(Names(), ", "))
			}
			if !slices.Contains(out, e) {
				out = append(out, e)
			}
		}
	}
	slices.SortFunc(out, func(a, b Entry) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}
