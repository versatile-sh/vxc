# import-policy

## Why

A project decides which packages its code may import: the standard library and a short list of dependencies, no second logging library, no test framework in production code. A policy states that decision as an allow list, a deny list or both, so a new import that breaks it fails the run instead of waiting for a review to notice.

The rule reports what golangci-lint's `depguard` reports, with the same text: `import 'github.com/x/y' is not allowed from list 'main'`, followed by `: <desc>` when the deciding deny entry has a description. Each entry of `allow` and `deny` is an import path prefix, plain bytes and not path elements (`github.com/pkg/errors` also matches `github.com/pkg/errorsx`), or exact when it ends in `$`, or the variable `$gostd` for the standard library. The import path is the literal as written with the double quotes trimmed, so a raw-string import keeps its backticks and is not the standard library.

Entries are matched the way depguard matches them, which is not "any entry is a prefix": the entries of a list are sorted bytewise and an import is compared with the one entry that sorts just before it. With `allow: [a, a/b]` the import `a/c` is not allowed, although `a` is its prefix, because its neighbour is `a/b`. The specification (`lint/rules/importpolicy/SPEC.md`) pins this with fixtures. `$gostd` is the list of directories under `$GOROOT/src`, read when the first file is checked, matched the same way for an import with no dot in it.

`list-mode` decides how the two lists meet. `original` (the default) refuses an import that a deny entry matches, and one that no allow entry matches when the allow list is not empty. `strict` allows only what an allow entry matches, and the longer entry wins over a deny entry (a tie refuses). `lax` refuses only what a deny entry matches, unless a longer allow entry matches too.

`files` selects the files a policy applies to: `$all` (the default), `$test` (a name ending in `_test.go`), `!` followed by one of those or a glob, and globs. A glob is matched against the absolute path of the file: `*` and `?` stop at a `/`, `**` does not, `[...]` is a class and `{a,b}` two alternatives. A relative glob (`*.go`, `sub/**`) never matches, as in depguard; `**/*.go` matches everything. `${config-path}` is the folder of the configuration file and `${base-path}` depends on `relative-path-mode`.

A configuration with no policy, or only policies that are empty, holds the implicit policy `Main`, which allows only the standard library in every file: every other import, the module's own packages included, is reported.

The rule matches 105 of the 115 cases of its black-box specification byte for byte; the other 10 are host behaviour that is not the rule's and that vxlint shares with every rule (a file that does not parse, the configuration search and `-c`, an import the loader rejects, a config that enables no linter, a version 1 file), each listed in `lint/app/importpolicy_golden_test.go` with its issue. Where depguard panics (an empty `allow` entry, a deny entry with no `pkg`) the configuration is an error.

## Examples

- incorrect: lint/rules/importpolicy/testdata/src/example.com/m/refused.go
- correct: lint/rules/importpolicy/testdata/src/example.com/m/allowed.go

## Options

`policies` maps a policy name to its settings; with an empty map the rule holds the policy `Main`, and without `policies` it does nothing. Read from a `.golangci.yml`, `linters.settings.depguard.rules` and `run.relative-path-mode` give the same options, decoded as golangci-lint decodes them.

```yaml
rules:
  import-policy: error
options:
  import-policy:
    relative-path-mode: gomod
    policies:
      app:
        list-mode: strict
        files: ["!$test", "!**/cmd/**"]
        allow:
          - $gostd
          - github.com/example/app
        deny:
          - {pkg: github.com/example/app/internal/legacy, desc: moved to internal/core}
```
