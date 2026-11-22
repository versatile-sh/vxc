# Configuration

`vxlint` runs with no configuration: every rule is on at `error`, with the shared defaults. A `.vxlint.yml` changes the level of a rule or of a whole category, its options, the level and the options per file, shared settings, and the files that are skipped, and it can extend other files.

## Where the file is

`vxlint [dir]` looks for `.vxlint.yml` in `dir`, then in each parent folder up to and including the module root (the folder of the nearest `go.mod`), and uses the first one it finds. `-config path` uses that file and skips the search. `-no-config` ignores any file. Giving both is an error. A file named `.gvlint.yml` is still read when a folder has no `.vxlint.yml`, with a deprecation warning on stderr.

Add this line at the top of the file for completion and validation in editors that use the YAML language server:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/versatile-sh/vxc/main/docs/vxlint.schema.json
```

## An example

```yaml
extends: [vxc:recommended]

categories:
  restriction: error
  pedantic: off

rules:
  doc-comment: warn
  deny-import: off
  nolint-unused: warn

settings:
  module-prefixes: [github.com/acme]

options:
  forbid-call:
    patterns:
      - match: '^fmt\.Print.*$'
        message: write through an injected writer or logger
      - match: '^os\.Exit$'
        message: return an error to main
    exclude-dirs: [app, cmd, tools]
  clock-seam:
    allow-dirs: [app, cmd, wiring]

overrides:
  - files: ["internal/legacy/**"]
    rules: {doc-comment: off, layout: warn}
  - files: ["**/*_gen.go"]
    rules: {no-init: off}
  - files: ["tools/**"]
    options:
      forbid-call: {exclude-dirs: [tools]}

exclude:
  - vendor/**
  - "*.pb.go"
```

## Keys

| Key | Meaning |
|---|---|
| `extends` | A list of config files, relative to the file that names them, and built-in presets such as `vxc:recommended`; see Extends |
| `categories` | Category to `off`, `warn` or `error`: the level of every rule in it; see Categories |
| `rules` | Rule id to `off`, `warn` or `error`. A rule that is not listed takes the level of its category, else is on at `error`, except `nolint-unused`, which is off |
| `options` | Options of one rule, under the rule id; see below. A list you give replaces the default list, it does not extend it |
| `overrides` | A list of `{files, rules, options}`. The levels and the options of every override whose globs match the file apply in order, and the last one wins; see Overrides |
| `settings` | Shared settings that rules read; see Settings |
| `exclude` | Globs of files that are not linted at all |
| `full-parse` | `true` parses every file in full with `go/parser`, as `-full-parse` does; the default skips function bodies that no rule reads, which is faster but does not report a syntax error inside such a body |

Unknown keys, unknown rule ids, unknown categories, unknown settings, an `extends` entry that is missing or loops, a level other than `off`, `warn` or `error`, an invalid glob, an invalid regular expression and an override without `files` are errors. Each is printed as `path:line: message`, and the run exits 2. `path` is the `-config` value as given, or the absolute path of the file that the search found.

A rule that is `off` at the top level still runs for the files where an override turns it on. A `warn` finding is printed with `warning:` after the position and does not fail the run.

## Categories

Every rule has one category. `categories` sets the level of all the rules in a category at once, and a rule's own entry under `rules` beats its category. The level of a rule for a file is, from lowest to highest precedence: the default (`error`, `off` for `nolint-unused`), its category, its entry under `rules`, then each matching override in order. `categories` is not allowed in an override.

| Rule | Category | Why |
|---|---|---|
| `doc-comment` | `style` | How a comment is written changes no behavior |
| `adr-ref` | `pedantic` | A design-record id in a comment is a house policy that valid code can break |
| `clock-seam` | `suspicious` | A wall-clock read hides an input and makes code hard to test |
| `env-root` | `suspicious` | An environment read outside the composition root hides an input |
| `layout` | `restriction` | It bans folder names and import directions the project chose not to use |
| `no-init` | `restriction` | It bans a language construct, `func init()` |
| `forbid-call` | `restriction` | It bans the calls you list, `fmt.Print*` and `context.Background` by default |
| `deny-import` | `restriction` | It bans the imports you list, mocks and second loggers by default |
| `nolint-unused` | `pedantic` | A stale directive is harmless, so it is off until you ask for it |

The categories are `correctness` (code that is wrong), `suspicious` (code that is probably wrong or hides an input), `style`, `perf`, `restriction` (a construct the project bans) and `pedantic` (strict checks that can flag valid code). No rule is in `correctness` or `perf` yet.

```yaml
categories: {restriction: warn, pedantic: off}
rules: {no-init: error}
```

## Extends

`extends` is a list merged in order, so a later entry wins over an earlier one and the file itself wins over all of them. An entry is a path relative to the file that names it, or a built-in preset. Extended files can extend others.

| Key | How it merges |
|---|---|
| `rules`, `categories` | Key by key: the later level wins |
| `options` | Option by option: a list you give replaces the list it names, the other options stay |
| `overrides` | The lists are joined in order, so the child's overrides are checked last and win |
| `exclude` | The lists are joined |
| `full-parse` | The last file that sets it wins |
| `settings` | Key by key |

Globs of every file are relative to the folder of the config that `vxlint` loaded, not to the folder of the extended file. A missing file, an absolute path, an unknown preset and a cycle are errors reported at the `extends` line, as in `.vxlint.yml:2: extends "./base.yml": file not found`.

`vxc:recommended` turns on the rules that point at a likely problem and leaves the policy rules for you to choose:

```yaml
categories:
  correctness: error
  suspicious: error
  style: warn
  perf: warn
  restriction: off
  pedantic: off
```

That is `clock-seam` and `env-root` at `error` and `doc-comment` at `warn`; `layout`, `no-init`, `forbid-call`, `deny-import`, `adr-ref` and `nolint-unused` are off. With no config at all, every rule except `nolint-unused` is at `error`, as before.

## Overrides

`overrides` give a different level or different options to the files their globs match. `options` has the same shape as the top-level `options` and is merged over it key by key, in order, for each matching override, so a list replaces the list it names and the other options of the rule keep the file's value:

```yaml
options:
  forbid-call: {exclude-dirs: [app, cmd]}
overrides:
  - files: ["tools/**"]
    rules: {forbid-call: warn}
    options:
      forbid-call: {exclude-dirs: [app, cmd, tools]}
```

## Settings

`settings` holds values that rules can read, validated against the schema, so a misspelled key or a wrong type is an error. Settings merge key by key across `extends`.

| Setting | Type | Meaning |
|---|---|---|
| `module-prefixes` | list of strings | Module path prefixes that count as this project's own code. No rule reads it yet |

## Globs

Globs are slash paths relative to the folder of the config file. `*`, `?` and `[...]` work as in `path.Match` inside one folder, and `**` spans any number of folders. A glob with no slash, such as `*.pb.go`, matches the base name at any depth.

## Options

| Rule | Option | Default |
|---|---|---|
| `clock-seam`, `env-root` | `allow-dirs`: top-level folders where the call is allowed, besides main packages, tests and test kits | `[app, cmd]` |
| `layout` | `forbidden-folders`: folder names outside the layout. The import directions between layers are fixed | `domain, ports, application, adapters, adapter, bootstrap, infrastructure, infra, usecase, usecases, pkg, util, utils, common, helpers, shared, lib` |
| `forbid-call` | `patterns`: list of `{match, message}`; `match` is a regular expression tested on the qualified name such as `fmt.Println` | `^fmt\.Print.*$` and `^context\.(Background\|TODO)$` |
| `forbid-call` | `exclude-dirs`, `exclude-files`: folders and file base names where the calls are allowed; tests and generated files always are | `[app, cmd]`, `[main.go]` |
| `deny-import` | `lists`: list of `{name, files, skip-dirs, deny}`; `files` is `tests`, `sources` or `all`; `deny` is a list of `{pkg, message}` where `pkg` is an import path prefix, exact when it ends in `$` | `no-mocks` (tests) and `one-logger` (skips `cmd`) |

The default `deny-import` lists, written as a config:

```yaml
options:
  deny-import:
    lists:
      - name: no-mocks
        files: tests
        deny:
          - {pkg: github.com/golang/mock, message: write a hand fake}
          - {pkg: go.uber.org/mock, message: write a hand fake}
          - {pkg: github.com/stretchr/testify/mock, message: write a hand fake}
      - name: one-logger
        skip-dirs: [cmd]
        deny:
          - {pkg: log$, message: use log/slog}
          - {pkg: go.uber.org/zap, message: use log/slog}
          - {pkg: github.com/sirupsen/logrus, message: use log/slog}
          - {pkg: github.com/rs/zerolog, message: use log/slog}
```

## Migrating

`vxlint migrate [dir]` reads the configuration of other Go linters and prints the `.vxlint.yml` that reproduces what vxlint supports, with a report. It only reads configs: it never edits or deletes them, and it does not touch scripts, CI or source.

```sh
vxlint migrate .                 # dry run: the report and the proposed file
vxlint migrate -write .          # write .vxlint.yml next to the migrated config
vxlint migrate -write -force .   # replace an existing .vxlint.yml
vxlint migrate -format json .    # the same as one JSON object
```

It looks in `dir` and in the module root, and in `.config/lint/` of each, for `.golangci.yml`, `.yaml`, `.toml` or `.json` (golangci-lint v1 and v2, told apart by `version`), `revive.toml` or `.revive.toml`, and `staticcheck.conf`. A golangci config generated by the Versatile shared lint configuration is read as that shared config, with its `lint/golangci.local.yml` overlay. A syntax error or a wrong type is reported as `file:line: message` and exits 2.

| Source | vxlint | Mapping |
|---|---|---|
| `gochecknoinits` | `no-init` | Complete |
| `forbidigo` | `forbid-call` | `forbid` patterns and messages. Partial with `analyze-types` (the package is resolved by import name) or a `pkg` filter; the default patterns also name builtins that are not matched |
| `depguard` | `deny-import` | `deny` entries per rule; `files` of `$test` or `**/*_test.go` becomes `tests`, a negation `sources`, `!**/cmd/**` becomes `skip-dirs`. Partial with an `allow` list or another `files` filter |
| `revive` (`exported`, `package-comments`), `godoclint`, `stylecheck` or `staticcheck` with ST1000, ST1020, ST1021 or ST1022 | `doc-comment` | Partial: vxlint wants at most two lines and bans inline comments |
| `nolintlint` | `nolint-unused` | Partial: only unused `//nolint:rule` of vxlint rules |
| Versatile shared lint config | `doc-comment`, `adr-ref`, `clock-seam`, `env-root`, `layout` | Complete; `errstring` and `noskipenv` have no rule |
| Severities | level `warn` or `error` | `severity.default` and `severity.rules` with `linters` |
| Exclusions | `exclude` and `overrides` | Plain path regular expressions become globs, and an exclusion rule with `path` and `linters` becomes an override that turns the rule `off` |

golangci-lint presets (`linters.presets`) do not map to vxlint categories, which group vxlint's own rules, so migrate keeps reading them as before and writes no `categories`. Every rule that is not migrated is written as `off`, so the file runs only what the old config ran. Anything else is listed as unsupported: other linters, exclusions with `text`, `source` or `path-except`, regular expressions that are not plain paths, and `issues.new*`. Keep running the original tool for those. `//nolint` comments need no change: vxlint reads them with the golangci-lint semantics. Exit codes: 0 done, 1 nothing to migrate, 2 an error, including an existing `.vxlint.yml` without `-force`.

## Precedence

For the level of one rule on one file: default, then its category, then its entry under `rules`, then each matching override in order. `extends` is resolved first, so all of these already hold the merged values.

`-rules a,b` runs exactly the named rules, even when the file turns one off at the top level; the levels, the overrides and the options of the file still apply. A file-level `off` in an override still silences the rule for those files. `nolint-unused` is set only by the file.

## nolint directives

`vxlint` reads `//nolint` comments with the semantics of golangci-lint, with no configuration.

| Form | Effect |
|---|---|
| `x() //nolint` | Silences every rule on that line |
| `x() //nolint:rule1,rule2` | Silences those rules on that line. `all` means every rule |
| `//nolint:rule` on its own line | Silences the declaration, statement or field that starts on the next line, or the next line after the comment block, in full |
| `func f() { //nolint:rule` | On the first line of a declaration, silences the whole declaration |
| `//nolint:rule` before the `package` clause | Silences the rule in the whole file |

A trailing explanation is allowed: `//nolint:forbidigo // reason`. The names are vxlint rule ids, and the golangci-lint linter names are mapped: `gochecknoinits` is `no-init`, `forbidigo` is `forbid-call` and `depguard` is `deny-import`. Names of other linters are ignored. A directive on a statement inside a function silences only that statement, not the declaration.

`doc-comment` already treats `//nolint:rule` as a directive, not as documentation text.

### Unused directives

`rules: {nolint-unused: warn}` reports a `//nolint:rule` that silences nothing for a rule that ran on the file, like `nolintlint`. It is off by default. A bare `//nolint` or `//nolint:all` is never reported, because vxlint cannot see the findings of the other linters it silences.

## Output and exit codes

`-format` selects the output on standard output: `text` (the default, `file:line:col: message`), `json` (an array of `{file, line, col, rule, severity, message}`), `sarif` (SARIF 2.1.0) or `github` (GitHub Actions annotations, `::error file=...,line=...,col=...,title=rule::message`). The totals go to standard error.

| Exit code | Meaning |
|---|---|
| 0 | No finding of severity `error` (warnings may exist) |
| 1 | At least one finding of severity `error`, and no failure |
| 2 | A failure, whatever the findings: see below |

A failure is reported on standard error with the file and line where there is one, and it wins over findings: the findings of the files that did load are still printed.

- A bad flag or argument, an unknown rule, format or schedule, a `-config` and `-no-config` together, or a path that does not exist.
- An invalid configuration: every problem is listed as `path:line: message`, and a `-config` file that is missing or unreadable is named.
- A file that cannot be read (permission denied, a dangling or looping symlink) or parsed: `file:line:col: message`. An unreadable directory fails the run. A malformed `//go:build` line fails its file.
- A `go.mod` without a module directive, a path under a `go.work` that is not inside a module, no Go file under the path, or every Go file excluded by build constraints (see `-tags`).
- A write to standard output that fails, for example a full disk. A reader that closes the pipe ends the process with SIGPIPE, and an interrupt (SIGINT) ends it at once; both leave a non-zero status and print no partial findings.

What does not fail: a syntax error inside a function body on the shallow path (use `-full-parse`), a `//nolint` that names nothing (read as a bare directive), a byte order mark at the start of a file, nested modules, `testdata`, `vendor`, and files that start with `.` or `_` (all skipped). Positions ignore `//line` directives, so a finding always names the real file and line.
