# Section 2.1: behaviour of each tool you must write around

Part of the pipeline module. Section numbers match the hard rules and cross-references of `pipeline/fitter.md`.

### 2.1 Behaviour you must write around

**vxc lint / fmt**
- `vxc lint -typed none` is syntax-only (FAST); `-typed all` or the `typed:` list in `vxc.yml` is the typed tier; `-cache-dir` sets the cache; `-workers` defaults to all cores. Never `-daemon` in CI. Never `only-new-issues` / `-new-from-merge-base` on staging, prod or FULL.
- vxlint delegates to a real golangci-lint when a `.golangci.*` exists (`-delegate=false` turns it off) and, with no config at all, runs golangci's default set, not vxc's rules. "No golangci-lint" therefore means: remove `.golangci*.yml`, give vxc its own `vxc.yml` (`lint:` section), and report the linters lost. Run `vxc migrate` in a scratch copy first; coverage is 57 native, 57 hosted, 1 partial of 115, `swaggo` formatter missing, `testifylint` partial, no fixer. Never delete `.golangci.*` while an enabled linter is missing or partial without the user's accepted loss list (`tools/vxlint.md` produces it).
- `vxc fmt -check .` in CI, never `-w`.

**vxc test (vxtest)**
- `-base` defaults to `origin/main`: always pass `-base origin/<base>` or `-since <sha>`. `-outside` defaults to `none`: pass `-outside all` so a changed non-Go file outside every package (testdata, SQL, embeds) runs everything.
- A missing base or shallow clone silently runs every package and only prints a warning on stderr. Parse the `vxtest: N of M packages selected` line and the warning: treat a fallback as FULL, report it, and in FAST fail with "rerun as selective".
- `-memory auto` reads host memory, not the cgroup, and `-cpus` defaults to every core: always pass `-cpus`, `-memory`, `-procs`. Do not use `-nice`.
- `-shard i/n` (1-based) partitions from a per-machine cost book with no frozen plan and no completeness check: **never in a matrix**. Allowed only inside one job on one machine.
- Safe by over-approximation on its documented model; known unsafe cases (subprocess, computed paths at init, anything outside the repository) remain. `-granularity test`, `-ignore` and `-vet auto` trade safety for speed: only when the profile asks.

**vtc**
- Commands used: `plan <step> --shards n [--affected --base <ref> --force-selection] [--times <file>] [--out <file>] --json`, `test --shard i [--workers n]`, `check <plan> <records...>`, `times merge <files...> --out <file>`, `jest run|check|times`, `playwright plan|test|check`, `shadow`, `compare`, `verify`, `run --cpus --mem`. It needs a `shinsoku.yml` with a split `go test` step.
- Matrix flow is the only cross-machine shard flow with an exactly-once proof: `plan --shards` (frozen plan with tree hash, flags, toolchain) then `test --shard` per matrix leg, then `times merge`, then `check`. `check` fails on a unit that ran in no shard or two, or on a record from another tree, flags or toolchain.
- "Trusted directly, no shadow phase" is `--force-selection` (recorded in the report as forced). Without it `--affected` runs a step whole until `shadow` has earned trust. A fresh clone, including a runner, starts with no trust. Never call bare `run` in CI: it narrows to "changed since the last pass on this machine".
- Budgets: `--cpus` and `--mem` exist on `run`; `test --shard` has `--workers` and no memory flag, so cap it with `GOMAXPROCS` and `GOMEMLIMIT`. It refuses `-p` inside `GOFLAGS`. `GOFLAGS`, `CGO_ENABLED`, Go version and the vtc build must be identical in the plan job and every shard. vtc does not read the systemd cgroup (`doctor` reports "no limit"): never rely on detection.
- Timings live in `.shinsoku/times.json`, which `actions/checkout`'s `git clean -ffdx` deletes. Pass `--times` and `--out` a path outside the workspace (section 6).
- Index base: vtc go and playwright shards are 0-based; vtc jest, vxtest, Vitest and Jest are 1-based. Generate the matrix from one source (the plan JSON) and assert `count(records) == n`.
- No Vitest support at all. Jest and Playwright sharding exist but are unproven in a real matrix. "No large real project has run it in parallel yet": say so in the report.

**Node (no versatile lint or format tool exists)**
- Lint, format and typecheck stay with the repository's own tools. Do not invent a versatile web linter.
- Vitest: `--changed <base-sha>` for selection, `--shard=i/n` (1-based, count-balanced, not time-balanced) with `--reporter=blob` and `vitest --merge-reports`. Native sharding has no exactly-once proof: add a repository-owned check (the list of test files from `vitest list` against the union of the shard reports) or state the gap. `--changed` widens on a config change and needs history. `--passWithNoTests` only when `resolve` proved the diff touched no source file.
