# Sections 4 and 5: jobs, and the resolve job (mode and base)

Part of the pipeline module. Section numbers match the hard rules and cross-references of `pipeline/fitter.md`.

## 4. Jobs (names are fixed so branch protection stays valid)

`resolve` -> `lint`, `build`, `test` (and `plan`, `shard`, `check` when sharded), `e2e` -> `gate` -> existing deploy jobs (`needs: gate`).

- `resolve`: section 5. Everything else `needs: resolve` and reads `mode` and `base` from its outputs.
- `lint` (Go): `vxc lint -typed <list|none> -cache-dir "$CACHE/lint" -workers N`; `vxc fmt -check -workers N .`. FAST uses `-typed none`. State that FAST is a strict subset: it can pass where FULL fails.
- `build`: `go build ./...` and `go vet ./...` over the whole module in every mode (FAST's syntax-only lint covers no vet analyzers). Node: the repository's own typecheck and build script.
- `test` Go, selective: `vxc test -base <base> -outside all -cpus N -memory M -procs P -cache "$CACHE/test" -- -race`. FAST drops `-race`.
- `test` Go, FULL: `vxc test -all -no-cache -cpus N -memory M -- -race -count=1`.
- `test` Go, sharded (`stack.go.shard: vtc`): `plan` job builds vtc, runs `plan test --shards n --json`, uploads the plan, emits the matrix from the JSON (non-empty shards only) -> `shard` matrix (`fail-fast: false`, `max-parallel` per section 6, `ref:` the plan's SHA, `test --shard i`, upload record and timings) -> `check` (`if: !cancelled()`, downloads every record, asserts `count == n`, runs `check`, then `times merge --out <runner path>`). A red or missing `check` makes `test` red. Keep an unsharded fallback reachable by `workflow_dispatch`. Shard only when each shard stays above about 60 s; otherwise `shards: 1`.
- `test` Node: Vitest or Jest per section 2.1. Selective adds `--changed <base>`; FULL adds neither `--changed` nor `--passWithNoTests`. A step that selects zero units on a code change fails with "selection empty on a code change", and every selective step prints `selected N of M`.
- `e2e`: only when the mode table says so (FULL by default).
- `gate`: lists the expected jobs for the resolved mode from the profile's `modes` table, prints a table, fails on `failure`, `cancelled` or an expected job that did not run.
- `shadow` (`workflow_dispatch` only, or a job behind a repository variable, per `envs.<env>.shadow_hook`): `vtc shadow` for Go and a script comparing `vitest --changed` against a full run for Node. Never wired to `gate`. This is the hook for earning trust later.
- `safety-net` (`safety_net.post_deploy_full`): `schedule`, `workflow_dispatch` and `workflow_run` after a FAST deploy; runs FULL with no result cache; non-blocking but visibly red; never advances the green marker. Required whenever `selection.trust: direct`; if the user declines, record it as an accepted risk in their words.

Workflow-level: `permissions: contents: read`; add `contents: write` only to the post-merge job that moves the green marker, `id-token: write` only to deploy, `pull-requests: read` to `resolve`. `timeout-minutes` on every job. `runs-on` from `runners.labels` (deploy jobs from `labels.deploy`); never `ubuntu-latest` on a self-hosted profile. Pin third-party actions by full commit SHA. Concurrency: pull request `ci-${{ github.workflow }}-${{ github.ref }}` with `cancel-in-progress: true`; push to staging may cancel; **prod never cancels** (`prod-<repo>`, one group shared by CI, backup and deploy). `fail-fast: false` on shard matrices.

Every environment's `pr` and `push` mode comes from the profile. `none` emits no job for that trigger and never leaves an empty required check. `pr_mode_variable` makes the workflow read that repository variable at run time (default: the profile's `pr`), so all modes ship in the workflow and the variable selects one. A push to the integration branch runs only what the profile says; `none` runs nothing.

## 5. The resolve job: mode and base

One bash script, `.github/scripts/versatile-resolve.sh` (`set -euo pipefail`, `trap` that sets `mode=full` on any error, no secrets, no inline `${{ }}` inside `run:`). It writes `mode`, `base`, `reason` and the forced-wide file list to `$GITHUB_OUTPUT` and the job summary, and records `versatile/mode` as a commit status on the head.

**Mode**, strictest wins at every step (`full` > `selective` > `fast` > `none`):

1. Start from `envs.<target>.pr` or `.push`; on a pull request apply `pr_mode_variable` when set.
2. `workflow_dispatch`: input `mode` (a `choice` limited to the modes the environment allows).
3. A gate-changing path in the diff (rule 5) => `full`.
4. Labels, read live (`gh api repos/$R/issues/$N/labels`): the full label raises. The fast label lowers only if the last `labeled` event for it (`issues/$N/events`) was by an actor whose `collaborators/<actor>/permission` meets `fast_requires.permission` (and who is not the PR author when `not_author: true`) and the diff touches none of `fast_forbidden_paths`; otherwise ignore it and print why. Both labels present: strictest. Unknown `ci:*` labels: ignored, never an error that skips. Trigger on `labeled`, `unlabeled`, `synchronize`, `reopened` so a label change re-evaluates.
5. Push to prod: resolve the merged PR (`gh api repos/$R/commits/$SHA/pulls`, the one into prod with `merged_at`); mode = strictest of its live labels and the mode recorded on its head. Unresolved PR (direct push, API failure) => the profile's default, and `full` if that cannot be read. The deploy requires `gate` green on that head or runs the gate itself.
6. Dispatch `mode=fast` on prod: only when `github.actor` meets the same permission, and deploy jobs additionally need `github.ref == 'refs/heads/<prod>'` plus a protected `environment`.
7. Tree of `HEAD` equals the rollback branch's tree on a push to prod: it is a rollback, tests already ran on that tree. Mode `rollback` = build and deploy only.
8. Any error => `full`.

**Base**, explicit, passed to every selector; always `fetch-depth: 0` or `git fetch --no-tags origin <ref>`, then assert `git merge-base HEAD <base>` succeeds, else `full`:

| Event | Base |
|---|---|
| pull request into env E | `origin/<E branch>` (the PR's own base) |
| push to env E (`selection.base: last-green`) | `refs/ci/green/<E>`, else `full` |
| `selection.base: merge-base` (no marker ref) | `origin/<target branch>` merge base |
| PR into the rollback branch | none, no tests |

`refs/ci/green/<env>` is a non-branch ref advanced only by a post-merge push run that ran `selective` or `full` and passed. FAST, rollback, red and cancelled runs never advance it. This keeps a FAST release from becoming "already tested". Never use `github.event.before` as a base: a red push followed by a green one would exclude the red commit forever. If the repository forbids writing refs, fall back to the last successful run of that workflow on that branch whose recorded mode was `selective` or `full` (`gh run list --branch B --workflow W --status success --json headSha`) and name the weaker mechanism in the report. A missing or non-ancestor marker widens, never narrows.
