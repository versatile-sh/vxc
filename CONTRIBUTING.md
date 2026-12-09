# Contributing

## Requirements

[mise](https://mise.jdx.dev) installs the pinned toolchain from `mise.toml`: Go, golangci-lint, the repository's lint tooling and revive. The repository is a Go workspace of five modules (`kit`, `lint`, `bench`, `fmt`, `parser`); `GOPRIVATE=github.com/versatile-sh/*` is set by `mise.toml`, and the generated lint configuration lives in `.config/lint/` (regenerate it with the lint tooling, as the `lint` task in `mise.toml` checks). The Rust probe needs a stable Rust toolchain with `rustfmt` and `clippy`. The README lint needs Node.js. Semgrep runs from `PATH`.

```sh
mise install
lefthook install
```

## The check

```sh
mise run check
```

It builds `vxfmt`, `vxlint` and `vxtest` from the checkout into `.bin` and uses them on the repository itself: `vxfmt` (gofmt -s and goimports, per the `fmt:` section of `vxc.yml`; `mise run fmt` fixes), `vxlint` on every module and `vxtest --all` for the race tests (the full suite, no selection). It also runs `go vet` (with and without the `parity` tag), the generated golangci config drift check, the repository's lint tooling with every analyzer, golangci-lint on each module, the directive-comment gate (no `//nolint` or `//nosemgrep` anywhere in code), the committed fuzz corpus of the doccomment rule, the scanner, the vxfmt pipeline and the parser (no random exploration: `mise run fuzz` does that, outside the gate), the Rust probe's fmt, clippy and build, the README lint and Semgrep on new findings. lefthook runs it before every push.

## Working on one rule

`go test ./typed/native -oracle.rules=X[,Y]` in `lint` runs every rule-parametrized test of that package for those rules only (the oracle on their fixtures, the golden fixes, the settings variants, the asmdecl architectures, the facts, the lever, and the shared call dispatch on their fixtures); `-update -oracle.rules=X` re-records the lines of X only. The IR copy test belongs to no rule and still runs; add `-skip TestTheIRCopyBuildsWhatUpstreamBuildsOnTestData` while iterating. A recording under `testdata/recorded` holds only the lines of the rule that owns its fixture (every line for `config` and the staticcheck settings variants), while the default run still runs every rule on every fixture: a change to another rule shows there only when its native and hosted analyzers disagree, so the merge check, not this loop, says whether a change may reach `main`.

## Fuzzing

`mise run check` runs every fuzz target on its committed corpus only (the seeds and `testdata/fuzz`), so a green check never depends on luck. Random exploration is `mise run fuzz` (`FUZZTIME=<duration>` per target, 60s by default). A crash it finds becomes a corpus file under the target's `testdata/fuzz` in the same pull request as its fix, so the check keeps it from returning. Where the reference formatter (gofmt, gofumpt) itself prints Go that does not parse, `FuzzPipeline` requires vxfmt to print the same bytes, and the case is listed in `fmt/DIVERGENCES.md`.

## Peer versions

[kit/peers/peers.toml](kit/peers/peers.toml) pins every peer: Go, golangci-lint, gofumpt, goimports, gci, golines, revive, staticcheck, forbidigo, gotestsum and vlint, and records the versions golangci-lint embeds (its gci and x/tools are older than the standalone ones, so conformance runs `goimports` and `goimports-embedded` and golines through golangci-lint). `mise.toml` installs the same versions and a test fails when the two files differ. Conformance, the parity tests and `vxbench run` and `compare` fail when an installed peer is not its pin, and every history row records the pins in `peers`. To move a peer, change `peers.toml` and `mise.toml` together and run `mise run conform`.

## Nightly sweep

`vxc-sweep.timer` (a user unit, `mise run sweep:install`) runs `tools/sweep/vxc-sweep.sh` every night at about 03:00 inside `CPUQuota=200%`, `MemoryMax=4G`, `Nice=19`, cores 12-15. Each night takes the next 100 modules of `tools/sweep/manifest.jsonl` (a cursor in `~/.cache/vxc-sweep/cursor` rotates through the whole manifest), runs `vxcorpus run` on them one at a time and deletes the downloads after each, then fuzzes the parser, vxfmt and the vxlint doc-comment rule for 10 minutes each (vxtest has no fuzz target). The report, `results.jsonl` and the fuzz repros go to `~/.cache/vxc-sweep/reports/YYYY-MM-DD/`. Every difference not yet known opens a GitHub issue labelled `sweep`, titled with a fingerprint `[fp:...]`; an open issue with the fingerprint, or the fingerprint in `tools/sweep/known-differences.txt`, silences it. Fix the difference or list it in the tool's `DIVERGENCES.md`, then add the fingerprint to the known file. `mise run sweep:test` tests the script with a stubbed `gh`; `tools/sweep/vxc-sweep.sh --dry-run` shows the slice without running anything.

## Doc claims are tests

A sentence of the docs that says what a vxfmt, vxlint or vxtest flag does is a row of `TestDocClaims` in `fmt/app`, `lint/app` or `test/app`: the row quotes the sentence, the test fails when the doc no longer says it, and then runs the tool and fails when it does something else. Change the sentence and its row together; add a row when you add such a sentence.

### Turbo branches

Every change reaches `main` through a pull request. The lefthook pre-push refuses a push whose remote ref is `refs/heads/main` with "open a PR; direct pushes to main are not allowed", and runs before the check.

A `turbo/*` branch skips `mise run check` on push, but never the conformance gate: before any merge, turbo included, `mise run conform:fast` must pass. The lefthook pre-push for `turbo/*` runs `mise run fmt:check`, `mise run lint:vx`, `mise run conform:fast`, `go build` and `go vet` on every module and, when a pushed commit touches `docs/site/content`, `bun scripts/i18n.ts check` in `docs/site`, and nothing else. A turbo pull request is not merged on a red or skipped `conform:fast`.

The pre-push hooks only run where `lefthook install` was run, and they check the branch, not what `main` becomes. Before any merge, run `mise run merge-check -- <pr>`: it merges the pull request into the current tip of its base in a temporary worktree and runs `mise run lint` there when it touches a Go file, `mise.toml` or `.config/lint` (the gate that let a gosec G115 reach `main`), and runs the docs site gate there (generated pages current, pt-BR complete, tests, types, build, links) when the pull request touches `docs/site` or a source listed in `docs/site/scripts/generate.inputs`. On a change to a Go file of `kit`, `lint`, `bench`, `fmt`, `parser` or `test`, it also runs, on the merge result, golangci-lint with `.config/lint/.golangci.yml` and `--new-from-rev <base>` on each touched module and vlint on the touched packages; a change to `.config/lint`, a `go.mod`, `go.sum` or `go.work`, or a line of `mise.toml` that pins vlint or golangci-lint runs both on every module instead. It always runs `mise run semgrep` with the base as its baseline. Each records `ok` or `FAIL` with its first findings in the report. The merge runs with rerere off, like GitHub, and a git error other than a conflict is shown as git printed it. It always checks that the generated benchmark files are current on the merge result (`node docs/benchmarks/src/verdicts.mjs --check` and the `docs/benchmarks/index.html` report): their counts change with most pull requests. A pull request that changes the site's interface (`docs/site/app`, `src`, `public`, any CSS) also needs `mise run site:verify` on its head: the site is built, served and opened in a real browser with [agent-browser](https://github.com/vercel-labs/agent-browser), at 375 and 1440 pixels wide in light and dark, scrolled to the bottom, every tab clicked, and no console error allowed. Both write their report in the git directory (`merge-check/<head>.json`, `site-verify/<head>/`), never in the tree. `mise run merge-check -- --full <pr>` runs `mise run check:gate` there (the whole `mise run check` except the 10x floor, which `tools/release.sh` still gates on) instead of the affected-package tests and records `"full":true` in the report; the merge gate asks for it on a `train/*` head into `main`. The merge check is stale as soon as the base moves; run it again.

A fix carries the test that fails without it: `tools/fix-has-test.sh` (in `conform:fast`, a warning; `--strict` fails) flags a fix branch or `fix:` commit that adds or changes no test, scenario or check.

## Code rules

- No inline comments. Every exported symbol has a doc comment of at most two lines; nothing else is a comment. The lint run enforces it.
- No wall-clock reads outside `app/`, `cmd/` and tests: take a `kit/port.Clock`.
- No `context.Background` outside `app/` and `cmd/`.
- A test never skips silently. A test that needs an external tool or corpus lives behind a build tag and fails when its input is missing.
- Dependencies point inward: see the layout table in [ARCHITECTURE.md](ARCHITECTURE.md).

## Performance changes

A change that claims a speedup carries its numbers in the pull request, measured as [docs/benchmarks/methodology.md](docs/benchmarks/methodology.md) says: same findings, four cores, warm-up plus five runs, median and minimum.

## Report upkeep

Every change to the engine, performance or design patterns updates the report log, design decisions and optimization tactics in the same pull request.

Every benchmark run that changes a published number appends its rows to [docs/benchmarks/history.jsonl](docs/benchmarks/history.jsonl) with `-history docs/benchmarks/history.jsonl` on `vxbench run` or `vxbench compare`, in the same commit as the new number. Never edit or delete an existing line; the schema is in [docs/benchmarks/README.md](docs/benchmarks/README.md).

## Pull requests

One concern per commit, each commit building. Open the pull request against `main`; it is merged with a merge commit after the check is green.

The merge check (`tools/merge-check.sh`) runs every `go test` with `-timeout 30m`, so a loaded machine gives a slow gate, not a false red at Go's 10-minute default. `tools/merge-check.test.sh` (in `mise run guards:test`) fails when a `go test` line of the script lacks the flag.

## Licences

`mise run licence` (part of `mise run check:gate`, and of the merge check when a `go.mod`, `go.sum`, `go.work`, `NOTICE`, a licence file or `tools/licence-*` changes) keeps the release permissive. `tools/licence-gate.ts` lists, with `go list -deps` on Linux, macOS and Windows, every module linked into `vxc`, `vxc-typed`, `vxlint`, `vxfmt` and `vxtest`, reads each module's `LICENSE`, `COPYING` or `UNLICENSE` text and fails unless it is MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, ISC, Unlicense or 0BSD. A module under another licence (or none) is admitted only by an entry of `tools/licence-exceptions.json` with its module, version, licence and the reason it is acceptable; an entry no linked module needs is refused, so a version bump is reviewed again. The gate also fails when a linked module's `NOTICE` file (Apache-2.0 section 4(d)) is not reproduced in the root `NOTICE`, and when a folder that holds a licence file of copied code is not named in `NOTICE`; a path, a `{a,b}` list or the path of the licence file counts as naming it. The documentation site serves `/third-party-licences.txt`, the licence texts of its production npm packages and fonts, built by `docs/site/scripts/postbuild.ts`. `tools/licence-gate.test.ts` holds the red-first tests: a GPL module, a module without a licence, a copied folder missing from `NOTICE` and an unreproduced `NOTICE` file each fail the gate.

## Releases

Versions follow [Semantic Versioning](https://semver.org). Each release has an entry in [CHANGELOG.md](CHANGELOG.md) and an annotated tag `vX.Y.Z` on `main`. Before 1.0.0, a minor version may change the command line or the rule interface; the changelog says how to migrate.

A release is cut in three steps (`tools/release.sh`):

1. In the release pull request, last, after rebasing: `mise run release -- prepare X.Y.Z` pins every in-repo require to `vX.Y.Z` and writes the go.sum lines the tags will have.
2. On `main` after it merged: `mise run release -- publish X.Y.Z` tags `vX.Y.Z` and `<dir>/vX.Y.Z` for every module of `go.work` and `bench`, checks with `tools/module-tags.sh` that every in-repo module version a go.mod requires has its tag before pushing them, pushes, creates the GitHub release and installs the commands from the tags.
3. After publishing: `mise run module-tags -- --remote origin` passes. Until every required tag is on the remote, `go install github.com/versatile-sh/vxc/lint/cmd/vxlint@<commit>` fails with `unknown revision <dir>/vX.Y.Z`.

A version once pushed to the Go module proxy cannot be reused: the next release takes a version above the newest tag.

## Changelog

A pull request adds one fragment, `changes/<issue>-<topic>.md`, and does not edit [CHANGELOG.md](CHANGELOG.md) or the releases pages:

```markdown
---
section: Added
---

## en

- What changed for a user, in one or two sentences.

## pt-br

- O mesmo texto em português.
```

`section` is `Added`, `Changed`, `Removed` or `Fixed`. `bun scripts/changes.ts check` in `docs/site` (run by `mise run check`) fails when a pull request edits the Unreleased section of CHANGELOG.md or the releases pages. A release runs `bun docs/site/scripts/changes.ts release X.Y.Z YYYY-MM-DD`, which folds the fragments into CHANGELOG.md, translates the releases pages and deletes the fragments.

## Output identity of hosted linters

`lint/app/testdata/identity/<linter>.txtar` holds a module (a `go.mod` and one directory per case, each with a flagged and a clean file) and an `expected` section that `bun tools/hosted-identity.ts [linter...]` generates from the pinned golangci-lint (default settings, `exclusions.generated: disable`, `uniq-by-line: false`, no limits). `TestHostedIdentity` runs vxlint with `-delegate=false` on the same module and compares byte for byte, with no golangci-lint at test time; `TestEveryHostedLinterHasAnIdentityCase` fails when a linter with status `hosted` in `lint/coverage/golangci.json` has no txtar. When a linter becomes hosted (#502, #505, #514), add its txtar, regenerate it with the pinned golangci-lint on `PATH`, and commit. A case with settings is `<linter>.<case>.txtar` with a `-- settings --` section (the YAML under `linters.settings.<linter>`, indented six spaces); when the peer exits with neither 0 nor 1 the generator records it in an `-- exit --` section and the test compares the exit status. A case where vxlint differs from the peer goes in `knownDivergences` with the issue that tracks it, never in a skip.
