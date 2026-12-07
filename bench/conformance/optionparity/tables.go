package optionparity

// Probes are the probe tables of the linters the recorder covers: every linter of the inventory that has settings.
var Probes = map[string]Table{
	"wrapcheck": {
		Upstream: "wrapcheck",
		Values: map[string][]any{
			"extra-ignore-sigs[]":        {".Marshal(", ".Open("},
			"ignore-sigs[]":              {".Marshal(", ".Open("},
			"ignore-sig-regexps[]":       {`\.Marshal\(`, `\.Open\(`},
			"ignore-package-globs[]":     {"encoding/*", "os"},
			"ignore-interface-regexps[]": {"^I$", ".*"},
		},
	},
	"tagliatelle": {
		Upstream: "tagliatelle",
		Keys: map[string][]string{
			"case.rules.*":          tagNames,
			"case.extended-rules.*": tagNames,
			"case.extended-rules.*.initialism-overrides.*":             {"LHS", "RHS", "AWS", "ID", "URL"},
			"case.overrides[].rules.*":                                 tagNames,
			"case.overrides[].extended-rules.*":                        tagNames,
			"case.overrides[].extended-rules.*.initialism-overrides.*": {"LHS", "RHS", "AWS", "ID", "URL"},
		},
		Required: map[string]map[string]any{
			"case.extended-rules.*":             {"case": "camel"},
			"case.overrides[]":                  {"pkg": "$pkg"},
			"case.overrides[].extended-rules.*": {"case": "camel"},
		},
		With: map[string]map[string]any{
			"case.extended-rules.*.initialism-overrides.*":             {"extra-initialisms": true},
			"case.overrides[].extended-rules.*.initialism-overrides.*": {"extra-initialisms": true},
			"case.overrides[].pkg":                                     {"ignore": true},
		},
		Values: map[string][]any{
			"case.ignored-fields[]":             {"CommonServiceFooItem", "Name", "ID"},
			"case.overrides[].ignored-fields[]": {"CommonServiceFooItem", "Name", "ID"},
			"case.overrides[].pkg":              {"$pkg"},
		},
	},
	"wsl_v5": {
		Upstream: "wsl",
		Match:    "v5",
		Repo:     []string{"lint/typed/native/wslv5/testdata/src"},
		Context: map[string]map[string]any{
			"enable":  {"default": "none"},
			"disable": {"default": "all"},
		},
		Pairs: map[string][2]map[string]any{
			"enable[]=assign-exclusive": {{"default": "none", "enable": []any{"assign"}}, {"default": "none", "enable": []any{"assign", "assign-exclusive"}}},
			"enable[]=assign-expr":      {{"default": "none", "enable": []any{"assign"}}, {"default": "none", "enable": []any{"assign", "assign-expr"}}},
			"enable[]=cuddle-group":     {{"default": "none", "enable": []any{"if"}}, {"default": "none", "enable": []any{"if", "cuddle-group"}}},
		},
		Values: map[string][]any{
			"branch-max-lines":      {1, 3, 5, 10},
			"case-max-lines":        {1, 2, 3, 5},
			"cuddle-max-statements": {0, 2, 3, 5},
		},
	},
	"exhaustruct_v5": {
		Upstream: "exhaustruct",
		Match:    "v5",
		With: map[string]map[string]any{
			"enforce-patterns[]": {"explicit-mode": true},
		},
		Values: map[string][]any{
			"enforce-patterns[]":     {`.*\.ExhaustructCustom`, `.*\.ExhaustructCustom[\d]{1,2}`, ".*"},
			"ignore-patterns[]":      {`.*\.ExhaustructCustom`, `.*\.ExhaustructCustom[\d]{1,2}`, ".*"},
			"optional-patterns[]":    {`.*\.ExhaustructCustom`, `.*\.ExhaustructCustom[\d]{1,2}`, ".*"},
			"allow-empty-patterns[]": {`.*\.ExhaustructCustom`, `.*\.ExhaustructCustom[\d]{1,2}`, ".*"},
		},
	},
	"musttag": {
		Upstream: "musttag",
		Required: map[string]map[string]any{
			"functions[]": {"name": "example.com/m/x-enc.Encode", "tag": "enc", "arg-pos": 1},
		},
		Values: map[string][]any{
			"functions[].name":    {"example.com/m/x-enc.Encode"},
			"functions[].tag":     {"json", "xml"},
			"functions[].arg-pos": {0},
		},
		Pairs: map[string][2]map[string]any{
			"functions[].arg-pos": {
				{"functions": []any{map[string]any{"name": "example.com/m/x-enc.Encode", "tag": "enc", "arg-pos": 0}}},
				{"functions": []any{map[string]any{"name": "example.com/m/x-enc.Encode", "tag": "enc", "arg-pos": 1}}},
			},
		},
	},
	"gofumpt": {
		Upstream: "gofumpt",
		Values: map[string][]any{
			"module-path": {"encoding", "example.com/m", "github.com/golangci/golangci-lint"},
		},
	},
	"gci": {
		Upstream: "gci",
		With: map[string]map[string]any{
			"custom-order": {"sections": []any{"standard", "prefix(example.com/m/x-orders/b)", "default"}},
			"no-lex-order": {"sections": []any{"standard", "prefix(example.com/m/x-orders/b)", "prefix(example.com/m/x-orders/a)"}},
		},
		Values: map[string][]any{
			"sections[]": {"prefix(example.com/m)", "prefix(github.com)", "prefix(golang.org)"},
		},
		Cases: map[string]Case{
			"sections-one-standard":   {Unit: "tail", Settings: map[string]any{"sections": []any{"standard"}}, Native: true},
			"sections-one-prefix":     {Unit: "tail", Settings: map[string]any{"sections": []any{"prefix(example.com)"}}, Native: true},
			"sections-null-item":      {Unit: "sorted", Settings: map[string]any{"sections": []any{"default", nil}}},
			"sections-null-first":     {Unit: "sorted", Settings: map[string]any{"sections": []any{nil, "default"}}},
			"sections-scalar":         {Unit: "sorted", Settings: map[string]any{"sections": "default"}},
			"sections-scalar-list":    {Unit: "tail", Settings: map[string]any{"sections": "prefix(example.com),default"}},
			"sections-bool":           {Unit: "sorted", Settings: map[string]any{"sections": []any{true}}, Native: true},
			"standard-table":          {Unit: "simd", Settings: map[string]any{"sections": []any{"standard"}}},
			"standard-table-defaults": {Unit: "simd"},
		},
	},
	"gofmt": {
		Upstream: "gofmt",
		Required: map[string]map[string]any{
			"rewrite-rules[]": {"pattern": "interface{}", "replacement": "any"},
		},
		Values: map[string][]any{
			"rewrite-rules[].pattern":     {"interface{}", "a[b:len(a)]"},
			"rewrite-rules[].replacement": {"any"},
		},
	},
	"goimports": {
		Upstream: "goimports",
		Values: map[string][]any{
			"local-prefixes[]": {"example.com/m", "github.com/golangci/golangci-lint", "golang.org"},
		},
	},
	"bodyclose": {Upstream: "bodyclose"},
	"canonicalheader": {
		Upstream: "canonicalheader",
		Values: map[string][]any{
			"exclusions[]": {"XXX-XXX", "Test-HEader", "WWW-Authenticate"},
		},
	},
	"cyclop": {
		Upstream: "cyclop",
		Values: map[string][]any{
			"max-complexity":  {1, 5, 15},
			"package-average": {0.5, 1, 3},
		},
	},
	"depguard": {
		Upstream: "depguard",
		Keys:     map[string][]string{"rules.*": {"main"}},
		Required: map[string]map[string]any{
			"rules.*.deny[]": {"pkg": "log", "desc": "nope"},
		},
		With: map[string]map[string]any{
			"rules.*.files[]":   {"deny": []any{map[string]any{"pkg": "log", "desc": "nope"}}},
			"rules.*.allow[]":   {"deny": []any{map[string]any{"pkg": "log", "desc": "nope"}}},
			"rules.*.list-mode": {"allow": []any{"compress/gzip"}, "deny": []any{map[string]any{"pkg": "compress", "desc": "nope"}}},
		},
		Values: map[string][]any{
			"rules.*.allow[]":     {"$gostd", "log", "compress"},
			"rules.*.deny[].pkg":  {"log", "compress", "fmt"},
			"rules.*.deny[].desc": {"nope", "don't use it"},
			"rules.*.files[]":     {"$test", "!$test", "!**/*_ignore_file_rules.go", "$all"},
		},
	},
	"dogsled": {
		Upstream: "dogsled",
		Values:   map[string][]any{"max-blank-identifiers": {1, 3}},
	},
	"errcheck": {
		Upstream: "errcheck",
		Values: map[string][]any{
			"exclude-functions[]": {"io/ioutil.ReadFile", "io/ioutil.ReadDir", "fmt.Println", "os.Remove"},
		},
	},
	"exhaustive": {
		Upstream: "exhaustive",
		Values: map[string][]any{
			"check[]":             {"map", "switch"},
			"ignore-enum-members": {"West$", "Zero$", "."},
			"ignore-enum-types":   {"Direction", "."},
			"ignore-constants[]":  {"West$", "Zero$", "."},
			"ignore-types[]":      {"Direction", "."},
			"only-types[]":        {"Direction", "AccessControl", "."},
		},
	},
	"funlen": {
		Upstream: "funlen",
		Values: map[string][]any{
			"lines":      {5, 10, 20},
			"statements": {3, 5, 10},
		},
	},
	"goconst": {
		Upstream: "goconst",
		With: map[string]map[string]any{
			"ignore-functions[]": {"ignore-calls": false},
			"min":                {"numbers": true},
			"max":                {"numbers": true},
		},
		Pairs: map[string][2]map[string]any{
			"exclude-types[]=Call": {{"ignore-calls": false, "exclude-types": []any{"Binary"}}, {"ignore-calls": false, "exclude-types": []any{"Binary", "Call"}}},
			"numbers":              {{"min-len": 1}, {"min-len": 1, "numbers": true}},
			"min":                  {{"min-len": 1, "numbers": true, "max": 10}, {"min-len": 1, "numbers": true, "max": 10, "min": 1}},
		},
		Cases: map[string]Case{
			"ignore-string-values-invalid-regex": {Unit: "calls", Settings: map[string]any{"ignore-calls": false, "ignore-string-values": []any{"[unclosed", "callvalue"}}, Native: true},
			"ignore-strings-invalid-regex":       {Unit: "calls", Settings: map[string]any{"ignore-calls": false, "ignore-strings": "[unclosed"}, Native: true},
		},
		Values: map[string][]any{
			"ignore-functions[]":     {"fmt.Println", "fmt.Print", "fmt.*"},
			"ignore-string-values[]": {"needconst", "^already", "value$", "[unclosed"},
			"ignore-strings":         {"needconst", "value$", "[unclosed"},
			"min":                    {1, 10, 2000},
			"max":                    {1, 10, 2000},
			"min-len":                {2, 10, 12},
			"min-occurrences":        {2, 4, 6},
		},
	},
	"gocognit": {
		Upstream: "gocognit",
		Values:   map[string][]any{"min-complexity": {1, 2, 5}},
	},
	"goheader": {
		Upstream: "goheader",
		Keys: map[string][]string{
			"values.const.*":  {"title"},
			"values.regexp.*": {"title"},
		},
		Context: map[string]map[string]any{
			"values": {"template": "MY {{title}}"},
		},
		Values: map[string][]any{
			"template":        {"MY TITLE.", "MY {{title}}"},
			"template-path":   {"_header.tmpl", "${base-path}/_header.tmpl"},
			"values.const.*":  {"TITLE."},
			"values.regexp.*": {`TITLE\.`, "T.*"},
		},
	},
	"golines": {
		Upstream: "golines",
		Values: map[string][]any{
			"max-len": {40, 80},
			"tab-len": {1, 8},
		},
	},
	"gosmopolitan": {
		Upstream: "gosmopolitan",
		Values: map[string][]any{
			"escape-hatches[]":    {"fmt.Println", "example.com/m/up-gosmopolitan_escape_hatches.A"},
			"watch-for-scripts[]": {"Hiragana", "Latin", "Katakana", "Han"},
		},
	},
	"grouper": {Upstream: "grouper"},
	"interfacebloat": {
		Upstream: "interfacebloat",
		Values:   map[string][]any{"max": {1, 5, 11}},
	},
	"lll": {
		Upstream: "lll",
		Values: map[string][]any{
			"line-length": {40, 60, 80},
			"tab-width":   {4, 8},
		},
	},
	"loggercheck": {
		Values: map[string][]any{
			"rules[]": {"(*example.com/m/x-custom.Logger).Debugw", "example.com/m/x-custom.Printw"},
		},
	},
	"maintidx": {
		Upstream: "maintidx",
		Values:   map[string][]any{"under": {50, 100}},
	},
	"makezero": {Upstream: "makezero"},
	"misspell": {
		Upstream: "misspell",
		Required: map[string]map[string]any{
			"extra-words[]": {"typo": "iff", "correction": "if"},
		},
		Equivalent: map[string]string{
			"mode=default": "misspell.go of golangci-lint 2.15.0 switches on the mode: default falls to the branch an empty mode takes",
		},
		Values: map[string][]any{
			"extra-words[].typo":       {"iff", "cancelation"},
			"extra-words[].correction": {"if", "cancellation"},
			"ignore-rules[]":           {"lang" + "auge", "Dialogue", "success" + "full"},
		},
	},
	"modernize": {
		Upstream: "modernize",
		Repo:     []string{"lint/typed/native/testdata/upstream/modernize/go1.27"},
	},
	"nlreturn": {
		Upstream: "nlreturn",
		Values:   map[string][]any{"block-size": {2, 3}},
	},
	"nolintlint": {
		Upstream: "nolintlint",
		With: map[string]map[string]any{
			"allow-no-explanation[]": {"require-explanation": true},
			"require-specific":       {"allow-unused": true},
		},
		Values: map[string][]any{
			"allow-no-explanation[]": {"lll", "gocritic"},
			"allow-unused":           {true},
		},
	},
	"nonamedreturns": {Upstream: "nonamedreturns"},
	"promlinter": {
		Upstream: "promlinter",
		Values:   map[string][]any{"strict": {true}},
	},
	"protogetter": {
		Cases: map[string]Case{
			"skip-any-generated-with-generated-disabled": {Unit: "anygen", Needs: []string{"pb"}, Settings: map[string]any{"skip-any-generated": true}, Extra: Extra{Generated: "disable"}},
		},
		Values: map[string][]any{
			"skip-files[]":        {"*_skip.go", "**/x-plain/*.go"},
			"skip-generated-by[]": {"my-gen"},
		},
	},
	"rowserrcheck": {
		Upstream: "rowserrcheck",
		Values:   map[string][]any{"packages[]": {"example.com/m/x-sqlx"}},
	},
	"sloglint": {
		Upstream: "sloglint",
		Required: map[string]map[string]any{
			"custom-funcs[]": {"name": "example.com/m/x-log.Info", "msg-pos": 0, "args-pos": 1},
		},
		Values: map[string][]any{
			"allowed-keys[]":          {"foo", "bar", "baz"},
			"forbidden-keys[]":        {"foo", "bar", "baz"},
			"custom-funcs[].name":     {"example.com/m/x-log.Info"},
			"custom-funcs[].msg-pos":  {0},
			"custom-funcs[].args-pos": {1},
		},
		Pairs: map[string][2]map[string]any{
			"custom-funcs[].msg-pos": {
				{"msg-style": "lowercased", "custom-funcs": []any{map[string]any{"name": "example.com/m/x-log.Info", "msg-pos": 0, "args-pos": 1}}},
				{"msg-style": "lowercased", "custom-funcs": []any{map[string]any{"name": "example.com/m/x-log.Info", "msg-pos": 1, "args-pos": 1}}},
			},
			"custom-funcs[].args-pos": {
				{"custom-funcs": []any{map[string]any{"name": "example.com/m/x-log.Info", "msg-pos": 0, "args-pos": 1}}},
				{"custom-funcs": []any{map[string]any{"name": "example.com/m/x-log.Info", "msg-pos": 0, "args-pos": 3}}},
			},
		},
	},
	"spancheck": {
		With: map[string]map[string]any{
			"ignore-check-signatures[]": {"checks": []any{"set-status"}},
		},
		Pairs: map[string][2]map[string]any{
			"checks[]=end": {{"checks": []any{"set-status"}}, {"checks": []any{"set-status", "end"}}},
		},
		Values: map[string][]any{
			"extra-start-span-signatures[]": {`\.begin:opentelemetry`},
			"ignore-check-signatures[]":     {"recordErr"},
		},
	},
	"testifylint": {
		Upstream: "testifylint",
		Context: map[string]map[string]any{
			"enable":  {"disable-all": true},
			"disable": {"enable-all": true},
		},
		Pairs: map[string][2]map[string]any{
			"formatter.require-string-msg": {
				{"disable-all": true, "enable": []any{"formatter"}},
				{"disable-all": true, "enable": []any{"formatter"}, "formatter": map[string]any{"require-string-msg": true}},
			},
		},
		Values: map[string][]any{
			"expected-actual.pattern":  {"^result$", "^(res|want)$", "^want"},
			"require-error.fn-pattern": {"^NoError$", "^Error", "Is$"},
		},
	},
	"testpackage": {
		Upstream: "testpackage",
		Values: map[string][]any{
			"allow-packages[]": {"main", "testdata", "testpackage"},
			"skip-regexp":      {"testpackage_test.go", "_test.go"},
		},
	},
	"thelper":   {Upstream: "thelper"},
	"unconvert": {Upstream: "unconvert"},
	"unparam":   {Upstream: "unparam"},
	"unqueryvet": {
		Upstream: "unqueryvet",
		Enable: map[string][]string{
			"check-sql-builders": {"errcheck"},
			"sql-builders":       {"errcheck"},
		},
		Cases: map[string]Case{
			"sql-builders-in-syntax-mode": {Unit: "squirrel", Needs: []string{"gorm", "sqlx", "pgx", "bun", "sqlboiler", "ent", "jet"}, Settings: map[string]any{"check-sql-builders": true}},
		},
		Required: map[string]map[string]any{
			"custom-rules[]": {"id": "no-delete", "pattern": "DELETE FROM", "action": "report"},
		},
		Values: map[string][]any{
			"allow[]":                   {"SELECT \\* FROM", "SELECT *"},
			"allowed-patterns[]":        {"SELECT \\* FROM", ".*"},
			"custom-rules[].action":     {"report", "allow"},
			"custom-rules[].id":         {"no-delete"},
			"custom-rules[].message":    {"do not delete"},
			"custom-rules[].pattern":    {"DELETE FROM", "UPDATE"},
			"custom-rules[].patterns[]": {"DELETE FROM"},
			"custom-rules[].when":       {"true"},
			"ignored-functions[]":       {"fmt.Sprintf", `d\.Query`},
		},
	},
	"unused": {
		Upstream: "unused",
		With:     map[string]map[string]any{"post-statements-are-reads": {"field-writes-are-uses": false}},
	},
	"usetesting": {Upstream: "usetesting"},
	"varnamelen": {
		Upstream: "varnamelen",
		Values: map[string][]any{
			"ignore-decls[]":  {"ok bool", "i int", "t *testing.T"},
			"ignore-names[]":  {"fn", "i", "x"},
			"max-distance":    {1, 10},
			"min-name-length": {1, 2, 5},
		},
	},
	"whitespace": {Upstream: "whitespace"},
}
