# Changelog

All notable changes are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions follow [Semantic Versioning](https://semver.org).

## [Unreleased]

## [0.6.1] - 2026-12-21

### Fixed

- vxlint no longer compiles every package that has a `//go:embed` directive, with its dependencies, on a run without a cache, as v0.6.0 did. The patterns are checked by listing the packages, so a pattern that matches no file is still reported. On `github/github-mcp-server` with empty caches the run starts no compiler process; v0.6.0 started 366. Fixes #837.

## [0.6.0] - 2026-12-21

### Fixed

- `vxtest -coverpkg=./...` now covers the packages go test covers that the pattern's directory walk skips, such as a package under `testdata/` that a test imports; their blocks were missing from the profile in the native and scheduled builds.
- `vxlint` keeps the severity gosec gives each finding (`low`, `medium`, `high`) when no `severity.rules` entry or `severity.default` sets one, or when it is `@linter`, in JSON and every printer, as golangci-lint 2.15.0 does (#655).

- vxtest builds and tests as many packages at once as `go test` does: `GOMAXPROCS`, which follows the CPU limit of a container, instead of every processor of the machine. In a container with 2 CPUs on a 64-core host it started up to 64 builds or tests at once. `-p`, `GOFLAGS=-p`, `-cpus`, `-cpuset` and `-procs` decide as before. Part of #198.

- Builds of vxc, vxfmt, vxlint and vxtest from main now resolve compatible dependencies with `GOWORK=off`.

- The GitHub Action no longer stops in its cache step when the workspace holds no `go.sum` and no lint config, as in a job that checks the module out outside the workspace; v0.5.0 and v0.5.1 failed there with "VXC_CONFIG_HASH: parameter null or not set".

- On Windows, vxtest stores the result of a passing package that reads a file, so a second machine replays it from the remote cache. The cache no longer asks Windows for the link target of a regular file, which it answers with an error. Fixes #678.

- vxtest keeps the test binaries within the cache limit. A run stores at most the limit, a binary past it is removed right after its test while its inert mark stays, and a trim may remove the newest binary of a package once it has been idle for an hour. On Kubernetes, 25 GB stayed on disk against a limit of 4 GB. Fixes #724.

- The link batches of a run share one limit of links at once, one per core. The limit applied per batch and three batches run together, so up to 41 links ran on 16 cores. Fixes #724.

- vxtest no longer reports a data race on the shared limit of links of a run, which the race detector showed when vxtest ran inside another program. Fixes #745.

- The documentation site keeps `https` and its own host in every redirect, lists the playground in its sitemap, and names the HTML page as the canonical address of each Markdown copy.

- Docs pages open again when you follow a link, and keep their sidebar, breadcrumb and previous and next links.

- With ireturn and nolintlint both enabled, vxlint no longer reports a `//nolint:ireturn` directive as unused when it keeps ireturn quiet on a function. Like golangci-lint, ireturn now leaves its directive to the nolint processor. Fixes #817.

- `vxtest -cpus N` no longer sets `GOMAXPROCS` inside the test binaries; only `-threads` does, as `go test`, which never caps it. The cap reached the `go build` or `go test` a test starts, so a test that builds ran with one build action and one compiler thread: on a cold cache, cobra took about 18 s against about 9 s for `go test`. `-cpus` still limits how many test binaries run at once.

- vxlint now rejects invalid depguard file globs and treats `^` as a literal in character classes. Selecting `declare` in predeclared keeps shadow checks enabled.

- `vxc lint -fix`, `vxc fix`, and formatter fixes (`fmt/app.FormatFix` / `FormatFixFiles`) now reject symlinks on the write path (`kit/atomicfile.ErrSymlink`, using `os.Lstat` and `O_NOFOLLOW` on Unix) and verify each file's SHA-256 baseline before writing in place with gofmt-style backup-and-restore.

- vxtest no longer holds back the result of a test whose binary was built before another test made and removed a file in a source folder of its dependencies. The folder is looked at when the binary is ready, not at the end of the run, so a file that came and went before then still keeps the result from the cache, and one that came and went after cannot have been compiled into it. On a fresh checkout such a package ran again once on the next run. Fixes #732.

- `vxtest -vet-engine auto` uses the `vxlint` it finds only when it is the same version as vxtest. A `vxlint` of another version with the same vet protocol was used silently and could report different vet findings than `go test`; now vxtest prints one line and runs the go vet engine. An explicit `-vet-engine vxlint` is unchanged. Fixes #730.

- `vxaudit -prune` calls a smaller suite proven only when the machine was fast enough to tell. A mutant that the kept tests do not kill counted as killed when their run took longer than the limit, so on a busy machine a test that is needed could be listed as removable. A timeout counts now only when the same tests are fast without the mutant, and a suite with mutants that could not be judged is never proven.

- `vxaudit -mutate` no longer counts a survivor as detected because the machine got slow. A mutant whose tests take longer than the limit was `timed_out`, which the score counts like a kill, so on a busy machine the score went up to 100 % and `-fail-under` passed. Now the same tests run once without the mutant after a timeout. If they are slow too, the mutant gets a longer limit and one more run; if it still times out, the report says that the machine was slow. If they fail or time out, the mutant is `unverified` and the gate does not pass. The README named other defaults than the program has: `-min-timeout` is 500ms and `-timeout-factor` is 10.

- vxaudit no longer crashes with `concurrent map writes` while it confirms survivors with several workers. vxaudit and vxprof use less CPU with the same output: `vxprof bench` skips relinking binaries that did not change, bench statistics, `vxaudit budget`, the default `perf` and `smell` analyses, JSON reports, `merge`, `owners`, waivers, the compatibility modes and pprof profile reading and merging do the work once and reuse it.

- vxtest no longer runs the test binary that was linked in another checkout of the same module. A binary holds the paths of the directory it was built in, so a test that finds its files through `runtime.Caller` read those of the other checkout and could pass where `go test` fails. A kept binary now belongs to its directory, unless the build uses `-trimpath`. Results are still shared between directories. The first run in another directory links its test binaries again.

- `vxtest` with `-coverprofile` lost the blocks of all other packages when one package of the run did not compile. The profile now holds them, as with `go test`.

- `-race` in `GOFLAGS` together with coverage gives the result and the profile of `go test`. With both flags in `GOFLAGS`, `-build scheduled` and `-build native` failed every package with "coverage counter mode clash". With `-race` there and `-cover` on the command line, the run passed but its coverage profile had a broken first line and counts that were too low.

- `vxtest` with `-coverpkg` could print percentages that were too high, and leave packages out of the profile, when it built only some of the test binaries of a run, for example after an edit of one test file. A run with `-coverpkg` now goes to `go test` as a whole. If you hold a coverage limit against `-coverpkg`, run it again.

- vxtest no longer stores a pass, a test binary, a compiled object or a vet verdict when a source changed while the run was loading or building, also when the old content came back. Until now undoing such an edit could answer `ok` from the cache for sources that were never tested. The run itself still tests and prints as before, and the next run tests again. With `-build go` the objects are in Go's own build cache, which can hold a wrong one after such an edit, as under `go test`.

- `vxtest` now gives the compiler, the linkers, vet and cgo what `go env -w` has set, as the `go` command does. With `-build scheduled` or `native`, a value such as `GOAMD64`, `GOARCH` or `GOEXPERIMENT` in that file made builds fail with `could not import`, or was ignored without a word.
- A stored result no longer answers after `go env -w` has changed `CGO_CFLAGS_ALLOW` and its like, `PKG_CONFIG` or `FC`, nor after an edit of a package that only a file behind an experiment set with `go env -w` imports.

- Where tracing is not available, vxtest runs a test that starts processes again when a git-ignored file changed, such as generated code or a `.env` file. Until now it answered from the cache, because its key held only the files git knows. With more than 5,000 ignored files such a result is not stored.

- vxtest links at most as many test binaries at once as there are processors, also with a larger `-p`: that flag is for tests that wait, and each link can take hundreds of megabytes.

- Two packages whose names differ only in case, such as `x` and `X`, passed in `vxtest` when both had tests, while `go test` refuses one of them. Such a run now goes to `go test`.

- After an edit that leaves the compiled code alone, vxtest replays a package whose test binary the incremental linker made. It ran such a package again until a comparison with a full link had confirmed the binary of the run before, and only one package of a run is compared.

- `vxtest` stores a result only when every path the test read is, after the run, in the state the run found it in: a test that starts a program and leaves another state behind, such as a counter, was served as passed from then on where `go test` fails.
- A test that writes over a file in every run and leaves it as it found it is now served from the cache; such a package ran again each time, as gin does.

- The result of a test that read a directory where another test of the same run had a temporary file is stored again every time. The file system stamps files by a clock that is up to a few milliseconds late, so a file made right after the run began could look older than the run, and the test then ran again the next time although nothing had changed.

- `vxtest --shard i/n` splits the packages by the size of their test files instead of each machine's own recorded times. Two machines that had recorded different times, or that selected different packages, divided them differently, so packages ran in no shard and a failing one among them went unseen while every shard exited 0. Every shard now prints a checksum of the split, and a shard that cannot read the package list runs everything instead of nothing.

- vxtest runs a test again when what it asked about a file changed, as `go test` does: the time, size, permissions or link target that `os.Stat`, `os.Lstat`, `os.ReadDir` and `filepath.EvalSymlinks` report. Until now an edit that kept the size, or a symlink pointed at another file with the same content, was answered from the cache. A result is also not stored when an input changed while the test ran. A test that stats files of the repository runs again after a fresh checkout.

- With `-build scheduled` and an empty `GOCACHE`, a test that starts `go`, such as one that uses `golang.org/x/tools/go/packages`, no longer waits while that command compiles the C parts of the standard library: `go` compiles them once, before the tests.

- vxtest no longer answers `ok` where `go test` reports a vet error: the vxlint vet engine now follows print wrappers set up in code no checked package calls (an interface method, a function variable or a field), and a stored result or a kept test binary is served only to the vet engine, the vxlint build and the build mode that gave it. Results stored before this version are not used.

- vxtest reports what `go vet` finds in a file that build constraints exclude, such as a `// +build` line that contradicts its `//go:build` line, as `go test` does. The vxlint vet engine dropped such a finding.

- vxtest now vets packages without test files and reports `FAIL <package> [build failed]` with the findings, exactly as `go test` does. It used to print `[no test files]` and exit 0. A clean verdict is remembered until something the package depends on changes.

### Added

- Releases are now built on a GitHub-hosted runner with signed build provenance, SPDX and CycloneDX SBOMs, and a `THIRD_PARTY_LICENSES` file in every archive. `SECURITY.md` explains how to verify them with `gh attestation verify`, also offline with the provenance bundle published with each release.
- New documents: a trust page (`docs/trust.md`) that links every claim to its proof, a threat model that lists what each tool reads, writes, runs and sends over the network, a governance page, a support policy, a draft trademark policy and an OpenSSF Security Insights file. Releases are built with Go 1.27.5.
- A new check fails when a package the binaries link starts importing a network package without a stated reason, so "no telemetry" is verified on every change.

- `vxc agent install` also adds a short pointer to the `vx-setup` skill, between `vxc-agent` markers, to the instruction files the repository already has (AGENTS.md, CLAUDE.md, GEMINI.md, .github/copilot-instructions.md, .cursor/rules/vxc.mdc), so an agent that does not scan skill folders still finds it. A rerun replaces only that block; `-create AGENTS.md` adds a missing file, `-instructions=false` writes none. The skill now covers `vxtest -split=auto`, the first run from Go's build cache and patched links. Part of #702.

- `vxc agent install` writes the `vx-setup` skill that matches this binary into `.agents/skills/` (Codex, Copilot, Gemini CLI, Cursor) and `.claude/skills/` (Claude Code), so a coding agent can set up vxc with no checkout of this repository. A rerun replaces only the files it wrote, and `-dry-run` shows the changes first. `vxc agent print` writes the skill to stdout. `vxc agent pick` asks "everything or granular?", shows a checkbox list of the tools, then asks the mode and who drives the onboarding. Agents can pass the same choice as flags. Part of #702.

- `-brief-replay` makes `-json` print, for a package answered from the cache, the verdicts of its tests and what skipped tests said, without the output of the others.

- Added an `optionparity` conformance scenario (`gosec/case-g125-default`) recorded against golangci-lint 2.16.0 confirming that `vxlint` reports gosec G125 (`url.JoinPath`) under the default configuration. Part of #832.

- `vxaccept inputs` prints the inputs for the side selected by `ACCEPT_SIDE` as JSON so you can check whether to reuse a stored result before running that side.

- `vxtest -debug`, or `VXTEST_DEBUG=1`, links the test binaries with debug information. They are built without it by default, as before, and a run with `-c` is `go test`'s own, whose binaries keep it. The setting is part of the key of a kept binary, so a default build and a debug one never share a binary, and a `-ldflags` in `GOFLAGS` stays next to the strip flags of a default build.

- `vxtest -overlap` lets packages whose recorded run mostly waited run beside the `-p` ones, within the cores, the free memory (a container's limit counts) and at most 16 extra packages. A package that fails beside them runs again without them; when it then passes, its output names the tests as flaky. Off by default.

- On linux/amd64 with `-build scheduled`, vxtest makes the test binary of an edited package from its previous one instead of linking it again. It needs a copy of the Go linker that saves what it knows; vxtest builds it once per Go version from the sources of your own toolchain, in the background and at the lowest priority, and writes nothing below `GOROOT`. Until it is there, and for everything it does not cover, Go's own linker does the work. A Go version it does not know, or a machine with fewer than 4 processors or 1.5 GB of free memory, is said only in the log that `VXTEST_PATCH_LINK_LOG=1` prints; `vxtest linktool` builds it anyway. On a terminal outside CI, vxtest says once that it starts that build. Samples of the binaries are compared with a full link after the run, one at a time, never beside another run. After a first full build it saves the links of up to 16 packages ahead of their first edit, those changed last and then the cheapest first; not in CI, and without a terminal only where an edit was seen before (`VXTEST_PATCH_LINK_AHEAD=on` or `off` decides otherwise). Saved links live under `$GOCACHE/vxtest/links`, take at most 1 GiB of the 4 GiB that everything under `$GOCACHE/vxtest` may take, and go with `vxtest cache clean`.

- `VXTEST_SHARE_LINK=auto` makes a run with many test binaries link them with one process that reads every package once, on linux/amd64 with `-build scheduled`. It is off by default. vxtest builds that linker from the sources of your own toolchain at the start of a run with 40 or more test binaries, and uses it from the moment it is there. The binaries are the ones of Go's own linker, which also does every link that the shared one does not finish or does not cover. `VXTEST_SHARE_LINK_CHECK=1` links everything twice and compares, `VXTEST_SHARE_LINK_LOG=1` says who made each link.

- `app.WithTestStarted` of the test module tells the calling program when a test binary has started, so it can start another run once this one is built.

### Changed

- When you follow a link in the docs, only pages with benchmark or acceptance results request extra data. If a page fails to load after a site update, the browser retries the requested address once.
- The Go guides now compare vxlint with golangci-lint and vxfmt with gofmt and goimports. Each guide shows how to check the results on your own code before switching.

- On a cold cache of a very large repository, vxtest starts its first tests sooner: archives that go builds are handed out as soon as their list arrives, an empty Go cache is not asked what it holds, vxtest compiles the cgo packages of the standard library itself on linux/amd64 (with debug data, so test binaries stay byte-identical), and the package graph of a `go.work` workspace is built without `go list`. Fixes #736.

- Search engines index the English pages of the documentation site only. The pt-BR pages stay available through the language switch.

- vxc matches golangci-lint 2.16.0 instead of 2.15.0: the linters follow their 2.16.0 versions (depguard 2.3.0, errchkjson 0.5.0, exhaustive 0.18.0 with its three new settings, gosec 2.30.0 with G125, golines 0.16.1, modernize and the x/tools passes 0.53.0, and the other module bumps), the teamcity output escapes and cuts messages at 4000 characters as 2.16.0 does, and the GitHub Action installs golangci-lint 2.16.0 by default, checked against its SHA-256 pins.

- With `-build scheduled`, a package with cgo code that `go` has to vet is left to `go` at once, beside the other builds. It used to be compiled first and then again by `go`, after everything else.

- vxtest answers a test from the result of another directory only when the test binary cannot tell where it was compiled: no linked package outside the standard library uses `runtime.Caller`, a stack trace or the like, or the build uses `-trimpath`. Until now a test that looks at its own path could be answered from another checkout, where `go test` runs it again. In the same directory nothing changes.

- `vxtest` stores results with `-cover`, `-covermode` and `-coverprofile`, as `go test` does: a package that did not change is printed as `(cached)` with its percentage, and its part of the profile is written again. Until now every covered run ran every test. The parts of a profile now always stand in the order of the packages.

- Editing a `_test.go` file links only the tests of its own package again. `vxtest` used to link every package above it too, although none of them contains that file.

- A cached test result now depends on the value of every environment variable the test read, as under `go test`. Until now `PATH`, `HOME`, `TMPDIR`, `GOPATH` and other machine-local variables were left out, so a test that needs a tool on `PATH` was answered from the cache after the tool was gone. `-ignore-env NAME` (also `ignore-env` in the configuration file) leaves a variable out again, for a result cache shared by machines where it differs.

- The first `-build scheduled` run with some settings takes from Go's build cache what `go test` left there: compiled packages, test packages, vet facts and clean vet results. Until now it compiled the standard library and every dependency again and vetted them, with a full cache beside it. A run after a new import takes only the standard library from there. The findings of vet are the same, and an archive or a vet result is used only for the sources Go read.

- vxtest compiles every package of a test binary without debug information when the link leaves it out, as it does unless `-debug`, `VXTEST_DEBUG=1` or a profile asks for symbols: less CPU and memory per compile. The first run after the update compiles everything once.

- With `-build go`, packages without test files are built and vetted by the same `go` command as the tests, no longer by a second one after it.

- `vxtest` serves the tests of a module with its own cgo code from the cache without linking them again, when `go` counts every file that code is compiled from: sources and headers in the package's own folder, no `pkg-config`, no libraries beyond libc. Other cgo packages are linked in every run, as before.

- vxtest patches the test binary of an edited package instead of linking it again by default, on linux/amd64 with `-build scheduled`. `VXTEST_PATCH_LINK=off` turns it off; a path in `VXTEST_PATCH_LINK` still names the linker to use. The binary is the one a full link makes, and Go's own linker does the work wherever the patch cannot.

- `vxtest -split` gives each process of a split package a `-p` place of its own, unless the package waits and all of them keep at most one core busy, and prints its tests in the order of a whole run. `-split=auto` now splits only a package that holds up the run and that passed in one process with the same sources, flags, files and variables, in the fewest processes that help; one that writes over a path it reads stays whole. A package that fails split and passes whole names the tests and is never split again. `-split-report` writes what was split.

- `vxtest` no longer traces the processes of a test in the run that an edit of its own sources forces, when the last trace of it was expensive (a test that runs the `go` command, for example). The pass is then reused only while no file below the repository root changes in any way. After an edit elsewhere the test runs once more, and its next 8 runs are traced again, so that later edits elsewhere keep the result. Results are never kept this way with a remote cache, with more than 20,000 files, or with a symlink that leaves the repository. A program that runs `vxtest` and keeps records below the repository can name that folder with `-own-folder`; it then does not count for the tests whose last trace saw nothing of it.


## [0.5.1] - 2026-12-15

### Fixed

- The GitHub Action loads again: in v0.5.0 the description of `install-only` was not valid YAML, so every job that used the action failed in "Set up job".

## [0.5.0] - 2026-12-15

### Added

- A one-line installer, `curl -fsSL vxc.versatile.sh/install | sh`, downloads the release archive for the platform, checks it against the release's `SHA256SUMS` and installs `vxc`, `vxc-typed`, `vxlint`, `vxfmt` and `vxtest` into `~/.local/bin`.
- `vxc lint` takes several directories or package patterns in one run, checks golines itself through vxfmt, and loads the dependencies that did not change from go's export data instead of type-checking their source.
- When it reads a golangci-lint config, vxlint reports conflicting testifylint settings, empty importas packages, unknown goheader names and invalid rewrite rules, and suggests replacement settings for gomodguard and wsl.
- A new syntax rule, `silent-skip` (category `suspicious`, on by default), reports `t.Skip()` and `t.SkipNow()` called with no reason in `_test.go` files.
- The GitHub Action has an `install-only` input that puts vxc on PATH and stops, for jobs that run `vxc fmt` or another command themselves, and saves one cache per job, matrix leg and working directory.
- vxtest, in preview, takes `go test`'s flags and package patterns as they are and runs only the packages a change can affect. A result cache replays a package whose test binary did not change, and up to four linked test binaries per package are kept, so a revert or a branch switch links nothing.
- vxtest's opt-in engines: `-build native` or `scheduled` builds and links test binaries itself, including `-cover`, `-coverpkg`, `-race`, `-tags`, `-bench`, `-fuzz` and the profile flags (the default stays `-build go`, with a fallback to `go test -c` per package); `--granularity test` or `auto` narrows a package to the tests a change reaches (the default stays `package`); `-split N` or `auto` runs a long package as several processes.
- vxtest runs vet on the vxlint binary when one that speaks its vet protocol is next to vxtest or on `PATH` (`-vet-engine auto`, the new default; `-vet-engine go` keeps go's vet). It shares a remote cache with a standard-library bundle, writes JUnit, OTLP and versioned JSON outputs, and reports a package without test files that fails to build or load as `go test` does. A GitHub Action, `versatile-sh/vxc/test/action`, replaces `go test ./...` in one step.
- vxtest's flags, exit codes and output schemas follow the promise of its Compatibility page; preview means its speed and behaviour still change. On GitHub-hosted runners it shows no gain over `go test` on small repositories and can be slower after an edit (#653), and on Linux a test that starts a setuid helper such as `fusermount3` runs twice on its first run.
- vxaudit, in the new `audit` module and not in the release archives, checks Go test suites for tests that cannot fail: a static pass for test smells and a mutation pass (`-mutate`) for functions no test checks, with its settings in `.vxaudit.yaml` (see `audit/README.md`).
- Not in this release: a fixer (`golangci-lint run --fix`, #654), the severity gosec gives each finding when no severity rule sets one (#655), and a language server for `vxc lint`.

### Changed

- vxlint runs every linter of golangci-lint 2.15.0 natively: 115 linter names (47 syntax, 68 typed, the deprecated `gomodguard`, `exhaustruct` and `wsl` beside their successors), among them all 46 govet passes, the 160 staticcheck checks, the 105 rules of revive, the 108 checkers of gocritic, and gosec, ginkgolinter and testifylint. No upstream analyzer runs inside vxlint any more; parity tests still compare each linter with its upstream, and the option tests compare 95 govet and 416 staticcheck settings with golangci-lint 2.15.0. With `-delegate` on, golangci-lint still runs beside vxlint for what vxlint does not run: a linter name it does not know, a formatter setting vxfmt does not read, a few `wsl_v5` and `exhaustruct_v5` settings, and a custom plugin (`linters.settings.custom`), which needs a golangci-lint built with `golangci-lint custom`.
- The `-typed-off` levers `native` and `native:<check>` are removed, since there is no hosted analyzer left to switch to; either value is now a usage error.
- On the same pinned commits of 100 public Go repositories (62 with a `.golangci.yml`, 38 on golangci-lint's default linters), vxlint gives the same findings and exit codes as golangci-lint 2.15.0 on 91 when it reads the config as it is (57 of the 62 with a config), and on 90 after `vxc migrate`. No finding of an enabled linter differs. On 8 others (9 after `vxc migrate`) the two tools report different typecheck findings for a package that does not load at that commit (a `//go:embed` pattern of a build output, a generated package that is not committed, a cgo header the runner lacks); on 6 of them vxlint reports one that golangci-lint does not. On 1, mudler/LocalAI, both tools fail the same way. The data is in `accept/results/2026-12-15-gha/`.

### Fixed

- vxfmt aligns Swagger annotations as swaggo does (and `vxc migrate` carries swaggo into the `fmt` section), uses the golines v0.16.0 shortener, and no longer differs from golangci-lint 2.15.0 on two golines shapes (an `&&` chain in a call argument, a method chain led by a long raw string).
- vxfmt leaves a file named on the command line alone when a configuration excludes it (`exclusions.paths` or `exclusions.generated`), as golangci-lint 2.15.0 fmt does, and prints it unchanged without `-l`, `-w` or `-d`; with no configuration file it formats the file, as gofmt does.
- vxlint keeps gocritic's emission order when `uniq-by-line`, `max-same-issues` and `max-issues-per-linter` choose which findings survive, and matches more of golangci-lint's setup warnings.
- The GitHub Action no longer restores a cache built for another `go.sum` or lint config, and a second action step or a concurrent matrix leg no longer fails to reserve its cache key.


## [0.4.0] - 2026-12-10

### Added

- vxc is a suite of Go tools in one binary, `vxc`, with `vxc lint`, `vxc fmt` and `vxc migrate`. The linter and the formatter also ship as their own binaries, vxlint and vxfmt. This is the first release with download archives for the GitHub Action.
- `vxc lint` reads a `.golangci.yml` as it is and reports what golangci-lint 2.15.0 reports. It runs syntax rules per file as soon as each file is parsed, with no package loading. With `-typed` it also runs analyzers on type-checked packages, one package at a time, with a cache per package. That covers every go vet pass of golangci-lint's `govet`, the 160 checks of staticcheck, and the golangci-lint linters under their own names: of 115 linters, 57 run on vxc's own code, 57 run the upstream analyzer unmodified and 1 is partial. When a config enables a linter vxc lacks, vxc runs golangci-lint for it and merges its findings. Output is `text`, `json`, `sarif` or `github`; `-new-from-rev` and the other new-code filters, `//nolint`, exclusions and the issue caps work as in golangci-lint. A daemon and a shared remote cache (HTTP or S3) keep the typed cache warm across runs.
- `vxc fmt` runs gofmt (`-s`, `-r`), gofumpt, goimports, gci and golines in one pass over each file, byte-identical to each tool run in golangci-lint's order, with a cache; `-l`, `-w`, `-d`, `-check` and standard input.
- `vxc migrate` proposes one `vxc.yml`, written with `-write`, from a `.golangci.yml`, `.vxlint.yml` or `.vxfmt.yml`, and reports what it carries in full, in part or not at all.
- The modules `lint`, `kit`, `fmt` and `parser` retract v0.2.0 and v0.3.0: tags of an earlier history of this repository, published before v0.1.0, which `go install …@latest` picked. That is also why the version goes from 0.1.0 to 0.4.0.
- The documentation site has a playground at `/playground`: paste Go code, see the diff vxfmt would apply, and list the findings of the syntax rules of vxlint with line and column. Both run as WebAssembly in the browser, so no code is uploaded; rules that need a module, a configuration file or type information run only in the command.
- Install with `go install vxc.versatile.sh/cmd/vxc@v0.4.0 vxc.versatile.sh/cmd/vxc/vxc-typed@v0.4.0` (Go 1.27.3 or later).
- Not in this release: a fixer, a language server for `vxc lint` (vxfmt has one) and the `swaggo` formatter.

### Changed

- `vxc migrate` prints a short summary instead of the full report: the files it read, the golangci-lint release vxc matches (2.15.0) and, when the one installed is another, that its findings differ from that release's, what it carries and what it does not, and the next commands. `vxc migrate -v` prints the full report. The proposed `vxc.yml` goes to standard output when that is not a terminal, or with `-v`.
- The site and the benchmark pages show the 2026-12-08 runs on 100 public Go repositories against golangci-lint 2.15.0: of the 67 where both tools gave the same findings, vxlint was faster on 52 beyond the noise band, with empty caches (median 6.80x) and after a one-file edit (median 2.57x), and slower on none. The parity run has 90 repositories identical and 10 known through their config, none different. The data is in `docs/benchmarks/acceptance/2026-12-08/` and `accept/results/2026-12-08-gha/`.

## [0.1.0] - 2026-12-08

### Added

- First public tag of vxc. It has no download archives, and `go install …@latest` of some modules still picked older tags; 0.4.0 fixes both.

[Unreleased]: https://github.com/versatile-sh/vxc/compare/v0.6.1...HEAD
[0.6.1]: https://github.com/versatile-sh/vxc/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/versatile-sh/vxc/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/versatile-sh/vxc/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/versatile-sh/vxc/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/versatile-sh/vxc/compare/v0.1.0...v0.4.0
[0.1.0]: https://github.com/versatile-sh/vxc/releases/tag/v0.1.0
