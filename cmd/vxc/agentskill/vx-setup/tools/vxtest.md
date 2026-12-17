# vxtest: only the test runner

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md` (when you were handed only this file, its grandparent folder). Every path below is relative to it; scripts are in `<skill-dir>/bin/`. This module is self-contained: load nothing else unless it names the file.

Ownership: the vxtest binary, `.vxtest.yml` (or the `test:` section of `vxc.yml`), the test command and the vxtest result cache. Never touch lint, format, sharding, matrices or test source.

Flags and behaviour: `references/tools.md` section 4. vxtest is the person's choice: install it only because they ticked it. Promise no speedup.

## Fast path

1. **Install the one binary.** First `command -v vxtest` and `vxtest -version`: an existing binary is the user's; ask whether to keep it or install the pinned one beside it, and ask for the directory (no default). Then `<skill-dir>/bin/fetch-vxc-binary vxtest <dir>`; it installs the commit pinned in `references/pins.env` by `go install` through the Go module proxy (a clone build at that commit when a sibling module is not tagged) and prints the resolved pseudo-version or revision, which goes into the report (it refuses to overwrite without `-f`). Emit only flags that `vxtest -h` of this binary prints.
2. **Inventory** how tests run today: the exact `go test` line (flags `-race`, `-count`, `-tags`, `-short`, `-p`), where it lives (Makefile, workflow), and the matrix around it.
3. **Scope.** Ask the user which packages count: `./...`, or a list. Read `tests/audit.md` section D for tests that need Docker or network and fail offline: exclude those packages from a benchmark scope unless the user confirms the environment has them. A baseline that fails is not benchmarked.
4. **Dry run with a real base.** Check `git rev-parse --is-shallow-repository` (shallow: deepen the fetch, else the base is missing) and that `origin/<base>` differs from `HEAD` (on the trunk itself the diff is empty: use `-since <rev>`). Commit or git-ignore generated files such as `.vxlint.yml` first: an untracked file counts as a change, and with `-outside all` it selects every package. Then `vxtest -dry-run -explain -base origin/<base> -outside all`. It prints `vxtest: N of M packages selected against <rev>`; `every package` or `fallback` means the base was missing or shallow: report a full run. Always pass the base (the default is `origin/main`).
5. **Parity** on one recent range, with packages before `--`: `vxtest -all -cache "$(mktemp -d)" <packages> -- -count=1 <other go test flags>` against `go test -count=1 <flags> <packages>`; the sets of failing tests must be equal. A complete example:

   ```sh
   vxtest -all -cpus 4 -procs 4 -cache "$(mktemp -d)" ./dive/... ./internal/... -- -count=1
   go test -p 4 -count=1 ./dive/... ./internal/...
   ```

   Packages after `--` are read as go test flags: vxtest then warns "a go test flag the result cache does not support" and runs plain `go test`. `-no-cache` means plain `go test`, so give vxtest an empty `-cache` dir for a parity run. State the sample size (one range proves little).
6. **Equal work, always.** `go test <packages>` against `vxtest -all <packages>` runs the same package set. The selection (`-base`, `-since`) runs fewer: report it as its own step, "selected N of M packages". When a benchmark was asked for, pass `vx-bench run --work "<package list>"`; the report refuses arms whose sets differ.
7. **Wire it** on a branch:
   - pull requests: `vxtest -base origin/<base> -outside all -cpus <n> -memory <G> -procs <p> -cache "$CACHE/vxtest" <packages> -- <go test flags>`
   - full runs (protected branches, nightly): `go test -count=1 <flags> <packages>`
   - never `-shard` in a CI matrix (the cost book is per machine, with no completeness check); a matrix is vtc's job.
   - the old command stays reachable by `workflow_dispatch` as the fallback.
8. **Caps:** pass `-cpus`, `-memory`, `-procs` explicitly; `-memory auto` reads host memory, not the cgroup.
9. **Large repositories only, and only when the person wants CI or test time cut.** On a small or medium repository stop at step 8 and keep every default; do not mention the flags below. On a large one the levers are `-split=auto` for a package that holds up the run (it splits only a package that passed whole with the same sources, flags, files and variables; a package with a `TestMain`, one that writes over a path it reads, or one that failed split and passed whole stays whole; add `-split-report <file>` and read what was split), `-build scheduled`, `-overlap`, `VXTEST_SHARE_LINK=auto` (only with `-build scheduled`, 40 or more test binaries, linux/amd64, no `-race` or `-cover`), and a `-remote` cache; each is described in `references/tools.md` section 4 and offered one at a time with its risk. Across machines the job is vtc's (`tools/vtc.md`).

## Mode additions

| Mode | Add |
|---|---|
| explained | show the `-explain` table: why each package was selected; say what over-approximation means |
| evaluate | `bench/bench.md` step `test`: the old command against vxtest on pull-request-shaped edits, cold and hot, n of at least 3 |

## Known gaps to tell the user

- vxtest keeps the test binaries it builds in a store under `GOCACHE`, limited to 4 GiB; over the limit it trims the store to three quarters. The limit does not apply to Go's own build cache.

- Selection is safe by over-approximation on its documented model; tests that spawn processes, compute paths at init or read outside the repository can be missed.
- `-granularity test`, `-ignore` and `-vet auto` trade safety for speed: only when asked.
- CPU can rise while wall stays equal.
- Large repositories only: the first `-build scheduled` run takes compiled packages and vet results from Go's own build cache when `go test` left them there (a cold benchmark empties `GOCACHE` on both arms, `bench/bench.md`); on linux/amd64 it patches the test binary of an edited package instead of linking it again, and `VXTEST_PATCH_LINK=off` turns that off.

## Done when

- [ ] The install line names the pinned commit (`vxtest -version` prints its pseudo-version), and `vxtest -h` was read from the pinned binary and every emitted flag is in it.
- [ ] A dry run printed `N of M packages selected` with an explicit base.
- [ ] The parity check ran and its sample size is stated.
- [ ] Only the test command changed; the old command is still reachable.

## Anti-patterns

| Anti-pattern | Fix |
|---|---|
| `vxtest -all -no-cache` as a parity run | it is plain `go test`; give vxtest an empty `-cache` dir |
| Default base `origin/main` on a repo whose trunk is `dev` | pass `-base origin/<trunk>` |
| Treating a silent full run as a selection | parse the selected line, report the fallback |
| `-shard i/n` in a matrix | use vtc plan, test and check |
| `-build scheduled`, `-overlap`, `-split` on a small or medium repository | keep the defaults |
