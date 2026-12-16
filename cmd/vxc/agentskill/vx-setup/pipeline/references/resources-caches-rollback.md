# Sections 6 to 8: resource caps, caches, rollback branch

Part of the pipeline module. Section numbers match the hard rules and cross-references of `pipeline/fitter.md`.

## 6. Resource caps, pool and shards

Inputs: `per_job.cpus`, `per_job.mem_gb`, `pool_size`, `reserve`, `max_shards`.

- Job `env`: `GOMAXPROCS=<cpus>`, `GOMEMLIMIT=<mem_gb minus 1>GiB` (leave about 1 GB for compiler, linker and OS).
- `vxc lint -workers <cpus>`, `vxc fmt -workers <cpus>`; `vxc test -cpus <cpus> -memory <mem_gb minus 1>G -procs <p>`; `vtc run --cpus <cpus> --mem <mem_gb minus 1>G`; `vtc test --shard i --workers <w>`; `vitest --maxWorkers=<cpus minus 1>`; `playwright --workers=<cpus/2>`; `NODE_OPTIONS=--max-old-space-size=<mem/2 in MB>`. Never `GOFLAGS=-p=N` for a vtc step.
- Widths of parallel steps inside one job sum to at most `cpus`; parallelize in a job only when each part exceeds about 60 s.
- Self-hosted matrix width = `min(plan non-empty shards, max_shards, pool_size - reserve - overhead)` where overhead counts the `plan` and `check` jobs that also hold a runner; set `strategy.max-parallel` to it. Never write a literal shard list. No job waits on another job of the same pool (deadlock when the pool is full). A profile with `mem_gb < 2` is refused.
- Deploys use the separate deploy label so a full pool never starves them.
- Sharding is off by default; enable it per mode only when the profile asks and report the first measured result. On one shared host sharding repays compile, link and transfer for the same total CPU.

## 7. Caches

Obey `runners.cache`; never mix.

**`runner-disk`** (persistent self-hosted): no `actions/cache`, no `setup-go` or `setup-node` cache (`cache: false`), no buildx `type=gha`. Go build and module caches and the package-manager cache stay on the disk. Result caches (`vxc test -cache`, vxc lint and fmt caches, vtc passed records) go to `<cache_root>/<tier>/<repo>`.
- `cache_tiers: split`: tier `untrusted` for pull requests and any unreviewed ref, tier `protected` for push events on staging and prod, FULL and any release build. A protected job never reads the untrusted tier; a pull request job never writes the protected one. FULL ignores result caches. With a shared Docker daemon this is hygiene, not a security boundary: say so.
- vtc timings: `<cache_root>/times/<repo>/<task>.json`, outside the workspace; seed from a trusted branch only. The cache key names the gate and the test flags (race on and off apart), pull-request runs restore it, and a committed seed is refreshed from a recent full run with its date and run id: a stale seed entry decides the slowest shard (vxc#704). Two concurrent `times merge` runs can lose one update (benign).
- Go test results hit across runners only from one fixed checkout path. When `checkout_path` is set, run Go tests from it (bind mount under `unshare --mount`, which needs privilege); otherwise tell the user about the misses.
- Never delete or reset a shared cache root; cold measurements use a private `mktemp -d` cache. List every cache root you add in the report so the owner's cleanup routine can cap it.
- Prod image builds with network `RUN` layers on a shared layer cache can ship stale dependencies: flag it, use `--no-cache` for the prod build, do not rewrite Dockerfiles.
- Do not cache `node_modules`; measure `npm ci` first and cache only the download directory.

**`actions-cache`** (GitHub-hosted): key `<tool>-<tool version>-${{ runner.os }}-${{ runner.arch }}-${{ hashFiles('**/go.sum', 'vxc.yml', <lockfile>) }}`, `restore-keys` only to a prefix with the same tool version, save only from push events on protected branches (never `always()`, never `run_id` in the key), restore everywhere. Pull request caches are invisible to other branches. A scheduled job warms long-lived branches (unused entries expire after 7 days). The platform scopes caches by ref, which already is the tiering.

## 8. Rollback branch (when `branches.rollback` is set)

The pipeline wires and enforces the flow; it never pushes to a protected branch. Facts: the rollback branch is exactly one prod release behind, merge commits only, no direct push.

Prod pipeline order, one non-cancelling concurrency group (`prod-<repo>`) for all of it:

1. `ci` in the resolved mode.
2. `backup`: cut branch `<snapshot_prefix><old-prod-sha-12>` at the previous prod head (`github.event.before`), open a PR from it into the rollback branch. Merge it (merge commit, `--match-head-commit <sha>`) only when `merge_backup` allows: for `when-previous-green`, only if the last completed run of the prod workflow on prod before this one concluded `success`. If that run was red, open the PR and do not merge. Delete the snapshot branch afterwards, never `prod`.
3. `deploy`, only if `ci` is green and the backup PR was merged (`deploy_needs_backup: true`).

Guards that keep the copy from being lost:
- Never open the backup PR from `prod` itself: a moving head means a release that lands first replaces the copy. A snapshot branch cut at the old SHA cannot move.
- Required check `rollback-ready` on pull requests into prod: tree of `origin/<rollback>` equals tree of `origin/prod` (compare trees, merge commits make SHAs differ); failure text names the manual order. Re-evaluate at merge time through `merge_group` when a merge queue exists, or require the branch to be up to date.
- A pull request into the rollback branch runs a trivial `gate`: head is the snapshot, its SHA equals the prod SHA named in the PR body, its tree matches. No tests.
- No workflow deploys on a push to the rollback branch.
- Requires the repository setting "Allow GitHub Actions to create and approve pull requests". If it is off, report it and generate the manual order instead.
- Expected branch protection (compare with `gh api repos/$R/branches/<b>/protection`, report drift, never change it): no direct push, no force push, merge commits only, `gate` required, prod and rollback not deletable, `enforce_admins` on for both.
