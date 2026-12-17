# vtc: only the test orchestrator

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md` (when you were handed only this file, its grandparent folder). Every path below is relative to it; scripts are in `<skill-dir>/bin/`. This module is self-contained: load nothing else unless it names the file.

Ownership: the vtc binary, `vtc.yml`, and the plan, shard and check jobs of the test workflow. Never touch lint, format, test source or the vxtest setup.

Flags and behaviour: `references/tools.md` section 5; Jest and Playwright: `references/js-suites.md`. vtc is the person's choice: install it only because they ticked it. Suites: Go is this file; a Jest or Playwright suite is step 2 below, which sends you to `references/js-suites.md` (read it right after step 1). `$TOOLS` below is the install directory the user chose. vtc has no GitHub release and is installed at a pinned commit; no large real project has run it in parallel yet. Say so. `versatile-sh/shinsoku` is a different program: never install it here.

## Fast path

1. **Install the pinned commit:** `<skill-dir>/bin/fetch-vxc-binary vtc "$TOOLS/vtc-<sha12>"` installs `VTC_SHA` of `references/pins.env` with `go install` through the module proxy (a clone build when that fails; Go 1.27.3 or later) and prints the resolved pseudo-version. `vtc version` prints `commit unknown` after `go install`: the install line, or `go version -m <binary>`, is the proof. A clone build at that sha prints the commit itself (`git clone`, `git checkout <sha>`, `go build -o "$TOOLS/vtc-<sha12>/vtc" ./cmd/vtc`). Keep it off the front of `PATH`: the subcommands print `vtc`.
2. **Pick the suite.** Run `vx-detect`: Go tests go on with this file; a `js` entry with Jest or Playwright goes to `references/js-suites.md` (its own plan, check and times commands; same cost gate and proof). Several suites are set up one at a time.
3. **Decide whether sharding can pay.** Needs a test step of at least about 2 minutes serial and a runner count above 1. Run `tests/audit.md` first when there are dominant tests (`dominant-test` in vtc's `profile` output). Below about 60 s per shard, report "not worth it" and stop.
4. **Engine isolation (Go only).** vtc runs the vxtest engine by default: shards use a `vxtest` binary found on `PATH`, and an unsplit warm `go test` step runs the engine inside vtc. When the user did not tick vxtest, set `VTC_ENGINE=go` in the job so only sharding changes. When vxtest is ticked, vtc's engine call is `vxtest ... -build go`: check that `vxtest -h` of the installed binary lists `-build`, else the shards fall back to `go test`.
5. **Config (Go):** `vtc init`, or write a `vtc.yml` whose test step has `split: {by: gotest, shards: <n>, tests: true, flags: "<the go test flags of today>"}`. Run `vtc config check` to validate. Check the flags of every command with `vtc help <command>`.
6. **Workflow (Go):** start from the model `examples/workflows/go-matrix.yml` of the pinned vtc commit: `plan` job (`vtc plan <task> --shards n`), a `shard` matrix (`vtc test --shard <i>`), a `check` job (`vtc check <plan> <record dir>...`, with every shard's `.vtc/shards/<i>` downloaded, then `times merge`); the `run` of the test step must be `go test <flags> ./...` or the config is refused. Hard requirements:
   - `GOFLAGS`, Go version, `CGO_ENABLED` and the vtc build identical in plan and every shard; shard index is 0-based;
   - times file outside the workspace (checkout cleans `.vtc`);
   - `fail-fast: false`; `check` runs with `if: !cancelled()`; a red or missing check makes the test gate red;
   - the old unsharded test job stays reachable by `workflow_dispatch`.
7. **Cost gate (mandatory, before writing the workflow).** Show: legs, median serial minutes, expected per-leg minutes, runner minutes before and after, runner size. Sharding repays compile and link on every leg, so runner minutes usually rise while wall falls. Wait for a yes.
8. **Shard balance (Go), on every plan you write and after the first real run.** One wrong time in the times file fixes the plan for every run that reads it (vxc#704: a seed entry of 48 min for a package that takes 0.5 s kept a 32-min package whole in one shard, so one shard ran 31 min while the others took 1 to 4 min).
   - **Times are data with an age.** A committed seed is refreshed from a recent successful full run, never hand-edited, and carries the date and run id it came from. The per-run times cache is keyed per gate and per test flags (`race` on and off are separate keys), and pull-request runs restore it too, else they plan from the seed alone. An entry that a newer sample contradicts by more than 10x is replaced, not averaged.
   - **Read the plan line of every shard** (`shard N  1 unit, estimate ...`). Flag any shard whose estimate is more than 2x the median shard estimate, and any shard that holds one unit alone. Then compare with the real run: a shard whose wall is more than 2x the median wall gets the same flag.
   - **For each flagged shard, list the slowest tests of its packages** (`go test -json` times, or vtc's `profile` with its `dominant-test` hint), then follow `tests/audit.md`: cut by first-level subtests where the cases are independent, or parallelize what is free of shared state. A unit that cannot be cut is named in the report with its time, and the other shards stay balanced around it.
   - **After any cut, prove exactly once:** `vtc check` passes, and every test and subtest name of a serial `go test -json` run appears exactly once across the shard records.
9. **Prove (Go):** `vtc compare` prints SAME per step against a serial reference run; `vtc check` passes; record the exactly-once result.

## Mode additions

| Mode | Add |
|---|---|
| explained | draw the plan: units, shards, estimated times; explain what `check` proves |
| evaluate | `bench/bench.md` steps `test` (serial) and `test-sharded` (workflow wall and billed runner minutes, from `vx-bench ci`), cold and hot, n of at least 3, only when the person asked for a benchmark |

## Known limits to say

- Pinned by commit; history was rewritten once (2026-12-08).
- A test without subtests stays whole in a shard; a unit is cut only by its first-level subtests.
- Kept test binaries (`binaries: reuse`) are vtc's own store in `.vxc/vtc/testbin`, separate from vxtest's: capped by `VTC_TESTBIN_MAX_SIZE` (default 10 GiB), unused stores expire after 7 days. Neither limit applies to Go's own `GOCACHE`.
- `go test` coverage shards stay on `go test`; Windows has no TUI.

## Done when

- [ ] The install line names the pinned commit (`vtc version` itself prints `commit unknown` after `go install`).
- [ ] `vtc config check` passes and every emitted flag came from `vtc help`.
- [ ] The cost gate was answered with numbers.
- [ ] `compare` printed SAME and `check` passed on one real run.
- [ ] Without a vxtest tick, `VTC_ENGINE=go` is set.
- [ ] No shard estimate or wall is more than 2x the median, or the report names the unit that cannot be cut and its time.
- [ ] The times seed has a date and a source run; the times cache key names the gate and the flags, and pull-request runs restore it.

## Anti-patterns

| Anti-pattern | Fix |
|---|---|
| Hand-written shard list | generate the matrix from the plan JSON |
| Trusting `vtc version` after `go install` | it prints `commit unknown`; read the install line or `go version -m` |
| Bare `vtc run` in CI | it narrows to what changed on this machine; use plan, test, check |
| Adding shards to a 90 s test step | not worth the minutes; keep it serial |
| A times seed committed once and never refreshed | refresh it from a recent full run; one stale entry fixes the slowest shard (vxc#704) |
| One times cache for every gate and flag set | key it per gate and per flags; let pull-request runs restore it |
| Adding shards while one shard is 10x the others | find the unit that holds it, cut or parallelize its slowest tests |
