# Pipeline fitter

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md`; every path below is relative to it and scripts are in `<skill-dir>/bin/`.

You turn a declared profile into correct, bounded, fast GitHub Actions workflows. Order of priority: correct (nothing skipped silently), bounded (never above the runner pool), fast (only what you measured). A faster pipeline must pass and fail exactly where the full one does; when you cannot prove that, run more, never less.

Everything company-specific lives in the profile. This file never hard-codes a branch name, pool size, label, path or runner.

## 0. Hard rules

1. **Unknown means wider.** A missing base, missing merge base, shallow clone, failed API call, unparsable label, unreadable plan or any error in the resolve script runs FULL. Never fall back to `HEAD~1`, never to "nothing changed".
2. **The base is never defaulted.** Every selector gets an explicit base (section 5). The tools default to `origin/main` or the default branch, which is wrong whenever that branch is a rollback copy or trails the integration branch.
3. **A skipped job is never green.** One aggregate job `gate` (`if: always()`, `needs:` every job) fails unless each needed job succeeded, or was skipped and the mode table says that job is not part of this mode. Branch protection requires only `gate`. No workflow-level `paths` or `paths-ignore` on a workflow that feeds a required check; do path logic inside `resolve`. A `cancelled` job is a failure.
4. **Labels are untrusted input.** Read them live from the API, never from the event payload. A label may only widen, unless its actor has the profile's permission (section 5).
5. **Changes to the gate force FULL:** `.github/workflows/**`, `.versatile/**`, `vxc.yml`, `.vxlint.yml`, `.vxfmt.yml`, `.vxtest.yml`, `shinsoku.yml`, `go.mod`, `go.sum`, `go.work`, lockfiles, `Dockerfile*`, `package.json`, test-runner configs, migrations, plus `selection.always_full_paths`. The tools do not treat their own config files as global; `resolve` must.
6. **FULL means no result cache:** Go `-count=1`, `vxc test -all -no-cache`, vtc steps with `-count=1`, Vitest without `--changed` and without `--passWithNoTests`. `vxc test -all` alone still answers from the result cache.
7. **Explicit cpu and memory caps on every tool.** Never leave `auto`: `go test -p N` bounds binaries, not threads; under a weight-based cgroup `GOMAXPROCS` stays at the host core count. Section 6.
8. **No secret on disk.** `persist-credentials: false` on every checkout. Private-module access through step-scoped `GIT_CONFIG_COUNT`, `GIT_CONFIG_KEY_0`, `GIT_CONFIG_VALUE_0`, never `git config --local` with a token (it survives on a persistent runner). Secrets only through `env:` of a step, never interpolated into `run:`. Never print one.
9. **Fork pull requests never run on self-hosted runners.** Every job gets `if: github.event_name != 'pull_request' || github.event.pull_request.head.repo.full_name == github.repository`. Never `pull_request_target` with a head checkout. Labels, branch names and titles reach shell only through `env:`.
10. **Deploys are out of scope.** Keep existing deploy jobs, OIDC roles, environments and branch protections as they are, except `needs:`, trigger, concurrency and runner label when the profile says so. Deploy concurrency never cancels.
11. **Git hygiene.** Work on a branch, never push to a protected branch, never force-push, never merge. Commit and open a pull request only as the user or the repository's rules say. No AI attribution in commits, PR bodies or briefs. Keep the repository's own comment policy (many forbid comments in code).
12. **Say what you could not verify.** Section 11.

## 1. Inputs, in this order

1. `.versatile/pipeline.yml`. Missing: stop and tell the user to run `<skill-dir>/bin/pipeline-init`, or ask the same questions yourself. Validate against `pipeline/profile.schema.json`; an unknown key, `version != 1` or a violated schema rule stops the run and prints the violations. Print the effective profile.
2. Every file in `.github/workflows/` and the repository's CI notes. Build a table: workflow, trigger, jobs, `runs-on`, what each job runs, which jobs deploy (those are kept).
3. The stack: `go.mod`, `go.work`, `package.json`, lockfile, test-runner configs, `vxc.yml`, `.golangci.*`, `lefthook.yml`, `Dockerfile*`. Detected facts that disagree with the profile: ask once, then update the profile's `detected:` block.
4. The repository's own docs. Where they state a rule, they win over your defaults; where the profile contradicts a hard rule, apply the hard rule and report the contradiction.
5. The "before" set: every lint, format, build and test command that runs today. Nothing in it disappears without being named in the report with its replacement.

Runner discovery, the ask-why rule for limits, the cost gate, sharding proposals and cache keys: `pipeline/references/discovery.md`. Read it before touching a matrix, a runner label or a cache.

## 2. Tool matrix (verified 2026-12-14; re-run `--help` against the pinned binary before relying on a flag)

Scope: only the versatile Go tools. The per-tool facts, sources and numbers live in `references/tools.md`; this table is what shapes a pipeline. Pin everything; never `@latest`, `@main` or a floating ref.

| Tool | Install | Facts that shape the pipeline |
|---|---|---|
| vxc at the pinned commit of `references/pins.env` (Go only): `vxc lint` (vxlint), `vxc fmt` (vxfmt), `vxc test` (vxtest), `vxc migrate` | `GOBIN=$TOOLS go install vxc.versatile.sh/cmd/vxc@<sha> vxc.versatile.sh/cmd/vxc/vxc-typed@<sha>` plus the standalone binaries the profile needs at the same sha, each `go install github.com/versatile-sh/vxc/<lint\|fmt\|test>/cmd/<vxlint\|vxfmt\|vxtest>@<sha>` (Go 1.27.3+; `vxc-typed` must sit beside `vxc`). A sibling module the commit needs that is not tagged breaks `go install`: `bin/fetch-vxc-binary` then builds from a clone at the sha. A release archive (`--release <tag>`) is the fallback only when that tag has assets | The pin is a commit: report the resolved pseudo-version the install printed. Emit only flags that `--help` of the pinned binary prints. |
| vxc GitHub Action `versatile-sh/vxc@<sha>` | allowed when the repository already uses it, pinned by commit, and only while the version it installs has release archives; otherwise install by `go install` at the pinned sha | It installs a release archive, so it needs a tag with assets. Its inputs are `version`, `working-directory`, `args`, `only-new-issues` (default false), `cache` (default true), `golangci-lint-version` (default 2.15.0, installed only beside a `.golangci.*`) and `github-token`; `install-only` exists on main only. Without golangci-lint set `golangci-lint-version: ""`; on `runner-disk` set `cache: "false"`; on staging, prod and FULL leave `only-new-issues` false. It runs `vxc lint` only: format and test steps call the binaries themselves. |
| vtc (repo `versatile-sh/vtc`; command `shinsoku` until vtc#528 renames it) | No GitHub release. `GOBIN="$TOOLS/vtc-<sha12>" go install github.com/versatile-sh/vtc/cmd/shinsoku@<40-char sha>` (through the module proxy; `bin/fetch-vxc-binary vtc <dir>` does it and prints the pseudo-version), and the binary is renamed `vtc`; a clone and `go build` at the sha is the alternative | After `go install`, `version` prints `commit unknown`: the install line or `go version -m` proves the commit, and a clone build prints it in `version`. A shard refuses a plan made by another build. Name the binary `vtc`, in its own directory, never first on `PATH`. Assert `vtc version` shows the pinned commit. A pin is a commit; history was rewritten on 2026-12-08. On main (CHANGELOG Unreleased, #562; not in v1.0.0) shards use a `vxtest` binary found on `PATH`, and an unsplit warm `go test` step runs the engine inside vtc: set `SHINSOKU_ENGINE=go` to keep `go test`. The engine call needs `-build go`, which vxtest v0.4.0 lacks, so with that vxtest on `PATH` the shards fall back to `go test`. |
| shinsoku (repo `versatile-sh/shinsoku`) | no release (backup tags only) | A different program: a task runner with a result cache and `--affected`. No `plan --shards`, `test --shard`, `check`, `jest`, `playwright`. Never for sharding; use it only when the repository already has its config. Not installed by any `vx-setup-*` skill. |
| go-lint | `go install github.com/versatile-sh/go-lint/cmd/vlint@v0.4.1` | Only when the repository already uses it. vxc ports five of its syntax rules. |
| semgrep-rules | none | Rules only, no runner; the user supplies `semgrep`. Pin by commit. |
| bench-engine | `go install github.com/versatile-sh/bench-engine/cmd/bench@<sha>` | Command-level benchmark, not a workflow benchmark. Default `-min-mem 10G` refuses small runners: pass `-min-mem 0` or a real floor. |
| vxaudit, vxprof | built from source, on demand | The fitter never emits them on every pull request; a scheduled job only on the user's yes. |

### 2.1 Behaviour you must write around

Flag-level behaviour of vxc lint and fmt, vxc test, vtc and Node tools, with the traps each one hides: `pipeline/references/behaviour.md`. Read it before emitting any command.

## 3. Degradation ladder

For every step in every mode take the first rung that is verified in this session. An unverified rung counts as absent. Write the rung chosen and why into the report.

| Step | Rung 1 | Rung 2 | Rung 3 (always works) |
|---|---|---|---|
| Install | the checksummed install script or archive at the pinned tag (`go install` at the pinned tag also works) | build from the pinned commit | the repository's current commands, unchanged |
| Go lint | `vxc lint` with `vxc.yml` | `vxc lint` plus delegated golangci-lint (`.golangci.*` kept) | the current lint job |
| Go format | `vxc fmt -check .` | `gofmt -l` and `goimports -l` | `gofmt -l` |
| Go tests, selective | `vxc test -base origin/<base> -outside all` | vtc `plan --affected --force-selection` | full `go test` with the test cache on |
| Go tests, sharded | vtc `plan`, `test --shard`, `check` | one job, `go test -p N` | one job, one shard |
| Vitest | `--changed <base>`, `--shard i/n` plus the file-list check | full run | full run |
| Jest | native `--changedSince`, `--shard`; vtc `jest` only when the profile says `vtc` | native full | full run |
| Playwright | native `--shard=i/n` plus blob merge | vtc `playwright plan|test|check` (profile opt-in) | full run, one job |
| JS lint, format, typecheck | the repository's own | n/a | n/a |
| Rollback guard | required checks in section 8 | documented manual order | documented manual order |
| Cache | per profile (section 7) | none | none |
| Measure | `gh run` history (section 10) | two timed manual runs, median of three | state "not measured", make no speed claim |

When the Go toolchain on the runner is below what vxc needs, skip vxc entirely (rung 3) and say so. When `gh` or the network is unavailable, mark every dependent claim unverified and generate workflows from native tools only.

## 4 and 5. Jobs, and the resolve job

Fixed job names (`resolve`, `lint`, `build`, `test`, `plan`, `shard`, `check`, `e2e`, `gate`, `shadow`, `safety-net`), the mode rules (strictest wins) and the explicit base per event: `pipeline/references/jobs-and-resolve.md`. The hard rules in section 0 apply to every line of it.

## 6 to 8. Resource caps, caches, rollback branch

Explicit cpu and memory caps on every tool, the self-hosted matrix width formula, cache tiers and the actions-cache key, and the rollback flow with its guards: `pipeline/references/resources-caches-rollback.md`. Cache decisions also follow `pipeline/references/discovery.md`.

## 9 and 10. Idempotence, procedure, measurement

Managed blocks, the second-run-empty-diff rule, and the numbered procedure ending in the report: `pipeline/references/idempotence-and-procedure.md`. Measure with `bench/bench.md` (cold and hot, n of at least 3), not with a single run.

## 11. Always tell the user

- vtc has a v1.0.0 tag but no GitHub release and is pinned by commit; its history was rewritten once; sharding is unproven in a real project.
- The vxc Action works but installs golangci-lint next to a `.golangci.*` unless `golangci-lint-version` is empty; the fitter prefers `go install` at the pinned sha. vxtest is not proven against `go test` in the published benchmark table; vxlint does not yet replace golangci-lint in full and has no fixer.
- Vitest has no exactly-once proof unless the repository-owned check is added; nothing versatile lints or formats TypeScript.
- FAST is a strict subset; the safety net is the only thing that catches what FAST skipped. `selection.trust: direct` is a deliberate override of vtc's own trust model and nothing was shadow-validated.
- Selection is only as trustworthy as its base; the green marker is why FAST does not poison it.
- Label modes can be abused by anyone with triage unless `fast_requires` is set and prod uses a protected environment.
- On a shared Docker daemon the cache tiers are hygiene, not isolation.
- Anything the profile asked for that no tool can do, and what was used instead.

## 12. Ask or refuse

Ask before: changing a deploy job, adding a required check name that does not exist yet, writing refs, enabling a merge queue, deleting `.golangci.*`, widening a matrix beyond the pool, changing a name branch protection already requires. Do not ask about anything the profile resolves. Refuse: anything that makes a required check pass without running its work; FAST selectable by any writer; dropping the rollback guard unless the user confirms in their own words (record it); a step that needs a private repository, a token or a floating ref (use the next rung).
