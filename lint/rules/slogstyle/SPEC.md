# slog style (golangci-lint `sloglint`): black-box specification of golangci-lint 2.15.0

The native rule is proposed as `slog-style`, mapped from golangci-lint's `sloglint`; this directory is `lint/rules/slogstyle/` so the rule lands here. Findings read through a golangci config keep the peer's linter name `sloglint`. The native name is a proposal until the owner confirms it.

Issue #509 (task `sloglint-spec`, part of #329). Owner ruling of 2026-11-25: vxc hosts no MPL-2.0 code, and `go-simpler.org/sloglint` is MPL-2.0, so the rule is written clean-room from this file. Everything here was observed by running the `golangci-lint` 2.15.0 binary on fixtures of our own and by reading the public documentation (golangci-lint's `.golangci.reference.yml` for 2.15.0 and the linter's README). The linter's source code was never opened, copied or paraphrased. A reimplementation works from this file and from the fixtures in `testdata/spec/`; where a rule below is an inference from observed behaviour it says so, and the fixtures are the contract.

## Fixtures

`testdata/spec/<NN-case>/` holds one run of golangci-lint each (196 cases). In this file `cNN` names the case directory that starts with `NN-` (for example `c45` is `45-context-all`):

| File | Meaning |
| --- | --- |
| `.golangci.yml` | The configuration (version 2). `sloglint` only, `exclusions.generated: disable` unless the case tests it, `issues.max-issues-per-linter: 0`, `max-same-issues: 0`, `uniq-by-line: false` unless the case tests the defaults |
| `go.mod.txt`, `**/*.go.txt` | The sources, stored with a `.txt` suffix so gofmt, vxfmt and the Go tool leave them alone. Materialised by dropping the suffix (`go.mod.txt` becomes `go.mod`). The module is `example.com/p`, `go 1.24` unless the case tests the language version |
| `NOTE` | One sentence on what the case pins |
| `expected.txt` | Stdout of `golangci-lint run --output.text.path stdout --output.text.print-issued-lines=false --show-stats=false --path-mode=abs ./...`, absolute paths made relative to the case root |
| `expected.json` | Issues of the same run with `--output.json.path stdout`: linter, text, file, line, column, offset (absent when the run fails with exit 3) |
| `expected.stderr` | Stderr when non-empty (warnings, errors; stack traces replaced by `<stack trace omitted>`) |
| `exit` | The exit code: 0 clean, 1 issues, 3 run or configuration error |

`testdata/spec/regen.ts` regenerates every golden from the golangci-lint on PATH (`bun run regen.ts [case-prefix...]`), refuses any version but 2.15.0, gives each run a fresh `GOLANGCI_LINT_CACHE` and retries while another golangci-lint holds the lock; with `VXLINT=<path>` it also prints the "vxc today" comparison. `spec_test.go` is the consistency runner: it checks that each case has its files, that exit codes agree with the goldens, that every `sloglint` line has the documented shape and one of the documented messages, that the reported file, line and column exist in the fixture, that the configured naming case, message style and forbidden key agree with the message, and that `expected.json` and `expected.txt` hold the same number of `sloglint` issues. It does not implement the linter.

## What the linter does

`sloglint` is a type-aware analyser over the packages golangci-lint loads. It looks at every call expression whose callee is a function or method of `log/slog` (or, through `custom-funcs`, a listed function) and checks the call's message argument and its logging arguments against the settings. Without any setting two checks are on: `no-mixed-args` and the discard-handler suggestion. Everything else is opt-in.

A diagnostic is a single position (no range, no fix in text or JSON output, no severity). Text form: `path:line:col: text (sloglint)`.

### Which calls are analysed

Observed in c117, c118, c119, c120, c174:

- Package-level functions of `log/slog`: `Debug`, `Info`, `Warn`, `Error`, their `...Context` forms, `Log`, `LogAttrs`, `With`, `Group` (as a call that takes keys and values), and the methods of `*slog.Logger` with the same names plus `WithGroup`. A logger embedded in another struct is analysed when the method is the promoted `slog.Logger` method. Aliased (`s "log/slog"`) and dot imports are analysed alike, except two checks that read the call's syntax: `no-global` reports a package-level call only when the package is named `slog` at the call (`s.Info` with an alias is not reported), and `context` reports only a selector call (`Info(...)` through a dot import is not reported) (c119, c120).
- Every call is checked wherever it appears: as a statement, after `defer` or `go`, inside a closure, as an argument. `slog.New(h).Info(...)`, `l.With(...).Info(...)` and `slog.Default().Info(...)` are analysed as method calls on the value they return.
- Not analysed: a user-defined type with an `Info` method, an interface with such a method, a method value (`f := l.Info; f(...)`) or function value (`s := slog.Info; s(...)`) called later, `log.Print`, `Handler().Handle`, `Enabled`. `golang.org/x/exp/slog` is only reachable through `custom-funcs` (its module is not available to the fixtures, c115 only shows the import error).
- A method expression (`(*slog.Logger).Info(l, "msg", ...)`) is analysed with the receiver counted as the first argument, so the receiver is checked as the message and the message literal as a key (case c118, line 41). Reproduce, do not fix.
- The attribute constructors `Any`, `Bool`, `Duration`, `Float64`, `Group`, `Int`, `Int64`, `String`, `Time` and `Uint64` (not `GroupAttrs`, added in Go 1.25), and `slog.Attr` literals (`Key:` of a keyed literal, the first element of a positional one, also with the type elided in a slice) have their key checked wherever they appear, including as an argument of a function that is not analysed (cases c100, c105, where `slog.Int("b", 1)` is reported inside a `t.Info` or `Plain` call; c195).
- The module's `go` directive does not stop the analysis of `log/slog` (a `go 1.20` module is analysed, c121); only the discard-handler suggestion depends on it (below).

### Arguments of a call

The "message" is the string parameter after the optional context (`Log` and `LogAttrs` have level before it) and the "arguments" are the variadic tail. The tail is walked left to right:

- an argument whose type is `slog.Attr` (a call to `slog.Int`..., a composite literal, a variable, a function result, an index expression, a parenthesised or dereferenced expression) is an attribute. The one exception is a direct call to `slog.Group`, which is never reported as an attribute (the arguments inside the group are checked as the arguments of that call, with their own mixing, separate-line and key checks);
- an argument of type `string` is a key: the next argument is its value and is skipped, even when the value is an attribute (`"k", slog.Int("x", 1)` is one pair; cases c149);
- any other argument (an `int`, `nil`, a defined string type such as `type K string`, a rune) is neither: it is skipped alone and never reported as key or pair (cases c163, c149 line 28: `1, slog.Int("x", 1)` reports the attribute);
- a trailing key with no value is still a key (`"odd"` is checked as a raw key);
- a spread argument (`args...`) is ignored.

`l.With`, `slog.With`, `slog.Group` and `LogAttrs` take their arguments the same way (no message). `WithGroup` takes only a name and is not checked.

## Settings (`linters.settings.sloglint`)

There is no `discard-handler` setting in 2.15.0 (an unknown key is ignored, case c98). Setting names use hyphens; the underscore spelling is an unknown key and is ignored (c135). Any unknown key is ignored (c134). A `sloglint:` with no value, `null` or `{}` is the defaults (c02, c03).

| Key | Type | Default | Values |
| --- | --- | --- | --- |
| `no-mixed-args` | bool | **true** | report key-value pairs and attributes in one call |
| `kv-only` | bool | false | report attributes (use key-value pairs only) |
| `attr-only` | bool | false | report key-value pairs (use attributes only) |
| `no-global` | string | `""` (off) | `all`, `default` |
| `context` | string | `""` (off) | `all`, `scope` |
| `static-msg` | bool | false | report a message that is not a literal or a constant |
| `msg-style` | string | `""` (off) | `lowercased`, `capitalized` |
| `no-raw-keys` | bool | false | report a key that is not a constant |
| `key-naming-case` | string | `""` (off) | `snake`, `kebab`, `camel`, `pascal` |
| `forbidden-keys` | []string | `[]` | keys that must not be used |
| `allowed-keys` | []string | `[]` | the only keys that may be used (empty list: no check) |
| `args-on-sep-lines` | bool | false | report two or more arguments on one line |
| `custom-funcs` | []{name, msg-pos, args-pos} | `[]` | extra functions to analyse |

### Value decoding (golangci-lint's loose decoding, observed)

Booleans (c04 to c21, c22 to c28, c29 to c32, c51 to c56, c63 to c68, c90 to c94):

| Written | Result |
| --- | --- |
| absent, or `null` | the default (`no-mixed-args` true, the other booleans false) |
| `true`, `false` | as written |
| `""` (empty string) | **false**, even for `no-mixed-args` (c07) |
| integer `1`, `2`, any non-zero number, `0.5` | true |
| integer `0` | false |
| quoted `"1"`, `"t"`, `"T"`, `"TRUE"`, `"true"`, `"True"` | true |
| quoted `"0"`, `"f"`, `"F"`, `"FALSE"`, `"false"`, `"False"` | false |
| `yes`, `no`, any other word | exit 3: `cannot parse 'linters.settings.sloglint.<key>' as bool: strconv.ParseBool: parsing "yes": invalid syntax`, nothing on stdout |
| a list, a map | exit 3: `'linters.settings.sloglint.<key>' expected type 'bool', got unconvertible type '[]interface {}', value: '[true]'` (map: `map[string]interface {}`, `map[a:1]`) |

The `"T"`/`"F"`/`"False"` rows are the ParseBool spellings; only the ones with a case are pinned (cases c11 to c18).

Strings (`no-global`, `context`, `msg-style`, `key-naming-case`):

- absent, `null`, `""`: off (c38, c39, c47, c49, c59, c73, c76).
- an unlisted value, in any letter case (`nope`, `ALL`, `x`, `title`, `LOWERCASED`, `SNAKE`): the linter refuses to run. Exit 3, stdout empty, stderr
  `level=warning msg="[runner] Can't run linter goanalysis_metalinter: sloglint: sloglint: Options.NoGlobalLogger has an invalid value \"nope\""` and
  `level=error msg="Running error: can't run linter goanalysis_metalinter\nsloglint: sloglint: Options.NoGlobalLogger has an invalid value \"nope\""`. The option names printed are `NoGlobalLogger` (`no-global`), `ContextOnly` (`context`), `MessageStyle` (`msg-style`), `KeyNamingCase` (`key-naming-case`) (c40, c48, c60, c74, c61, c75).
- a boolean or a number is weakly converted to its string first: `true` and `1` both arrive as `"1"` and fail as an invalid value (`has an invalid value "1"`, c42, c43, c50).
- a list: exit 3, `'linters.settings.sloglint.no-global' expected type 'string', got unconvertible type '[]interface {}', value: '[all]'` (c44).

Lists (`forbidden-keys`, `allowed-keys`):

- a scalar becomes a one-element list; a quoted string with commas is split on `,` (`"time,level"` is two keys, c80, c81, c87); numbers and booleans in a list become their text (c82); `null`, `[]` and `[""]` forbid or allow nothing (c78, c79, c84, c86);
- a map element is an error: `'linters.settings.sloglint.forbidden-keys[0]' expected type 'string', got unconvertible type 'map[string]interface {}', value: 'map[a:b]'`, exit 3 (c83).
- Keys are compared exactly (case-sensitive): `Time` is not `time` (c77, c85).

`custom-funcs`:

- `name`, `msg-pos`, `args-pos`; a missing integer is 0 (so `msg-pos: 0, args-pos: 0` both point at the first parameter, c102). Integers use the same weak decoding: `"0"`, `0x0` and `1.0` are accepted (c110, c116); a non-number is exit 3 with `cannot parse 'linters.settings.sloglint.custom-funcs[0].msg-pos' as int: strconv.ParseInt: parsing "x": invalid syntax` (c111). `null` and `[]` list nothing (c109, c108). A map instead of a list is read as a one-element list (c113). An unknown key inside an entry is ignored (c112).
- The name is the full path of the function: `example.com/p.Plain`, generic functions included (c107), or `(example.com/p.T).Info` for a method, with the receiver spelled as declared: `(*example.com/p.T).Warn` for a pointer-receiver method. The receiver spelling must match the declaration: `(*...T).Info` does not match a value-receiver `Info` and `(...T).Warn` does not match a pointer-receiver `Warn`; nothing is reported in that case (c173, c174). Once the spelling is right, value and pointer variables both match (`t.Info`, `pt.Info`). An interface method is not matched even with the spelling `(example.com/p.I).Say`. A name without the package path, an empty name, or a function that does not exist matches nothing and is not an error (c114, c106, c105).
- `msg-pos` and `args-pos` count the parameters of the call as written, without the receiver, starting at 0. A negative value means the function has no message or no arguments; a position beyond the call's arguments checks nothing (c101, c104). Swapped positions apply the checks to the wrong arguments (c103). Listing a function twice applies both entries (c175). Naming a `log/slog` function adds nothing visible (c176).
- A custom function is checked with the same settings as the standard ones. With only default settings it gets only `no-mixed-args` (c177).

Combination rules:

- `kv-only: true` with `attr-only: true`: the linter refuses to run, exit 3, stderr `sloglint: Options.KeyValuePairsOnly and Options.AttributesOnly are incompatible` (same two-line shape as the invalid-value errors, c33). Either one with `no-mixed-args` on or off is fine (c34, c35).
- `allowed-keys` and `forbidden-keys` may both be set; a key in both and used is reported by the forbidden check only, a key that is forbidden and not allowed gets both messages (not allowed first) (c88). `allowed-keys` together with `no-raw-keys` reports each raw literal key twice (constant first, then not allowed) (c89).
- `key-naming-case` and `forbidden-keys` on one key give both messages, naming first (c162).

## Checks, messages and positions

All texts are exact. `N` is the position described in the third column; columns count bytes from 1 (a tab is one column, a multi-byte rune is several).

| Setting | Message | Reported at |
| --- | --- | --- |
| `no-mixed-args` | `key-value pairs and attributes should not be mixed` | the first attribute argument of a call that also has a key-value pair; once per call |
| `kv-only` | `attributes should not be used` | the first attribute argument; once per call |
| `attr-only` | `key-value pairs should not be used` | the first key of a pair (the first string argument); once per call |
| `args-on-sep-lines` | `arguments should be put on separate lines` | the first argument that starts on the same line as the argument before it, keys first, then attributes and groups; once per call (cases c165, c195) |
| `no-global: default` | `default logger should not be used` | the start of the call expression (`slog` of `slog.Info(...)`) |
| `no-global: all` | `default logger should not be used`; `global logger should not be used` | as above; for a call on a package-level variable of the same package (`var logger = slog.Default()`, `var other *slog.Logger`), the start of the call |
| `context` | `InfoContext should be used instead` (`DebugContext`, `WarnContext`, `ErrorContext` likewise) | the method or function name (`Info` of `l.Info(`) |
| `static-msg` | `message should be a string literal or a constant` | the message argument |
| `msg-style: lowercased` | `message should be lowercased` | the message argument |
| `msg-style: capitalized` | `message should be capitalized` | the message argument |
| `no-raw-keys` | `the "<key>" key should be a constant` | the key argument |
| `key-naming-case` | `keys should be written in snake_case` (`kebab-case`, `camelCase`, `PascalCase`) | the key argument |
| `forbidden-keys` | `the "<key>" key is forbidden and should not be used` | the key argument |
| `allowed-keys` | `the "<key>" key is not allowed and should not be used` | the key argument |
| discard handler (always on) | `use slog.DiscardHandler instead` | the call of `slog.NewJSONHandler` or `slog.NewTextHandler` |

Order of diagnostics sharing one position (golangci-lint keeps the order the linter produced and never sorts equal positions). For one key: `the "k" key should be a constant` first; then `keys should be written in ...`; `is not allowed` comes before `is forbidden`; `is forbidden` after the naming message (c147, c89, c88, c162). On one attribute: `key-value pairs and attributes should not be mixed`, `attributes should not be used`, `arguments should be put on separate lines`. On one key, `arguments should be put on separate lines` comes before the key messages (c195) and `key-value pairs should not be used` after them (c148). Inferred emission order of one call, which fits every case: default or global logger, context, static message, message style, mixed, attributes, separate lines, the key messages of each key in order, key-value pairs; the keys of a nested attribute constructor or group follow, as that call is reached.

### `no-mixed-args`, `kv-only`, `attr-only`

c01 to c154, c149 to c151, c141 to c143.

- A call mixes when it has at least one pair and at least one attribute. A pair whose value is an attribute (`"k", slog.Int(...)`) is a pair, not an attribute. `slog.Group(...)` calls count as neither.
- `slog.Group("g", "x", 1, slog.Int("y", 2))` is its own call: its mixing is reported at the inner `slog.Int`. `kv-only` inside a group reports the inner attribute; the group itself is never reported. `slog.Group` as an argument of `l.Info(...)` does not make the outer call mixed.
- `kv-only` and `attr-only` report once per call. With `attr-only` a call such as `l.Info("m", slog.Int(...), "a", 1)` gets the mixed message at the attribute (when `no-mixed-args` is on) and the pair message at `"a"`.
- An attribute held in a variable (`var g = slog.Group(...)`, then `l.Info("m", g)`) is an attribute and is reported by `kv-only`; only a direct `slog.Group(...)` call is exempt.
- `l.With(slog.Int(...))`, `slog.With`, `LogAttrs` and `Log` are checked like `Info`.

### `no-global`

c36, c37, c180, c181, c146.

- `default` reports every call of a package-level function of `log/slog` that logs or derives (`Info`, `Warn`, `Debug`, `Error`, `Log`, `LogAttrs`, `With`) at the start of the call. `slog.Default().Info(...)`, `slog.Default().With(...)`, `d := slog.Default(); d.Info(...)`, `slog.SetDefault(l)` and `slog.Group(...)` are not reported.
- `all` adds the use of a package-level variable of `*slog.Logger` type declared in the same package, wherever it was initialised (`logger.Info`, `other.Info`: `global logger should not be used`). Not reported: a variable of another package (`pkg.L.Info`), a struct field, a function result (`pkg.F().Info`), a local variable (also one that shadows a package variable).

### `context`

c45, c46, c144, c145, c179.

- `all` reports every call of `Debug`, `Info`, `Warn`, `Error` (package function or method, any receiver expression), even when `ctx` is in scope. `Log`, `LogAttrs`, `With` and the `...Context` forms are never reported.
- `scope` reports the same calls only when a `context.Context` is in scope: a parameter of the enclosing function or of an enclosing function literal, whatever its name (`_` included); an unnamed parameter (`func(context.Context)`) does not count (c196). A `*http.Request` parameter counts too. Not in scope: a local variable, a named result, a struct field, a pointer to a context, a slice or function of contexts, `*testing.T`. A parameter declared through a type alias (`type A = context.Context`), a defined type (`type D context.Context`), an interface embedding the context or a struct embedding it is not recognised (inference: the parameter type must be exactly `context.Context` or `*http.Request`, aliases not followed). A closure parameter covers only that closure.

### `static-msg`

c51, c157. Reported: a variable, `"a" + v`, `fmt.Sprintf(...)`, `fmt.Sprint(...)`, `err.Error()`, `strings.ToUpper(...)`, `string([]byte(...))`, and the same arguments to `slog.Info`. Not reported: an interpreted or raw literal, the empty string, a constant, a concatenation of constants (`"a" + "b"`, `c + "x"`).

### `msg-style`

c57, c58, c155, c156, c188, c189, c182, c183, c157.

Only a string literal (interpreted or raw) as the message argument is checked. A constant, a constant expression (`"A" + "b"`), a parenthesised literal and a call (`fmt.Sprintf("Dyn")`) are skipped. Leading white space is skipped (`" leading space"` is reported by `capitalized`, c58). The decision then uses the first two runes `r0`, `r1` of what is left (inference that fits all of 286 message probes):

- a message of fewer than two runes is never reported;
- `lowercased`: reported when `r0` is a letter that is not lowercase (uppercase, titlecase such as `ǅ`, or caseless such as `日`) and `r1` is neither uppercase nor punctuation (Unicode category P: `_ - . : ' , ; ! ? ( ) [ ] @ # % & * / \ "` and typographic dashes and quotes). Symbols (`$ + = < > ^ | ~` and the backtick), blanks, digits, other letters and emoji after `r0` do report;
- `capitalized`: reported when `r0` is a letter that is not uppercase (lowercase, titlecase, caseless) and `r1` is not uppercase; punctuation after `r0` does report (`a_x`, `a-x`);
- a first rune that is not a letter (digit, space, punctuation, quote, emoji) never reports;
- so acronyms (`HTTP request`, `ID is`, `OK`) pass `lowercased`, and a camel-case start (`aB`, `éA`) passes `capitalized`.

Observed outcomes (L reported by `lowercased`, C by `capitalized`, none by neither):

`A` none; `a` none; `I` none; `A b` L; `a b` C; `AB` none; `Ab` L; `aB` none; `AB c` none; `ABc` none; `A1` L; `A_b` none; `A-b` none; `A.b` none; `A b C` L; `Ab C` L; `AbC` L; `Ab_C` L; `HTTP` none; `Http` L; `http` C; `HTTPs` none; `URL parse` none; `Url parse` L; `É` none; `Éa` L; `ÉA` none; `é` none; `éA` none; `Ǆ` none; `ǅa` LC; `ǆ` none; `ß` none; `İstanbul` L; `ΑΒ` none; `Αβ` L; `αβ` C; `Ж` none; `жж` C; `日` none; `日a` LC; `ا` none; `1` none; `1a` none; `1A` none; `-a` none; `-A` none; ` A` none; ` a` none; `\tA` none; `\nA` none; `(A)` none; `(a)` none; `\"A\"` none; `A\nb` L; `😀 a` none; `` `Ab` `` none; `%s a` none; `%s A` none; `A%s` none; `Ab%s` L; `aB%s` none; `Z` none; `ZZ z` none; `Zz` L; `I'm` none; `I'M` none; `U.S. app` none; `OK` none; `Ok` L; `OKs` none; `A:b` none; `AB:c` none

`aBc` none; `abC` C; `aBC` none; `a1` C; `a1B` C; `ab` C; `aé` C; `ay` C; `aÉ` none; `Aé` L; `AÉ` none; `A1b` L; `AB1` none; `Ab1` L; `ǅ` none; `ǅǅ` LC; `ǅA` none; `日A` none; `日日` LC; `日_` C; `日1` LC; `éé` C; `éÉ` none; `Éé` L; `ÉÉ` none; `Ab Cd` L; `AB Cd` none; `Ab cd` L; `ab Cd` C; `aB cd` none

The punctuation sweep of cases c182 and c183 (`A<p>x`, `A<p>X`, `a<p>x`, `a<p>X` for 31 characters `<p>`) is what fixes the P/S boundary: `A` + any of `_ - . : ' , ; ! ? ( ) [ ] @ # % & * / \ " — “ ¿` is not reported by `lowercased`, `A` + any of `$ + = < > ^ | ~` the backtick, space, tab, no-break space, `€ ² ٣` and an emoji is; `a` + any `<p>` is reported by `capitalized`.

### `no-raw-keys`

c63, c163, c149.

A key is an argument of type `string` in key position, the name of `slog.Group`, and the first argument of an attribute constructor (`slog.Int("k", 1)`, `Any`, `String`, `Bool`, `Duration`, `Time`...), and `Key:` of an `slog.Attr{...}` literal. It is reported unless it is a reference to a declared constant (an identifier or a qualified constant). A literal key (interpreted or raw) is reported with its value in the text; every other non-constant form is reported with an **empty** key text, at the start of the expression except for a selector (`a.Key`), reported at the selected name (c195): a variable (`the "" key should be a constant`), a conversion (`string(ok)`), a concatenation even of constants (`"a"+"b"`, `kc+"x"`), a parenthesised literal. An argument of type `int`, `rune`, `bool`, `nil`, a defined string type (`type K string`), a variable of such a type is not a key and is not reported.

### `key-naming-case`

c69 to c72, c158 to c161, c184 to c187, c141.

Applies to the same keys as `no-raw-keys` (literal and constant keys alike; non-constant keys are not seen, so a variable key is never reported by naming). A constant key is seen only when its declaration is in the same file as the call and the first value of its declaration spec is a string literal: `const k = "x"` anywhere in the file (also after the use, also inside the function) is seen; a constant of another file or package, `const k = "a" + "b"`, `const k = other`, `const k = ("x")` are not, and in `const a, b = "x", "y"` both names read `"x"` (c190). The same holds for `forbidden-keys` and `allowed-keys`. A key is reported when it is not already in the requested case. The tables below are the contract: for each key the letters say which settings report it (S snake, K kebab, C camel, P pascal; `-` none). Observations behind them: the empty key and a key with a leading digit or only digits (`1a`, `123`) are never reported; an all-uppercase word (`UPPER`, `ID`) is reported by all four; a leading `_` or `-`, doubled separators, spaces, dots and `:` or `/` are reported by every case except pascal for the last two; a trailing separator is accepted only by its own case (`a_` by snake, `a-` by kebab); `userID` and `UserID` are accepted by no case, `userId` by camel only, `UserId` by pascal only; digits never split a word from a letter (`a1`, `abc1def`, `k8s` are accepted by snake, kebab and camel, `A1` by pascal), but a digit followed by a symbol that is not a separator ends a word (`a1!b` is the words `a1` and `!b`; c191 to c194); other symbols (`!`, `#`, `:`, `/`, `$`, `(`) are part of a word and never split one; a single lowercase word is accepted by snake, kebab and camel and a single capitalised word by pascal only.

`snake_case` KCP; `kebab-case` SCP; `camelCase` SKP; `PascalCase` SKC; `lower` P; `UPPER` SKCP; `userID` SKCP; `UserID` SKCP; `user_id` KCP; `user_ID` SKCP; `USER_ID` SKCP; `user-ID` SKCP; `a1` P; `a_1` KCP; `1a` -; `_leading` SKCP; `trailing_` KCP; `double__under` SKCP; `double--dash` SKCP; `-leading` SKCP; `user.id` SKCP; `user id` SKCP; `` -; `Ab` SKC; `aB` SKP; `a` P; `A` SKC; `été` P; `日本` -; `HTTPServer` SKCP; `httpServer` SKP; `http_Server` SKCP; `Http_server` SKCP; `snake_Case` SKCP

`id` P; `ID` SKCP; `Id` SKC; `userId` SKP; `UserId` SKC; `user_Id` SKCP; `XMLHttpRequest` SKCP; `xmlHTTPRequest` SKCP; `myURL` SKCP; `URLPath` SKCP; `urlPath` SKP; `aBC` SKCP; `ABc` SKC; `a1b` P; `a1B` SKP; `A1` SKC; `http2Server` SKP; `http2_server` KCP; `oauth2` P; `a-b-c` SCP; `a_b_c` KCP; `aBC_d` SKCP; `a_b-c` SKCP; `123` -; `a__b` SKCP; `Z` SKC; `z` P; `ÉA` SKCP; `éa` P; `Éa` SKC; `αβ` P; `Αβ` SKC; `a:b` P; `a/b` P; ` a` SKCP; `a ` SKCP; `a\tb` SKCP; `_` SKCP; `-` SKCP; `__a` SKCP; `ABC_DEF` SKCP; `ABC-DEF` SKCP; `AbcDef` SKC; `abcDef` SKP; `abc_def` KCP; `abc-def` SCP; `Abc_Def` SKCP; `Abc-Def` SKCP; `aA` SKP; `AA` SKCP; `aAa` SKP

`user2id` P; `user2Id` SKP; `User2` SKC; `userID2` SKCP; `IDs` SKC; `userIDs` SKP; `jsonAPI` SKCP; `json_api` KCP; `API` SKCP; `Api` SKC; `apiKey` SKP; `API_KEY` SKCP; `a_b_C` SKCP; `A_B` SKCP; `A-B` SKCP; `a-B` SKCP; `a-b_c` SKCP; `x1_y2` KCP; `x1Y2` SKP; `v2` P; `V2` SKC; `v_2` KCP; `v-2` SCP; `oAuth` SKP; `OAuth` SKC; `iOS` SKCP; `IOS` SKCP; `ios` P; `eBPF` SKCP; `dnsTTL` SKCP; `_a_` SKCP; `a_` KCP; `a-` SCP; `-a-` SKCP; `Abc1Def` SKC; `abc1def` P; `abc_1def` KCP; `1abc` -; `a.b` SKCP; `id_` KCP; `ID_` SKCP; `_id` SKCP; `user_id_` KCP; `UserIDs` SKC; `HTTPSServer` SKCP; `https_server` KCP; `getHTTPResponseCode` SKCP; `get_http_response_code` KCP; `k8s` P; `k8sNode` SKP; `K8s` SKC; `x` P; `X` SKC; `xY` SKP; `Xy` SKC; `xy` P

`!1` -; `a!1` P; `a1!b` SKP; `1!` SK; `a1#B` SKCP; `A1!` SKC; `!1a` -; `a!1b` P; `1a!` -; `a1!!` SKP; `1!!a` SK; `a1!_b` SKCP; `A1!b` SKC; `a1.b!` SKCP; `9!` SK; `é1!` SKP; `a1$` SKP; `a1$b` SKP; `a1é` P; `a1(b)` SKP; `!BADKEY` SKCP; `!badkey` -; `!a` -; `a!b` P; `a!B` SKCP; `A!b` SKC; `!` -; `#x` -; `x#` P; `a#B` SKCP; `!Ab` SKCP; `!aB` SK; `(a)` -; `a(b)` P; `aB!` SKP; `Ab!` SKC; `a$b` P; `a+b` P; `a+B` SKCP; `@a` -; `a@b` P; `%a` -; `a%B` SKCP; `a,b` P; `a;b` P; `a'b` P; `a\"b` P; `[a]` -; `a[B]` SKCP; `a=b` P; `a=B` SKCP; `!_a` KCP; `a!_b` KCP; `é!` P; `!é` -; `a:B` SKCP; `a/B` SKCP; `A:b` SKC; `a1!` SKP; `1!a` SK

### `forbidden-keys` and `allowed-keys`

c77, c85, c163, c164.

Applied to the same keys, including the key of `slog.Int("time", 1)`, `slog.Group("time", ...)`, `slog.Any("msg", ...)`, the first key of `l.With("source", 1)` and `Key:` of an `slog.Attr{}` literal. A constant key is compared by its value (`const t = "time"`, `l.Info("m", t, 1)` is forbidden `"time"`). A non-constant key is skipped. `allowed-keys` reports every key not in the list. Case-sensitive.

### `args-on-sep-lines`

c90, c165. The message argument is not an argument here: `l.Info("m", "a", 1)` on one line is fine. Every pair counts as one argument starting at its key; an attribute counts as one argument; a key whose value is on the next line is still on the key's line. The first argument whose starting line equals the starting line of the argument before it is reported, once per call (`"a", 1, "b", 2, "c", 3` on one line reports `"b"` only). An odd trailing key is an argument. `slog.Group(...)` is both an argument of the outer call and a call of its own with its own report. A call spread over lines with one argument per line, or with `"m", "a", 1,` on the first line and the rest below, is clean; two arguments starting on the line of `"m"` is not.

### Discard handler (always on)

c95, c166 to c168, c96, c171, c172.

`slog.NewJSONHandler(io.Discard, <anything>)` and `slog.NewTextHandler(io.Discard, <anything>)` are reported at the call, whatever the options (`nil`, `&slog.HandlerOptions{}`, `&slog.HandlerOptions{Level: ...}`), inside `slog.New(...)` or not, through an aliased `log/slog` or `io`. Not reported: another writer, a variable holding `io.Discard`, `io.MultiWriter(io.Discard)`, `(io.Discard)`. The check only runs when the module's `go` directive is 1.24 or later (`go 1.24`, `go 1.24.0`, `go 1.25`); with `go 1.23`, `go 1.20`, with a `toolchain go1.24.0` line, with a `//go:build go1.24` file in a go 1.23 module, or with no `go` line at all, nothing is reported even though the toolchain is newer. A package with no module at all (the standard library, run from `GOROOT/src`) is checked: golangci-lint reports `log/slog/handler_test.go:703:7` there.

## Which diagnostics survive (shared golangci-lint behaviour, listed for end-to-end parity)

- `exclusions.generated`: `disable` lints everything; `lax` and `strict` skip a file with a `// Code generated by tool. DO NOT EDIT.` header (c123, c124, c125).
- `//nolint`, `//nolint:sloglint`, `//nolint:all` silence the line they trail; an own-line directive silences the next statement or, above a `func`, the function; a directive for another linter silences nothing; a trailing directive on the first line of a multi-line call does not silence a key on the next line, and one on the last line does not silence the message on the first (c126).
- `run.tests: false` skips `_test.go` files, in-package and external; by default they are linted (c127, c128). Build constraints and `_windows.go` suffixes exclude files for the active tags and GOOS (c129).
- `testdata`, `_x` and `.d` directories are not loaded; a `vendor` directory without `modules.txt` is an ordinary package and is linted (c137).
- `//line` directives remap the position: `other.go:100:` without a column for `//line other.go:100`, `other.go:200:10` for `//line other.go:200:7` plus the column offset (text printed `path:line:` with no column when the column is 0); golangci-lint warns on stderr when it cannot read the mapped file (c138).
- Default issue limits (`max-same-issues: 3`, `uniq-by-line: true`) cut repeated texts and keep the first diagnostic of each line (c139, c140).
- `sloglint` not enabled: nothing runs and the exit is 0 (case c133, `govet` enabled instead).

### Failure modes

- A syntax error anywhere prints only the syntax errors (`... (typecheck)`), no `sloglint` diagnostic even for healthy packages (c130). A type error or an unresolved import anywhere does the same, **including in other packages** (c131, c132, c178, c115). Exit 1.
- A configuration decoding error, an invalid enum value, `kv-only` with `attr-only`, a non-integer `msg-pos`: exit 3, empty stdout, message on stderr as quoted above.

### Ordering

Diagnostics sort by file path compared bytewise as a whole string, then line, then column; equal positions keep the order of the table above: `a-b.go`, `a.go`, `a_b.go`, `b.go`, `c.go`, `sub/a.go`, `sub/z.go`, `é.go` (c136). golangci-lint does not reorder equal positions.

## Behaviour table

| Input | Output |
| --- | --- |
| `l.Info("m", "a", 1, slog.Int("b", 2))`, defaults | `a.go:L:22: key-value pairs and attributes should not be mixed (sloglint)` at `slog.Int` |
| `slog.Info("m")`, `no-global: all` | `default logger should not be used` at col 2, and `context: all` adds `InfoContext should be used instead` at `Info` |
| `l.Info("Msg")`, `msg-style: lowercased` | `message should be lowercased` |
| `l.Info("m", "a-b", 1)`, `no-raw-keys` + `key-naming-case: snake` | `the "a-b" key should be a constant` then `keys should be written in snake_case`, same position |
| `l.Info("m", k, 1)` with `var k = "x"`, `no-raw-keys` | `the "" key should be a constant` |
| `slog.New(slog.NewJSONHandler(io.Discard, nil))`, `go 1.24` | `use slog.DiscardHandler instead` at the handler call |
| same, `go 1.23` | nothing |
| `no-mixed-args: ""` | the check is off |
| `no-mixed-args: yes` | exit 3, ParseBool error |
| `kv-only: true` and `attr-only: true` | exit 3, `are incompatible` |
| `msg-style: title` | exit 3, `has an invalid value "title"` |
| type error in any package | typecheck output only |

Every row is pinned by a numbered case.

## Coverage

Settings: every key of 2.15.0, each with its default and omitted/`null`/empty/wrong-type forms (`no-mixed-args`: 18 spellings, c04 to c21; each other boolean four to six; the four enums with each value, an unknown value, other case, `null`, `""`, a boolean, a list; both lists with a list, a scalar, a comma string, numbers, `null`, empty, a map; `custom-funcs` with methods, plain, generic, negative, out-of-range, duplicate, empty, wrong type, quoted and hex integers, unknown key). Behaviour: call shapes and non-shapes, aliased and dot imports, attribute forms, groups, positions on multi-line calls, mixing positions, global and context scope forms, static messages, 286 message-style probes, 141 key shapes under each of the four naming cases, key kinds, separate lines, discard handler by Go version, generated files, `//nolint`, tests, build tags, directories, ordering, `//line`, default limits, syntax/type/import errors.

## vxc today

The native analyzer is `typed sloglint` (this package; settings in `options/`), registered under the golangci-lint name so findings keep `sloglint`. It reproduces both quirks listed under the owner decisions (parity first): the method-expression receiver read as the message and the alias-blind `context: scope`.

- `golden_test.go` `TestGoldens` runs the analyzer through `go/analysis/checker` on every case and renders golangci-lint's text: 182 of 196 cases are byte-identical, stdout and exit code, and the error text of every exit-3 case is the peer's. The other 14 are runner behaviour the analyzer does not own (generated files, `//nolint`, `run.tests`, typecheck errors, linter selection, issue limits, `//line` rendering, the unstable sort of c136); each is listed with its reason.
- `TestGoldensThroughVxlint` runs `vxlint -delegate=false` on the case's `.golangci.yml` and renders its JSON findings: 172 of 196 match. The 24 listed divergences are shared vxlint behaviour, each with an issue: 1 case where golangci-lint's own sort is unstable across the files of one package (136, #518), 22 configuration errors run with default settings instead of exit 3 (#519), 1 package that does not load (#334). Findings of one analyzer at one position keep its emission order, and the two `exclusions.generated` cases match as well. Byte-identical stderr is not claimed for any exit-3 case through vxlint.
- On GOROOT/src, prometheus and kubernetes, with the default settings and four mixes that turn every check on (each naming case and message style), vxlint and golangci-lint 2.15.0 print the same findings as sets (`uniq-by-line: false`); exact order differs only at shared positions (#518).

## Open questions

- The exact algorithm of the key-naming conversion: the tables above are observations over 141 keys; words, acronyms and digit handling beyond them are not established.
- Whether the first-two-rune message-style rule holds beyond the probes (combining marks, surrogate-like sequences, a leading BOM or zero-width character were not run).
- How the receiver is matched for `custom-funcs` on generic receiver types, embedded types and type aliases.
- Whether `//go:build` and the toolchain's own version change the discard-handler gate in other combinations (workspaces, `go.work` with `use`) was not run.
- Autofix (`golangci-lint run --fix`) exists in the peer for the message style, the key naming case and `context` (the README says "partial"); fixes were not exercised and no fix appears in text or JSON output.
- The standalone `sloglint` binary was not run: only the golangci-lint integration is specified.
- Windows paths and CRLF-on-disk checkouts were not run (Linux only).

## Decisions for the owner

- Whether the native rule keeps the peer's two reproduced quirks: a method expression counting its receiver as the message argument, and the alias-blind `context: scope` detection. Both are listed so parity is a conscious choice.
- Whether exit 3 (run error) should replace vxlint's exit 2 for native `sloglint` configuration errors, and whether native should accept the loose decoding (`""` as false, `"T"`) of the peer or reject it.
- Whether the native name is `slog-style`.
