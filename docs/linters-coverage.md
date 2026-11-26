# Linter coverage

<!-- Generated from lint/coverage/golangci.json by `go test ./lint/coverage -update`. Do not edit. -->

Every linter and formatter of golangci-lint 2.15.0 and what `vxlint` runs for it. `Uses` counts the configs that enable it among 432 `.golangci.*` files of the 936 non-archived repositories among the 1,000 most-starred Go-language repositories on GitHub (configs at the repository root only, 2026-11-22).

| Status | Meaning |
|---|---|
| native | A vxlint rule reimplements it; findings equal by conformance |
| hosted | Its upstream `go/analysis` code runs unmodified in vxlint's typed engine |
| partial | Some of its checks or options are covered, natively or hosted; the note says which |
| vxfmt | A formatter `vxfmt` reproduces byte for byte |
| missing | Not covered yet |

## Totals

| | native | hosted | partial | vxfmt | missing | all |
|---|---|---|---|---|---|---|
| syntax linters | 6 | 15 | 2 | 0 | 24 | 47 |
| typed linters | 6 | 35 | 0 | 0 | 27 | 68 |
| formatters | 0 | 0 | 0 | 5 | 1 | 6 |

## Table

`Wrap`: how golangci-lint runs it: `A` hands the upstream `*analysis.Analyzer` over as is, `C` wraps a library or analyzers in golangci-lint's own glue (settings, messages, filters; GPL-3.0), `T` is golangci-lint's own in-tree code (GPL-3.0), `F` a formatter. `Load`: what golangci-lint loads for it (`Syntax` or `TypesInfo`). `Facts` and `SSA`: its analyzer exports facts across packages or builds SSA. `Default`: in golangci-lint's `standard` set. `Licence` is the upstream analyzer's, not golangci-lint's: golangci-lint's own glue (`C`, `T`) is GPL-3.0 whatever the upstream's licence, so vxlint hosts the upstream code and writes its own glue from the documented behaviour; a GPL upstream is reimplemented or delegated, never hosted. The totals count the deprecated aliases.

| Linter | Uses | Status | vxlint | Upstream | Version | Licence | Wrap | Load | Facts | SSA | Default | Note |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| govet | 409 | hosted | `typed govet` | `golang.org/x/tools` | v0.52.0 | BSD-3-Clause | C | TypesInfo | yes | yes | yes | all 46 passes; the default set is golangci-lint's; per-analyzer `settings` are read through `typed-options` |
| ineffassign | 398 | hosted | `typed ineffassign` | `github.com/gordonklaus/ineffassign` | v0.2.0 | MIT | A | Syntax |  |  | yes | `check-escaping-errors` read through `typed-options` |
| staticcheck | 393 | hosted | `typed staticcheck` | `honnef.co/go/tools` | v0.8.2 | MIT | C | TypesInfo | yes | yes | yes | SA, S, ST and QF checks; `checks` mapped; settings come from staticcheck.conf, or from linters.settings (also through `vxlint migrate`) when a .golangci.yml is read directly |
| unused | 379 | hosted | `typed unused` | `honnef.co/go/tools` | v0.8.2 | MIT | C | TypesInfo |  |  | yes | golangci-lint settings read through `typed-options` |
| errcheck | 319 | native | `typed errcheck` | `github.com/kisielk/errcheck` | v1.30.0 | MIT | C | TypesInfo |  |  | yes | golangci-lint settings read through `typed-options` |
| misspell | 292 | hosted | `typed misspell` | `github.com/golangci/misspell` | v0.8.0 | MIT | A | Syntax |  |  |  | `mode`, `locale` (an unknown value is ignored), `extra-words` and `ignore-rules` read through `typed-options` |
| unconvert | 260 | hosted | `typed unconvert` | `github.com/golangci/unconvert` | v0.0.0-20250410112200-a129a6e6413e | BSD-3-Clause | A | TypesInfo |  |  |  | `fast-math` and `safe` read through `typed-options` |
| goimports (formatter) | 249 | vxfmt | `vxfmt` | `golang.org/x/tools` | v0.52.0 | BSD-3-Clause | F | Syntax |  |  |  |  |
| gofmt (formatter) | 224 | vxfmt | `vxfmt` | `github.com/golangci/gofmt` | v0.0.0-20260820135601-e84e05053792 | BSD-3-Clause | F | Syntax |  |  |  | with `-s` and `-r` |
| revive | 218 | hosted | `typed revive` | `github.com/mgechev/revive` | v1.17.1 | MIT | C | Syntax |  |  |  | every rule with `rules` (`name`, `arguments`, `disabled`, `exclude`, `severity`), `enable-all-rules`, `enable-default-rules`, `confidence`, `directives`, `error-code`, `max-open-files`, `severity` and `warning-code` read through `typed-options`; findings as `rule: text` |
| bodyclose | 185 | hosted | `typed bodyclose` | `github.com/timakin/bodyclose` | v0.0.0-20260723120731-857993a2939c | MIT | A | TypesInfo |  | yes |  | `check-consumption` read through `typed-options` |
| gocritic | 185 | hosted | `typed gocritic` | `github.com/go-critic/go-critic` | v0.15.0 | MIT | A | TypesInfo |  |  |  | the 34 default checks and `enabled-checks`, `disabled-checks`, `enable-all`, `disable-all`, `enabled-tags`, `disabled-tags` and per-checker `settings` read through `typed-options`; ruleguard `rules` with `${config-path}` and `${base-path}` resolved by `run.relative-path-mode` when a `.golangci.yml` is read directly |
| gosec | 173 | hosted | `typed gosec` | `github.com/securego/gosec/v2` | v2.29.0 | Apache-2.0 | C | TypesInfo | yes | yes |  | `includes`, `excludes`, `severity`, `confidence` (an invalid level warns and falls back to low, as golangci-lint does), `concurrency` (accepted, no effect in-process) and `config` (global and per-rule) read through `typed-options`; AST rules and SSA analyzers |
| nolintlint | 170 | partial | `nolint-unused` | `github.com/golangci/golangci-lint/v2 (in-tree)` | v2.15.0 | GPL-3.0 | T | Syntax |  |  |  | unused directives, plus require-explanation and require-specific, with vxlint's wording for the unused ones (DIVERGENCES.md nolint-unused-text) |
| unparam | 164 | native | `typed unparam` | `mvdan.cc/unparam` | v0.0.0-20260823230713-2fa3d841b0c8 | BSD-3-Clause | A | TypesInfo |  | yes |  | `check-exported` read through `typed-options` |
| whitespace | 164 | hosted | `typed whitespace` | `github.com/ultraware/whitespace` | v0.2.0 | MIT | A | Syntax |  |  |  | `multi-if` and `multi-func` read through `typed-options` |
| gofumpt (formatter) | 153 | vxfmt | `vxfmt` | `mvdan.cc/gofumpt` | v0.12.0 | BSD-3-Clause | F | Syntax |  |  |  |  |
| copyloopvar | 151 | hosted | `typed copyloopvar` | `github.com/karamaru-alpha/copyloopvar` | v1.2.2 | MIT | A | Syntax |  |  |  | `check-alias` read through `typed-options` |
| errorlint | 144 | hosted | `typed errorlint` | `codeberg.org/polyfloyd/go-errorlint` | v1.9.0 | MIT | A | TypesInfo |  |  |  | all six keys read through `typed-options`; the allowed-errors lists are kept per configuration |
| nakedret | 143 | hosted | `typed nakedret` | `github.com/alexkohler/nakedret/v2` | v2.0.6 | MIT | A | Syntax |  |  |  | `max-func-lines` read through `typed-options` |
| asciicheck | 127 | hosted | `typed asciicheck` | `github.com/golangci/asciicheck` | v0.5.0 | MIT | A | Syntax |  |  |  |  |
| durationcheck | 118 | hosted | `typed durationcheck` | `github.com/charithe/durationcheck` | v0.0.11 | Apache-2.0 | A | TypesInfo |  |  |  |  |
| modernize | 115 | hosted | `typed modernize` | `golang.org/x/tools` | v0.52.0 | BSD-3-Clause | C | TypesInfo |  |  |  | `disable` read through `typed-options`; the 26 analyzers of the suite at x/tools v0.53.0 (golangci-lint pins v0.52.0, divergence `modernize-x-tools`), messages prefixed with the analyzer name as golangci-lint does |
| goprintffuncname | 113 | hosted | `typed goprintffuncname` | `github.com/golangci/go-printf-func-name` | v0.1.1 | MIT | A | Syntax |  |  |  |  |
| gci (formatter) | 111 | vxfmt | `vxfmt` | `github.com/daixiang0/gci` | v0.13.7 | BSD-3-Clause | F | Syntax |  |  |  | gci v0.14.0 (golangci-lint embeds v0.13.7) |
| nilerr | 110 | hosted | `typed nilerr` | `github.com/gostaticanalysis/nilerr` | v0.1.2 | MIT | A | TypesInfo |  | yes |  |  |
| depguard | 109 | native | `import-policy` | `github.com/OpenPeeDeeP/depguard/v2` | v2.2.1 | GPL-3.0 | A | Syntax |  |  |  | the policies with list-mode, files, allow, deny, $gostd, ${base-path} and ${config-path}, and run.relative-path-mode; 105 of the 115 cases of its black-box specification are identical, the other 10 are host behaviour documented in lint/rules/importpolicy/SPEC.md |
| usestdlibvars | 109 | hosted | `typed usestdlibvars` | `github.com/sashamelentyev/usestdlibvars` | v1.29.0 | MIT | A | Syntax |  |  |  | every golangci-lint key read through `typed-options` |
| bidichk | 108 | hosted | `typed bidichk` | `github.com/breml/bidichk` | v0.3.4 | MIT | A | Syntax |  |  |  | the nine rune keys read through `typed-options`; as in golangci-lint, the runes set to `true` are checked and with none `true` every rune is |
| wastedassign | 107 | native | `typed wastedassign` | `github.com/sanposhiho/wastedassign/v2` | v2.1.0 | MIT | A | TypesInfo |  | yes |  |  |
| testifylint | 106 | hosted | `typed testifylint` | `github.com/Antonboom/testifylint` | v1.6.4 | MIT | A | TypesInfo |  |  |  | all ten keys read through `typed-options`, each checker group with its own keys |
| makezero | 104 | hosted | `typed makezero` | `github.com/ashanbrown/makezero/v2` | v2.2.1 | Apache-2.0 | A | TypesInfo |  |  |  | `always` read through `typed-options` |
| prealloc | 104 | hosted | `typed prealloc` | `github.com/alexkohler/prealloc` | v1.1.0 | MIT | A | TypesInfo |  |  |  | `simple`, `range-loops` and `for-loops` read through `typed-options`; run through its `pkg.Check` entry point, the module root being a main package |
| usetesting | 102 | hosted | `typed usetesting` | `github.com/ldez/usetesting` | v0.5.0 | Apache-2.0 | A | TypesInfo |  |  |  | all seven keys read through `typed-options`, with golangci-lint's defaults (`os-setenv` on) |
| forbidigo | 99 | hosted | `typed forbidigo, forbid-call` | `github.com/ashanbrown/forbidigo/v2` | v2.3.1 | Apache-2.0 | A | TypesInfo |  |  |  | `forbid` (`pattern`, `pkg`, `msg`), `exclude-godoc-examples` and `analyze-types` read through `typed-options`; a `.golangci.yml` always runs the hosted forbidigo, the native `forbid-call` serves vxc's own config |
| dogsled | 98 | native | `blank-assign` | `github.com/golangci/golangci-lint/v2 (in-tree)` | v2.15.0 | GPL-3.0 | T | Syntax |  |  |  | max-blank-identifiers (a negative value reports every assignment, as golangci-lint's run does); generated files are skipped by the strict marker only, as for every native rule; upstream is GPL-3.0, so reimplemented from a black-box specification, not hosted |
| predeclared | 92 | hosted | `typed predeclared` | `github.com/nishanths/predeclared` | v0.3.0 | BSD-3-Clause | A | TypesInfo |  |  |  | `ignore`, `qualified-name` and `mode` read through `typed-options`; its package-level flags are set under a lock, so two configurations never mix |
| rowserrcheck | 92 | hosted | `typed rowserrcheck` | `github.com/golangci/rowserrcheck` | v0.0.0-20261005233414-e0740d52dee8 | MIT | A | TypesInfo |  | yes |  | `packages` read through `typed-options`; database/sql is always checked |
| asasalint | 90 | hosted | `typed asasalint` | `github.com/alingse/asasalint` | v0.0.11 | MIT | A | TypesInfo |  |  |  | `exclude` and `use-builtin-exclusions` read through `typed-options` |
| goconst | 90 | hosted | `typed goconst` | `github.com/jgautheron/goconst` | v1.11.0 | MIT | A | TypesInfo |  |  |  | all fifteen keys read through `typed-options` (`ignore-strings` deprecated, as in golangci-lint); `exclude-types`, when set, replaces the `Call` exclusion of `ignore-calls`, as in golangci-lint; the path in the duplicate message is relative to the working directory, see DIVERGENCES `hosted-embedded-paths` |
| sqlclosecheck | 89 | hosted | `typed sqlclosecheck` | `github.com/ryanrolds/sqlclosecheck` | v0.6.0 | MIT | A | TypesInfo |  | yes |  |  |
| reassign | 88 | hosted | `typed reassign` | `github.com/curioswitch/go-reassign` | v0.3.0 | MIT | A | TypesInfo |  |  |  | `patterns` read through `typed-options`, joined as golangci-lint does into one anchored pattern |
| tparallel | 88 | hosted | `typed tparallel` | `github.com/moricho/tparallel` | v0.3.2 | MIT | A | TypesInfo |  | yes |  |  |
| exhaustive | 87 | missing |  | `github.com/nishanths/exhaustive` | v0.15.0 | BSD-3-Clause | C | TypesInfo | yes |  |  |  |
| gocheckcompilerdirectives | 85 | hosted | `typed gocheckcompilerdirectives` | `4d63.com/gocheckcompilerdirectives` | v1.4.0 | MIT | A | Syntax |  |  |  |  |
| noctx | 85 | hosted | `typed noctx` | `github.com/sonatard/noctx` | v0.5.1 | MIT | A | TypesInfo | yes | yes |  |  |
| importas | 83 | hosted | `typed importas` | `github.com/julz/importas` | v0.2.0 | Apache-2.0 | A | TypesInfo |  |  |  | `no-unaliased`, `no-extra-aliases` and `alias` (`pkg`, `alias`) read through `typed-options`; its check runs with the configuration per analyzer, as upstream keeps it in package variables |
| mirror | 81 | hosted | `typed mirror` | `github.com/butuzov/mirror` | v1.3.3 | MIT | A | TypesInfo |  |  |  | reports in test files too, as golangci-lint does (`with-tests` on) |
| perfsprint | 81 | hosted | `typed perfsprint` | `github.com/catenacyber/perfsprint` | v0.10.1 | MIT | A | TypesInfo |  |  |  | all twelve keys read through `typed-options`; the `fiximports` diagnostic is off, as golangci-lint 2.15.0 reports none |
| dupl | 79 | hosted | `typed dupl` | `github.com/golangci/dupl` | v0.0.0-20260401084720-c99c5cf5c202 | MIT | A | Syntax |  |  |  | `threshold` read through `typed-options`; the other copy is named relative to the working directory, see DIVERGENCES `hosted-embedded-paths` |
| errname | 78 | hosted | `typed errname` | `github.com/Antonboom/errname` | v1.1.2 | MIT | A | TypesInfo |  |  |  |  |
| gocyclo | 78 | hosted | `typed gocyclo` | `github.com/fzipp/gocyclo` | v0.6.0 | BSD-3-Clause | A | Syntax |  |  |  | `min-complexity` read through `typed-options`; run through `gocyclo.AnalyzeASTFile` with golangci-lint's message |
| nosprintfhostport | 77 | hosted | `typed nosprintfhostport` | `github.com/stbenjam/no-sprintf-host-port` | v0.3.1 | MIT | A | Syntax |  |  |  |  |
| godot | 73 | hosted | `typed godot` | `github.com/tetafro/godot` | v1.5.6 | MIT | A | Syntax |  |  |  | `scope`, `exclude`, `period` and `capital` read through `typed-options`; run through `godot.Run` |
| decorder | 68 | missing |  | `gitlab.com/bosi/decorder` | v0.4.2 | MIT | A | Syntax |  |  |  |  |
| fatcontext | 68 | hosted | `typed fatcontext` | `go.augendre.info/fatcontext` | v0.10.1 | MIT | A | TypesInfo |  |  |  | all three keys read through `typed-options` |
| sloglint | 68 | native | `typed sloglint` | `go-simpler.org/sloglint` | v0.12.0 | MPL-2.0 | A | TypesInfo |  |  |  | clean-room from the black-box spec `lint/rules/slogstyle/SPEC.md`; upstream is MPL-2.0, so reimplemented, not hosted |
| goheader | 67 | native | `file-header` | `github.com/denis-tingaikin/go-header` | v0.5.0 | GPL-3.0 | A | Syntax |  |  |  | template, template-path (read when the configuration is read, written into the generated config as the template), values.const and values.regexp, decoded as golangci-lint decodes strings; the first difference is reported with the same words and position as golangci-lint 2.15.0; no suggested fix, vxlint has no fixer; an invalid regexp, a value cycle or an unreadable template-path is a configuration error where golangci-lint fails while linting; generated files are skipped by the strict marker only, as for every native rule; upstream is GPL-3.0, so reimplemented from a black-box specification, not hosted |
| loggercheck | 66 | missing |  | `github.com/timonwong/loggercheck` | v0.13.0 | MIT | A | TypesInfo |  | yes |  |  |
| nilnesserr | 66 | missing |  | `github.com/alingse/nilnesserr` | v0.2.0 | MIT | A | TypesInfo |  | yes |  |  |
| exptostd | 65 | missing |  | `github.com/ldez/exptostd` | v0.4.5 | Apache-2.0 | A | TypesInfo |  |  |  |  |
| thelper | 65 | hosted | `typed thelper` | `github.com/kulti/thelper` | v0.7.1 | MIT | A | TypesInfo |  |  |  | the `first`, `name` and `begin` checks of `test`, `benchmark`, `tb` and `fuzz` read through `typed-options`; every check off is an error, as in golangci-lint |
| errchkjson | 64 | hosted | `typed errchkjson` | `github.com/breml/errchkjson` | v0.4.1 | MIT | A | TypesInfo |  |  |  | `check-error-free-encoding` and `report-no-exported` read through `typed-options` |
| intrange | 61 | hosted | `typed intrange` | `github.com/ckaznocha/intrange` | v0.3.1 | MIT | A | TypesInfo |  |  |  |  |
| promlinter | 61 | missing |  | `github.com/yeya24/promlinter` | v0.3.0 | Apache-2.0 | A | Syntax |  |  |  |  |
| contextcheck | 60 | hosted | `typed contextcheck` | `github.com/kkHAIKE/contextcheck` | v1.1.6 | Apache-2.0 | A | TypesInfo | yes | yes |  | run with its facts, so a call to another package that drops the context is reported, as golangci-lint does |
| gochecksumtype | 60 | missing |  | `github.com/alecthomas/go-check-sumtype` | v0.5.1-0.20260828200218-ae6904d28606 | MIT | A | TypesInfo | yes |  |  |  |
| gomoddirectives | 59 | missing |  | `github.com/ldez/gomoddirectives` | v0.10.0 | Apache-2.0 | C | Syntax |  |  |  |  |
| spancheck | 59 | missing |  | `github.com/jjti/go-spancheck` | v0.6.5 | MIT | A | TypesInfo | yes |  |  |  |
| dupword | 58 | missing |  | `github.com/Abirdcfly/dupword` | v0.1.8 | MIT | A | Syntax |  |  |  |  |
| testableexamples | 58 | missing |  | `github.com/maratori/testableexamples` | v1.0.1 | MIT | A | Syntax |  |  |  |  |
| ginkgolinter | 57 | missing |  | `github.com/nunnatsa/ginkgolinter` | v0.24.0 | MIT | A | TypesInfo |  |  |  |  |
| grouper | 57 | native | `decl-groups` | `github.com/leonklingele/grouper` | v1.1.2 | GPL-3.0 | A | Syntax |  |  |  | the eight *-require-* settings, read as golangci-lint reads a bool; generated files are skipped by the strict marker only, as for every native rule; a related finding has the peer's text, 'grouper(related information): found here', and sorts after its main finding through port.Finding.IsRelated; upstream is GPL-3.0, so reimplemented from a black-box specification, not hosted |
| gomodguard_v2 | 56 | missing |  | `github.com/ryancurrah/gomodguard/v2` | v2.1.3 | MIT | C | Syntax |  |  |  |  |
| protogetter | 54 | missing |  | `github.com/ghostiam/protogetter` | v1.0.1 | MIT | A | TypesInfo |  |  |  |  |
| gochecknoinits | 50 | native | `no-init` | `github.com/golangci/golangci-lint/v2 (in-tree)` | v2.15.0 | GPL-3.0 | T | Syntax |  |  |  |  |
| iface | 50 | missing |  | `github.com/uudashr/iface` | v1.5.3 | Apache-2.0 | C | TypesInfo |  |  |  |  |
| lll | 49 | native | `max-line-length` | `github.com/golangci/golangci-lint/v2 (in-tree)` | v2.15.0 | GPL-3.0 | T | Syntax |  |  |  | line-length and tab-width; generated files are skipped by the strict marker only, as for every native rule |
| containedctx | 46 | hosted | `typed containedctx` | `github.com/sivchari/containedctx` | v1.0.3 | MIT | A | TypesInfo |  |  |  |  |
| golines (formatter) | 46 | vxfmt | `vxfmt` | `github.com/golangci/golines` | v0.16.0 | MIT | F | Syntax |  |  |  |  |
| recvcheck | 46 | missing |  | `github.com/raeperd/recvcheck` | v0.3.1 | MIT | A | TypesInfo |  |  |  |  |
| zerologlint | 46 | missing |  | `github.com/ykadowak/zerologlint` | v0.1.5 | MIT | A | TypesInfo |  | yes |  |  |
| canonicalheader | 45 | missing |  | `github.com/golangci/canonicalheader` | v0.0.0-20260928145534-e18e5c5a078f | MIT | A | TypesInfo |  |  |  |  |
| musttag | 43 | missing |  | `go-simpler.org/musttag` | v0.14.0 | MPL-2.0 | A | TypesInfo |  |  |  |  |
| nilnil | 42 | hosted | `typed nilnil` | `github.com/Antonboom/nilnil` | v1.1.2 | MIT | A | TypesInfo |  |  |  | `only-two`, `detect-opposite` and `checked-types` read through `typed-options` |
| iotamixing | 41 | missing |  | `github.com/AdminBenni/iota-mixing` | v1.0.0 | MIT | A | Syntax |  |  |  |  |
| forcetypeassert | 40 | missing |  | `github.com/gostaticanalysis/forcetypeassert` | v0.2.0 | MIT | A | TypesInfo |  |  |  |  |
| godoclint | 40 | partial | `doc-comment` | `github.com/godoc-lint/godoc-lint` | v0.11.4 | MIT | A | Syntax | yes |  |  | doc comment form only; the godoclint options are not read; a `.golangci.yml` read directly delegates it to golangci-lint when its options go beyond the native rule |
| tagalign | 39 | missing |  | `github.com/4meepo/tagalign` | v1.4.4 | MIT | A | Syntax |  |  |  |  |
| funlen | 37 | missing |  | `github.com/ultraware/funlen` | v0.2.0 | MIT | A | Syntax |  |  |  |  |
| gosmopolitan | 37 | native | `typed gosmopolitan` | `github.com/xen0n/gosmopolitan` | v1.3.0 | GPL-3.0 | A | TypesInfo |  |  |  | written from the black-box specification (lint/rules/nonlatinliteral/SPEC.md), no upstream code; `allow-time-local`, `escape-hatches` and `watch-for-scripts` read through `typed-options` |
| nestif | 37 | missing |  | `github.com/nakabonne/nestif` | v0.3.1 | BSD-2-Clause | A | Syntax |  |  |  |  |
| interfacebloat | 36 | missing |  | `github.com/sashamelentyev/interfacebloat` | v1.1.0 | MIT | A | Syntax |  |  |  |  |
| swaggo (formatter) | 36 | missing |  | `github.com/golangci/swaggoswag` | v0.0.0-20250504205917-77f2aca3143e | MIT | F | Syntax |  |  |  |  |
| inamedparam | 35 | missing |  | `github.com/macabu/inamedparam` | v0.2.0 | MIT | A | Syntax |  |  |  |  |
| arangolint | 33 | missing |  | `go.augendre.info/arangolint` | v0.4.0 | MIT | A | TypesInfo |  |  |  |  |
| clickhouselint | 33 | missing |  | `github.com/ClickHouse/clickhouse-go-linter` | v1.2.1 | Apache-2.0 | C | TypesInfo |  |  |  |  |
| gocognit | 33 | missing |  | `github.com/uudashr/gocognit` | v1.3.0 | MIT | A | Syntax |  |  |  |  |
| unqueryvet | 31 | missing |  | `github.com/MirrexOne/unqueryvet` | v1.5.4 | MIT | A | Syntax |  |  |  |  |
| embeddedstructfieldcheck | 30 | missing |  | `github.com/manuelarte/embeddedstructfieldcheck` | v0.4.0 | Apache-2.0 | A | Syntax |  |  |  |  |
| gomodguard (deprecated) | 28 | missing |  | `github.com/ryancurrah/gomodguard` | v1.4.1 | MIT | C | Syntax |  |  |  |  |
| cyclop | 25 | missing |  | `github.com/bkielbasa/cyclop` | v1.2.3 | MIT | A | Syntax |  |  |  |  |
| paralleltest | 24 | missing |  | `github.com/kunwardeep/paralleltest` | v1.0.16 | MIT | A | TypesInfo |  |  |  |  |
| mnd | 22 | missing |  | `github.com/tommy-muehle/go-mnd/v2` | v2.5.1 | MIT | A | Syntax |  |  |  |  |
| godox | 21 | missing |  | `github.com/matoous/godox` | v1.1.0 | MIT | A | Syntax |  |  |  |  |
| maintidx | 20 | missing |  | `github.com/yagipy/maintidx` | v1.0.0 | MIT | A | Syntax |  |  |  |  |
| wrapcheck | 20 | missing |  | `github.com/tomarrell/wrapcheck/v2` | v2.13.0 | MIT | A | TypesInfo |  |  |  |  |
| wsl_v5 | 20 | missing |  | `github.com/bombsimon/wsl/v5` | v5.9.0 | MIT | A | TypesInfo |  |  |  |  |
| nonamedreturns | 19 | native | `named-result` | `github.com/firefart/nonamedreturns` | v1.0.8 | GPL-3.0 | A | TypesInfo |  |  |  | report-error-in-defer and allow-unused-named-returns, read as golangci-lint reads a bool; the type in the message is the type expression as written in the source (import alias, grouping and parentheses kept), so no type information is needed; generated files are skipped by the strict marker only, as for every native rule; upstream is GPL-3.0, so reimplemented from a black-box specification, not hosted |
| err113 | 18 | missing |  | `github.com/Djarvur/go-err113` | v0.1.1 | MIT | A | TypesInfo |  |  |  |  |
| tagliatelle | 18 | missing |  | `github.com/ldez/tagliatelle` | v0.8.0 | Apache-2.0 | A | TypesInfo |  |  |  |  |
| gochecknoglobals | 17 | missing |  | `4d63.com/gochecknoglobals` | v0.2.2 | MIT | A | TypesInfo |  |  |  |  |
| testpackage | 16 | missing |  | `github.com/maratori/testpackage` | v1.1.2 | MIT | A | Syntax |  |  |  |  |
| exhaustruct_v5 | 15 | missing |  | `dev.gaijin.team/go/exhaustruct/v5` | v5.2.0 | MIT | A | TypesInfo |  |  |  |  |
| funcorder | 15 | missing |  | `github.com/manuelarte/funcorder` | v0.6.0 | Apache-2.0 | A | Syntax |  |  |  |  |
| nlreturn | 14 | missing |  | `github.com/ssgreg/nlreturn/v2` | v2.2.1 | MIT | A | Syntax |  |  |  |  |
| noinlineerr | 9 | missing |  | `github.com/AlwxSin/noinlineerr` | v1.0.6 | MIT | A | TypesInfo |  |  |  |  |
| exhaustruct (deprecated) | 8 | missing |  | `dev.gaijin.team/go/exhaustruct/v4` | v4.0.0 | MIT | A | TypesInfo |  |  |  |  |
| varnamelen | 5 | missing |  | `github.com/blizzy78/varnamelen` | v0.8.0 | MIT | A | TypesInfo |  |  |  |  |
| ireturn | 4 | missing |  | `github.com/butuzov/ireturn` | v0.4.1 | MIT | A | TypesInfo |  |  |  |  |
| wsl (deprecated) | 1 | missing |  | `github.com/bombsimon/wsl/v4` | v4.7.0 | MIT | A | Syntax |  |  |  |  |
