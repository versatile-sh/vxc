# Jest and Playwright suites with vtc

Every flag here was read from `vtc help <command>` of a build of vtc main (6907a31, 2026-12-14) and the commands were run on the two example projects of that tree (`examples/jest`, `examples/playwright`). Build vtc as in the SKILL, then run `vtc help jest` and `vtc help playwright` again on your pinned commit: a flag missing there is not emitted. The command is still `shinsoku`.

## Detect

`python3 -I <skill-dir>/bin/vx-detect <repo>` prints a `js` list: one entry per `package.json` (root and workspaces, three levels deep) with the runners found (`jest`, `playwright`, `vitest`), the config files, the number of test files, the `test` script and the lockfile. Show it to the user and ask which suite counts. One suite, one runner, one decision: a monorepo with Jest in one package and Playwright in another gets two separate setups.

| Runner | vtc command | What it does |
|---|---|---|
| Jest | `jest run`, `jest check`, `jest times merge` | plans shards by recorded time, runs them, proves every file ran exactly once |
| Playwright | `playwright plan`, `playwright test`, `playwright check`, `playwright times merge` | lists the suite without starting a browser, packs it by recorded time, keeps serial groups whole |
| Vitest | `vitest run [--all] [--base <rev>]` | selection only (files a change reaches); it does not shard |

`lockfile` empty in the detect output means no lockfile is committed: `npm ci` refuses, so install with `npm install --no-package-lock` and say the dependency versions are then not pinned.

## Is sharding worth it

Same rule as Go: the serial test step is at least about 2 minutes and the user has more than one runner. A shard repays the install (`npm ci`) and, for Playwright, the browser start, so measure the serial step first with `bench/bench.md`. Below about 60 s per shard say "not worth it" and stop: one measured serial run (cold and hot) is the whole evidence, and no "after" arm is needed unless the user insists (seen: Jest, 29 files, 8.5 s serial; the sharded arm was slower, 0.47x). Add `.shinsoku/` to `.gitignore` (ask first) once vtc has run in the repository. Ask the user why any runner or concurrency limit exists before proposing more runners.

## Jest

On one machine, shards run at once and are checked:

```sh
vtc jest run --workers 3 --level test -- --ci --maxWorkers=1
```

`--workers k` plans k shards, runs them all, then runs the check. Jest flags go after `--` and must be written `--flag=value` (`--cacheDirectory=/tmp/c`, not `--cacheDirectory /tmp/c`): vtc exits 2 with `"/tmp/c" is not a flag` otherwise. Give each shard Jest's own `--maxWorkers` so k shards do not each start one worker per CPU. `--level file` (default) keeps files whole; `--level test` may cut a file that is heavier than an even share, so its `beforeAll` runs in both parts.

Across CI jobs, every job plans from the same listing and the same times file, so the plans are identical:

```sh
vtc jest run --shard 1/3 --level test --times jest-times.json -- --ci   # jobs 2 and 3 run 2/3 and 3/3
vtc jest check .shinsoku/jest/*                                         # one job after all shards
vtc jest times merge .shinsoku/jest/* --out jest-times.json             # for the next plan
```

Shard indexes are 1-based here. `check` fails with `shard 3 has no record` when a record is missing. Model workflow: `examples/workflows/jest-matrix.yml` of the pinned commit.

## Playwright

```sh
vtc playwright plan e2e --shards 3                      # .shinsoku/playwright-plan.json, <task> is the step id of shinsoku.yml
vtc playwright test --shard 0                           # jobs 1 and 2 run --shard 1 and --shard 2 (0-based here)
vtc playwright check .shinsoku/playwright-plan.json .shinsoku/playwright/*
vtc playwright times merge .shinsoku/playwright/* --out .shinsoku/playwright-times.json
```

`shinsoku.yml` (checked with `vtc config check`):

```yaml
version: 1
gates:
  check:
    steps:
      - id: e2e
        run: npx playwright test
        split:
          by: playwright
          shards: 3
```

With no timings yet, the plan hands the split to Playwright's own `--shard i/n` and says so. Run once, merge the timings, plan again: the shards are then balanced by time (seen: 5, 101 and 13 tests per shard with estimates of 12.0, 11.4 and 11.1 s). A record made for one plan is refused by another (`ran another plan`), so a CI job downloads one plan and every shard uses it. Model workflow: `examples/workflows/playwright-matrix.yml`.

## Runner count, parallelism, caches

| Question | Answer to give |
|---|---|
| How many shards? | the serial minutes divided by the target minutes per shard, rounded up, never more than the number of units; start at 2 or 3 |
| Parallelism inside a shard | Jest: `--maxWorkers` per shard; Playwright: `workers` of its config. Total threads of a local run must stay under the user's cap |
| Caches | npm cache keyed on the lockfile; Playwright browsers (`~/.cache/ms-playwright`) keyed on the Playwright version; the merged times file (outside the workspace, saved by the check job, restored by plan or every shard) |
| Cost gate | before writing a workflow show legs, serial minutes, expected minutes per leg and runner minutes before and after: each leg repays install and browser start, so runner minutes usually rise while wall falls. Wait for a yes |
| Proof | `check` printing `every ... ran exactly once`, the same pass/fail set as the serial run, and a `bench/bench.md` table on equal states |

## Known limits

- Shard lines can print `0 tests` while `check` counts all of them (Playwright's own split without timings); trust `check`.
- Coverage merging and flaky reruns exist (`--cover`, `--flaky` on the Go path); read `vtc help` before promising them for JS.
- vtc is new and has no GitHub release; say so.
