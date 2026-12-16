# The versatile Go tools: verified state and the claims you may make

Verified 2026-12-14 from fresh builds and `--help` of `versatile-sh/vxc` main (`5af083d9`), the v0.4.0 release archive, `versatile-sh/vtc` main (`92e5b01`) and `versatile-sh/shinsoku` main (`6337711`). Re-verify with `--help` of the binary you install before you emit a flag.

## 1. State table

| Tool | What it is | State today | Install path (public, no token) |
|---|---|---|---|
| vxlint | Go linter, golangci-lint compatible; syntax rules per file, typed analyzers per package | released in vxc v0.4.0 | install script or `go install`, see section 2 |
| vxfmt | Go formatter: gofmt, gofumpt, goimports, gci and golines in one pass | released in vxc v0.4.0 (`vxfmt version` prints `0.2.0-dev`) | same |
| vxtest | runs `go test` on the packages a change can reach, with a result cache | released in vxc v0.4.0; the published benchmark table marks it "not proven" against `go test` | same |
| vxc | one binary that dispatches `vxc lint`, `vxc fmt`, `vxc test`, `vxc migrate` | v0.4.0 (v0.1.0 has no archives; v0.2.0 and v0.3.0 are retracted tags of an older history) | same |
| vtc | test orchestrator: time-balanced shards across CI machines, completeness proof, affected-only runs | tag `v1.0.0`, no GitHub release; at the pinned commit the binary is still called `shinsoku` (vtc main builds `./cmd/vtc`; the pin moves in step 7 of vxc#702) | build from source, section 3 |
| vxaudit | finds bad Go tests: smells (VXA001 to VXA006) and, with `-mutate`, functions no test checks | on vxc main in the `audit` module; not in the release archives | build from source: `go build -o vxaudit ./audit/cmd/vxaudit` in a vxc checkout at the pinned commit |
| vxprof | profiles Go tests one by one: `tests`, `probe`, `bench`, `leaks`, `pgo`, `trace`, `causal` | same as vxaudit | `go build -o vxprof ./audit/cmd/vxprof`, same checkout |

`versatile-sh/shinsoku` is a different, separate program: a task runner with a result cache and package-level `--affected`. It has no release (backup tags only), no shard planner and no test proof. It is a row of the menu with no setup module yet (`tools/shinsoku.md`); never install it for sharding. The shard planner is the vtc repository, which builds `./cmd/shinsoku` at the pinned commit.

## 2. vxc install at a pinned commit

| Way | Command | Notes |
|---|---|---|
| One binary, pinned commit (the default) | `bin/fetch-vxc-binary <binary> <dir>`: `go install <module>@<sha>` through proxy.golang.org, the sha from `references/pins.env` | Go 1.27.3 or later; prints the resolved pseudo-version. Checked 2026-12-14 at `cbbe2c21`: `vxtest`, `vxc-typed` and vtc build this way; `vxlint`, `vxfmt` and `vxc` do not, because their go.mod requires sibling modules at the tag `v0.4.0`, which lacks symbols the commit uses |
| Clone build (the automatic fallback) | `git clone`, `git checkout <sha>`, `go build ./lint/cmd/vxlint` (or `./fmt/cmd/vxfmt`, `./cmd/vxc`) inside the repository's `go.work` | prints `(devel)` as its version; the revision is in `go version -m` |
| Release archive (only when a tag has assets) | `bin/fetch-vxc-binary --release v0.4.0 <binary> <dir>`; or `curl -fsSL vxc.versatile.sh/install \| sh -s -- -b <dir> v0.4.0` for all five binaries | Checks the archive against the release `SHA256SUMS`. Linux and macOS, amd64 and arm64. No Windows release |

The sections below that quote a speedup measured it on the v0.4.0 release, not on the pinned commit.

`vxlint` and `vxtest` are self-contained binaries (the typed engine is linked into `vxlint`). `vxc lint` needs `vxc-typed` beside `vxc`.

## 3. vtc install (source only)

1. Resolve the commit to pin: `git ls-remote https://github.com/versatile-sh/vtc.git HEAD`. The numbers in section 5 come from main after #562, which tag `v1.0.0` does not contain.
2. `git clone https://github.com/versatile-sh/vtc.git <dir>`, `git -C <dir> checkout <sha>`, `go -C <dir> build -o "$TOOLS/vtc-<sha12>/vtc" ./cmd/shinsoku`. Needs Go 1.27.3 or later.
3. Assert `"$TOOLS/vtc-<sha12>/vtc" version` prints that commit. `go install github.com/versatile-sh/vtc/cmd/shinsoku@<sha>` also builds, but `version` then prints `commit unknown`, and a shard refuses a plan made by another build.

## 4. Flags the v0.4.0 release lacks

`vxc test` at the pinned commit has `-build`, `-junit`, `-no-tui`, `-otlp`, `-report`, `-split`, `-vet-engine`; the v0.4.0 release binary does not. Emit only flags that `vxc test -h` of the installed binary prints.

## 5. Claims you may make, with their source

Say each number with its conditions and say when it is a pending pull request. Make no claim that is not in this table.

| Tool | Claim | Conditions | Source |
|---|---|---|---|
| vxlint | median 6.80x less wall time than golangci-lint 2.15.0 with empty caches (range 1.32x to 41.46x) and 2.57x after a one-file edit | 67 of 100 public repositories where both tools gave the same findings; 4-vCPU GitHub-hosted runners, CI run 48100731112, 2026-12-08 | vxc `docs/benchmarks/results.md` |
| vxlint | faster on 52 of those 67 beyond the noise band, slower on none; kubernetes 865.2 s against 45.3 s cold, 40.9 s against 10.7 s after an edit | same run | same |
| vxlint | unchanged rerun and memory are mixed: median rerun wall 1.97x with 27 of 50 judged ties; peak memory 3.55x lower cold, 1.98x after an edit, 1.18x on the rerun where vxlint used more memory on 11 repositories | same run | same |
| vxlint | reads `.golangci.yml` and `//nolint` as they are; carries 115 of 115 golangci-lint linters by name (106 same name, 9 renamed with `//nolint` aliases) and the 6 formatters through vxfmt; on the gin config `lint-coverage` reports 28 migrated, testifylint on its loss list and 4 unsupported rows that are formatters (hidden without `--with-formatters`); run it on your own config for the real list | golangci-lint 2.15.0; carried is not same findings: parity is in `lint/DIVERGENCES.md` | vxc `lint/coverage/golangci.json`, `vxc migrate -v`, 2026-12-16 |
| vxfmt | 4.8x less wall time than `golangci-lint fmt` on cobra, all profile (0.362 s against 1.736 s, n=5) | vxfmt 0.1.0 on a loaded machine; a legacy record, not re-measured on 0.4.0 | vxc `docs/benchmarks/results.md`, "vxfmt against its peers" |
| vxfmt | byte-identical output to each of gofmt, gofumpt, goimports, gci, golines; a cache of files known to be formatted | tested by conformance | vxc README |
| vxtest | no published speedup over `go test`: the benchmark table lists it "not proven" | n/a | vxc `docs/benchmarks/results.md` |
| vxtest | not proven: vxc#581 closed unmerged (superseded by vxc#601), not re-measured on main: edit-run on wagoodman/dive, wall 5.62 s against 5.72 s for `go test` (main: 6.40 s), CPU 10.00 s against 9.68 s | 4 CPUs, n=5 interleaved, parent `e97febbe` to child `06f9a64c` | vxc#581 body |
| vxlint | measured here, local: 3.03 s against 19.26 s for golangci-lint 2.15.0 cold (6.35x), 0.17 s against 0.45 s hot (2.62x); peak memory 399 MB against 766 MB | wagoodman/dive `a998451`, 12 of 16 CPUs, n=3 medians, v0.4.0 binaries; both report 0 findings and the same three positions on a seeded file | this skill set, versatile-harness#916 |
| vxfmt | measured here, local: 0.016 s against 0.115 s for `golangci-lint fmt --diff` cold, 0.010 s against 0.12 s hot | same repository and conditions; both list no unformatted file | same |
| vxtest | measured here, local: `vxtest -all` 22.85 s against 18.61 s for `go test` cold (0.81x, CPU 165 s against 146 s), 0.06 s against 0.17 s hot (an all-cached run) | same repository, `./dive/... ./internal/...`, v0.4.0 binary | same |
| vtc | its vxtest engine takes 0.94 of `go test` time on an empty cache (14.07 s against 14.95 s, slowest of four shards, median of 5, same peak memory) and about 0.97 with kept caches (9.2 s against 9.5 s, a quarter of the memory) | orchestrator-bench realistic corpus; main after #562, in the changelog as Unreleased | vtc `CHANGELOG.md`, README |
| vtc | `run --affected`, one commit changed, fresh build cache: 27.9 s against 65.1 s for `go test ./...`; with the cache restored from the parent it did not win (3.74 s against 3.66 s, 392 MB against 364 MB) | generated 200-package corpus, 5 repetitions, 4-CPU runner, CI run 48407015619; no other repository measured | vtc README, Status |
| vtc | merged as vtc#575 (in the pinned vtc; first measured in vtc#571): cutting a dominant test by first-level subtests, max shard 33.4 s to 17.6 s | fixture of two tests of 600 subtests, n=1 | vtc#571 body, n=1 not re-measured after vtc#575 |
| vtc | the `dominant-test` finding of the tool says: "Split it into parallel subtests or cut it by case" | n/a | vtc README |
| vtc | no large real project has run it in parallel yet; Playwright shards have not run in a real CI matrix | n/a | vtc README, Status |

## 6. Trade-offs to say aloud

| Tool | Trade-off |
|---|---|
| vxlint | Not a full replacement: a `.golangci.*` with a linter vxlint lacks keeps golangci-lint running (delegation is on by default) or loses that linter. No fixer. Memory is not always lower. |
| vxfmt | Replaces gofmt, goimports, gofumpt, gci and golines in one pass; `swaggo` is not covered. |
| vxtest | Selection is safe by over-approximation on its model; subprocess tests, computed paths at init and files outside the repository are known gaps. CPU can rise while wall stays equal; on dive v0.4.0 lost the cold run (0.81x) and only the hot, fully cached run won. |
| vtc | More CI legs raise runner minutes while wall falls; unproven on a large real project; built from source; no release yet. vtc runs the vxtest engine by default: shards use a `vxtest` binary found on `PATH`, and an unsplit warm `go test` step runs the engine inside vtc itself (not on Windows). To install vtc without touching the test runner, set `SHINSOKU_ENGINE=go`. With vxtest v0.4.0 on `PATH` the engine call `-build go` is rejected (the flag exists on vxc main only) and the shards fall back to `go test`: the 0.94x and 0.97x figures need a vxtest built from main. |

## 7. Plain words

| Word | Meaning for the user |
|---|---|
| native | vxlint reimplements the check in its own code; its findings equal the original's on the conformance cases |
| hosted | vxlint runs the original check's own code, unmodified, inside its engine |
| partial | only some checks or options of that linter are covered; the note says which |
| missing | not covered: it stops running unless you keep the old tool for it |
| over-approximation | when vxtest cannot prove a package is unaffected it runs it anyway; it may run too many tests, never knowingly too few, except in the gaps listed (processes spawned by a test, paths computed at start, files outside the repository) |
| cold / hot | cold is an empty build and tool cache; hot is the next run with nothing cleared |
| selection | running only the packages a change can reach; a different amount of work from a full run, so it is never reported as a speedup over one |
