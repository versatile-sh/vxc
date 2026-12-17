# bench: before and after, cold and hot

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md` (when you were handed only this file, its grandparent folder). Every path below is relative to it; scripts are in `<skill-dir>/bin/`. This module is self-contained: load nothing else unless it names the file.

Run this only when the person asked for numbers, after the quick evaluation of easy wins (`SKILL.md` step 7) and only if they want to go deeper. Never offer it as a way to show gains.

Tool: `python3 -I <skill-dir>/bin/vx-bench` (subcommands `run`, `ci`, `report`; `vx-bench -h`). Results go to one JSON-lines file; keep it outside the repository.

## Definitions (identical on both arms)

| Term | Meaning |
|---|---|
| arm | `before` (today's commands) or `after` (the versatile tools) |
| step | one named command: `lint`, `fmt`, `build`, `test`, `test-sharded`, or `workflow` |
| cold | empty `GOCACHE`, for Jest an isolated `--cacheDirectory=<dir>` on both arms listed in `--clean` (the default `/tmp/jest_*` is shared with other jobs), empty user cache directory (vxc and vxtest caches), empty `VXFMT_CACHE`, extra paths removed (`--clean .vtc`); `GOMODCACHE` kept so downloads are not timed |
| hot | the next run, with the caches the cold run just filled and nothing cleared |
| n | at least 3 repetitions of cold then hot; the table shows the median |

Only equal states are compared: cold with cold, hot with hot. A hot run of one arm against a cold run of the other is a defect of the measurement, not a result.

## Local procedure

0. Check `uptime` against `nproc`. Above half the cores of load, `vx-bench run` stops: wait and look again; if the machine stays busy and the user still wants numbers, pass `--max-load <n>` once (no higher than twice the cores) and say every figure is noisy (the report marks them `~` and the cost gate is not a formal result). Pick the scope with the user first: the package set is the same on both arms, tests that need Docker or network are out unless confirmed, and a command that fails twice in a row stops the run (a broken baseline is not benchmarked).
1. Cap load: `--cpus` at no more than 80 percent of the cores, or the thread limit the user set; one measurement at a time; close builds. Say the machine, Go version and tool versions in the report.
2. Warm the dependency cache once: `go mod download` for Go, `npm ci` (or `npm install --no-package-lock` with no lockfile) for JS.
3. Pass `--work "<package set>"` on every run; the report refuses arms with different work. A selected subset is its own step name (`test-selected`), never the `test` step. For each step and arm: `vx-bench run --arm before --step test --n 3 --repo <dir> --out <file> -- <the exact command>`; repeat with `--arm after` and the new command. Several legacy commands form one arm: wrap them in one script (`sh script.sh`) so both arms are one command each. `--clean` takes one path per flag: repeat it. Add `--clean <path>` for each state directory the tool keeps in the repository, and an explicit `-cache-dir` or `-cache` of the measured command MUST be listed in `--clean`, or the second cold run is warm (seen: vxtest cold 27.4 s then 4.5 s with a kept `-cache`; the noise marker caught it). A linter that exits 1 on findings needs `--ok-exit 0,1`. Local cold runs are Linux only.
4. `vx-bench report --out <file> --before before --after after [--rate <USD per runner minute>]`.

## CI procedure (a branch of the user's Actions)

1. Branch from the trunk. The `before` workflow is the unmodified one; the `after` workflow differs only by the ticked tools.
2. The salt is an input that enters every cache key and leads every `restore-keys` prefix, so an older entry cannot restore. Cold: three dispatches, each with its own new salt. Hot: three dispatches that reuse the salt of a cold run that finished. The measurement branch must be allowed to save caches (the fitter saves only from protected branches: add the branch for the measurement or save in the cold run explicitly), otherwise "hot" is a second cold run: check the cache step logs say "restored". Never delete the repository's real caches.
3. Collect: `vx-bench ci --arm before --step workflow --state cold --runs <id,id,id> --repo <owner/name> --out <file>`; repeat for hot and for `after`. Only successful runs count. It records wall and runner minutes, each job rounded up to the minute as GitHub bills.
4. Self-hosted runners bill no minutes: report wall and queue separately; queue time comes from `startedAt - createdAt` of `gh run list`.
5. Peak memory and CPU are not exposed by Actions: take them from the local runs, labelled local.

## Reading the table

| Column | Rule |
|---|---|
| wall s | median before -> after; the gain column is before over after |
| cpu s | user plus system, local only |
| runner min | local: wall in minutes; CI: billed minutes |
| peak MB | largest resident set of the command and its children |
| exit code 4 | a step state has failed runs, fewer than 3 usable runs, no usable run on a side, or the arms exited differently: not a result, fix the run |
| `~` after a step | noisy: runs spread by more than 25 percent of the median in an arm; it never fires the cost gate and its gain is not a result; rerun on an idle machine |
| exit code 3 (the cost gate: SKILL rule 3 of `vx-setup` and `pipeline/references/discovery.md` section 3) | the after arm raised runner minutes, CPU or peak memory by more than 2 percent in some step and state: run the cost gate before any apply |

"No significant change" is a result. State n, the machine, and "local" or "CI" on every figure. Do not quote a README number in place of a measured one.

## Done when

- [ ] Each arm has at least 3 cold and 3 hot records per step.
- [ ] The report compares equal states only and shows wall, CPU, runner minutes and peak memory.
- [ ] Every exit code 3 has a cost-gate answer.
- [ ] The raw JSON-lines file is kept and named in the report.

## Anti-patterns

| Anti-pattern | Fix |
|---|---|
| One run per arm | n of at least 3, medians |
| Comparing a restored-cache run to an empty-cache run | same cache state on both sides |
| Timing with other builds running | one measurement at a time, load capped |
| Reading CI minutes from the stopwatch | billed minutes with each job rounded up |
