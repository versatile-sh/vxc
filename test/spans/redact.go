package spans

import (
	"regexp"
	"strings"
)

const redacted = "redacted"

const (
	flagUnknown = iota
	flagBool
	flagValued
	flagURL
)

type flagSpec struct {
	kind  int
	shape *regexp.Regexp
}

var (
	reRegex     = regexp.MustCompile(`^[A-Za-z0-9_.^$|()*+?\[\]\\/-]*$`)
	reTags      = regexp.MustCompile(`^[A-Za-z0-9_.,]+$`)
	rePath      = regexp.MustCompile(`^(?:/|\./|\.\./)?[A-Za-z0-9_.+~-]+(?:/[A-Za-z0-9_.+~-]+)*/?$`)
	reCount     = regexp.MustCompile(`^[0-9]+(?:,[0-9]+)*$`)
	reDuration  = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]+)?(?:ns|us|ms|s|m|h|x))+$|^[0-9]+$`)
	reCoverMode = regexp.MustCompile(`^(?:set|count|atomic)$`)
	reMod       = regexp.MustCompile(`^(?:mod|vendor|readonly)$`)
	reShuffle   = regexp.MustCompile(`^(?:on|off|[0-9]+)$`)
	reWords     = regexp.MustCompile(`^[a-z0-9,-]+$`)
	reLetters   = regexp.MustCompile(`^[A-Za-z]+$`)
	rePackages  = regexp.MustCompile(`^[A-Za-z0-9_.,/+~-]+$`)
	reImport    = regexp.MustCompile(`^[A-Za-z0-9_.+~/-]+$`)
	reGitConfig = regexp.MustCompile(`^core\.quotepath=(?:on|off|true|false)$`)
	reGitRev    = regexp.MustCompile(`^[A-Za-z0-9_./~^{}:+-]+$`)
	pathShape   = regexp.MustCompile(`^(?:/|\./|\.\./|~/)?[A-Za-z0-9_.+~-]+(?:/(?:[A-Za-z0-9_.+~-]+|\.\.\.))*$`)
	fileExt     = regexp.MustCompile(`\.(?:go|test|json|jsonl|txt|out|mod|sum|yml|yaml|log|exe|a|o)$`)
	flagName    = regexp.MustCompile(`^--?[A-Za-z0-9][A-Za-z0-9_.-]*$`)
	envName     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	goEnvName   = regexp.MustCompile(`^GO[A-Z0-9_]*$`)
	schemeName  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*$`)
	queryKey    = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,32}$`)
	tokenBody   = regexp.MustCompile(`^[A-Za-z0-9+=_-]{20,}$`)
)

var tokenPrefixes = []string{"ghp_", "gho_", "ghu_", "ghs_", "ghr_", "github_pat_", "glpat-", "xox", "sk-", "sk_", "pk_", "AKIA", "AIza", "eyJ", "npm_"}

var flagSpecs = func() map[string]flagSpec {
	m := map[string]flagSpec{}
	set := func(kind int, shape *regexp.Regexp, names string) {
		for _, n := range strings.Fields(names) {
			m[n] = flagSpec{kind, shape}
		}
	}
	set(flagBool, nil, `race v short c json a n x work trimpath failfast fullpath cover z q quiet porcelain name-only name-status no-renames
		show-toplevel is-inside-work-tree verify abbrev-ref cached untracked others exclude-standard r full-tree
		test.v test.short test.failfast test.paniconexit0 test.fullpath test.benchmem benchmem`)
	set(flagValued, reRegex, "run skip bench test.run test.skip test.bench test.list")
	set(flagValued, reTags, "tags")
	set(flagValued, rePath, `o C modfile overlay pgo coverprofile test.testlogfile test.coverprofile test.outputdir test.gocoverdir
		test.memprofile test.cpuprofile test.blockprofile test.mutexprofile test.trace`)
	set(flagValued, reCount, "count p parallel cpu test.count test.parallel test.cpu")
	set(flagValued, reDuration, "timeout benchtime test.timeout test.benchtime")
	set(flagValued, reCoverMode, "covermode")
	set(flagValued, reMod, "mod")
	set(flagValued, reShuffle, "test.shuffle")
	set(flagValued, reWords, "vet buildmode")
	set(flagValued, reLetters, "diff-filter")
	set(flagValued, rePackages, "coverpkg")
	set(flagURL, nil, "remote")
	return m
}()

var cmdSpecs = map[string]map[string]flagSpec{
	"git":       {"c": {flagValued, reGitConfig}, "C": {flagValued, rePath}},
	"test2json": {"t": {flagBool, nil}, "p": {flagValued, reImport}},
}

var gitObjectVerbs = wordSet("rev-parse diff merge-base show log cat-file ls-tree rev-list")

var verbs = wordSet("test build list env tool link compile vet run version install ls-files status rev-parse diff merge-base show log cat-file ls-tree rev-list")

func wordSet(words string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(words) {
		m[w] = true
	}
	return m
}

func specFor(cmd, name string) flagSpec {
	table := cmdSpecs[cmd]
	if strings.HasPrefix(cmd, "test2json") {
		table = cmdSpecs["test2json"]
	}
	if s, ok := table[name]; ok {
		return s
	}
	return flagSpecs[name]
}

type redactor struct {
	cmd     string
	verb    string
	literal bool
	pending flagSpec
	waiting bool
}

func redactArgs(cmd string, args []string) []string {
	r := &redactor{cmd: cmd}
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = r.next(a)
	}
	return out
}

func (r *redactor) next(a string) string {
	switch {
	case r.literal:
		return r.positional(a)
	case r.waiting:
		r.waiting = false
		return flagValue(r.pending, a)
	case a == "--":
		r.literal = true
		return a
	case strings.HasPrefix(a, "-") && len(a) > 1:
		return r.flag(a)
	}
	return r.positional(a)
}

func (r *redactor) flag(a string) string {
	name, value, has := strings.Cut(a, "=")
	if !flagName.MatchString(name) {
		return redacted
	}
	spec := specFor(r.cmd, strings.TrimLeft(name, "-"))
	if has {
		return name + "=" + flagValue(spec, value)
	}
	if spec.kind != flagBool {
		r.pending, r.waiting = spec, true
	}
	return name
}

func flagValue(spec flagSpec, v string) string {
	switch spec.kind {
	case flagValued:
		if spec.shape.MatchString(v) {
			return v
		}
	case flagURL:
		return redactURLOrPath(v)
	case flagBool:
		switch v {
		case "true", "false", "0", "1", "test2json":
			return v
		}
	}
	return redacted
}

func (r *redactor) positional(a string) string {
	switch {
	case a == "":
		return a
	case isAssignment(a):
		name, _, _ := strings.Cut(a, "=")
		return name + "=" + redacted
	case strings.Contains(a, "://"):
		return redactURL(a)
	case verbs[a], goEnvName.MatchString(a):
		if r.cmd == "git" && r.verb == "" {
			r.verb = a
		}
		return a
	case r.cmd == "git" && gitObjectVerbs[r.verb] && reGitRev.MatchString(a):
		return a
	case pathShape.MatchString(a) && (strings.Contains(a, "/") || fileExt.MatchString(a)):
		return a
	}
	return redacted
}

func isAssignment(a string) bool {
	name, _, ok := strings.Cut(a, "=")
	return ok && envName.MatchString(name)
}

func redactURLOrPath(v string) string {
	if strings.Contains(v, "://") {
		return redactURL(v)
	}
	return redacted
}

func redactURL(a string) string {
	i := strings.Index(a, "://")
	scheme, rest := a[:i], a[i+3:]
	if !schemeName.MatchString(scheme) {
		return redacted
	}
	auth, tail := splitAuthority(rest)
	masked := false
	if at := strings.LastIndexByte(auth, '@'); at >= 0 {
		auth, masked = auth[at+1:], true
	} else if looksLikeUserinfo(auth) {
		if k := strings.LastIndexByte(rest, '@'); k >= 0 {
			auth, tail = splitAuthority(rest[k+1:])
			masked = true
		}
	}
	if masked {
		auth = redacted + "@" + auth
	}
	return scheme + "://" + auth + redactTail(tail)
}

func splitAuthority(rest string) (string, string) {
	end := strings.IndexAny(rest, "/?#")
	if end < 0 {
		return rest, ""
	}
	return rest[:end], rest[end:]
}

func looksLikeUserinfo(auth string) bool {
	if strings.HasPrefix(auth, "[") {
		j := strings.IndexByte(auth, ']')
		if j < 0 {
			return true
		}
		rem := auth[j+1:]
		return rem != "" && !(strings.HasPrefix(rem, ":") && onlyDigits(rem[1:]))
	}
	colon := strings.LastIndexByte(auth, ':')
	if colon < 0 {
		return false
	}
	port := auth[colon+1:]
	return port == "" || !onlyDigits(port)
}

func onlyDigits(s string) bool {
	return strings.Trim(s, "0123456789") == ""
}

func redactTail(tail string) string {
	if tail == "" {
		return ""
	}
	rest, _, hasFragment := strings.Cut(tail, "#")
	path, query, hasQuery := strings.Cut(rest, "?")
	out := redactPath(path)
	if hasQuery {
		out += "?" + redactQuery(query)
	}
	if hasFragment {
		out += "#" + redacted
	}
	return out
}

func redactPath(path string) string {
	segs := strings.Split(path, "/")
	for i, s := range segs {
		dec, ok := percentDecode(s)
		if !ok || tokenLike(dec) {
			segs[i] = redacted
		}
	}
	return strings.Join(segs, "/")
}

func redactQuery(query string) string {
	pairs := strings.FieldsFunc(query, func(r rune) bool { return r == '&' || r == ';' })
	for i, p := range pairs {
		key, _, ok := strings.Cut(p, "=")
		if ok && queryKey.MatchString(key) && !tokenLike(key) {
			pairs[i] = key + "=" + redacted
		} else {
			pairs[i] = redacted
		}
	}
	return strings.Join(pairs, "&")
}

func tokenLike(s string) bool {
	if tokenBody.MatchString(s) {
		return true
	}
	for _, p := range tokenPrefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func percentDecode(s string) (string, bool) {
	if !strings.Contains(s, "%") {
		return s, true
	}
	b := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			b = append(b, s[i])
			continue
		}
		if i+2 >= len(s) {
			return "", false
		}
		hi, ok1 := unhex(s[i+1])
		lo, ok2 := unhex(s[i+2])
		if !ok1 || !ok2 {
			return "", false
		}
		b = append(b, hi<<4|lo)
		i += 2
	}
	return string(b), true
}

func unhex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}
