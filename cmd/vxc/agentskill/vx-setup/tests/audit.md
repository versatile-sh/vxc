# tests: classify, audit, define the path

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md` (when you were handed only this file, its grandparent folder). Every path below is relative to it; scripts are in `<skill-dir>/bin/`. This module is self-contained: load nothing else unless it names the file.

Ownership: it reads test code and writes a report. It changes test source only in a separate pull request the user can review, never in the tool-install pull requests.

Tool: `go run <skill-dir>/bin/test-audit/main.go [-json events.json] [-big 60] <repo>` (standard library only). It parses every `_test.go` with `go/ast`; it runs no test.

## Procedure

1. **Static audit.** Run `test-audit`. It prints: top-level tests by class, build tags, `testing.Short()` use, tests without `t.Parallel()`, and five lists, A to E below.
2. **Measured times (optional, recommended).** Run the suite once the way CI does and keep `go test -json ./... > events.json`; give it to `-json`. Without times, lists A and B rank by lines and subtest count and say so. Cap local load at 80 percent of the cores.
3. **Read the lists:**

   | List | Meaning | Action |
   |---|---|---|
   | A. big, no subtests | a test of at least 60 lines or 5 s with no `t.Run` | vtc cuts a dominant test only by its first-level subtests (merged as vtc#575, in the pinned vtc; vtc's `dominant-test` hint says "split it into parallel subtests or cut it by case"): cut by case where the cases are independent |
   | B. subtests run serially | `t.Run` cases with no `t.Parallel()` | candidates for parallel subtests, after checking shared state |
   | C. small serial unit tests | fewer than 60 lines, no `t.Parallel()` | parallelize only where a package has many or each waits; measure first |
   | D. needs Docker or network | a Docker string or import, `net.Dial*`, `http.Get` | these fail offline: the user picks the scope, and a benchmark leaves them out unless the environment has them |
   | E. shared setup | `TestMain`, `sync.Once`, package vars from a call | a `TestMain` package runs whole; shared setup is paid again by every extra process |

4. **Scope.** Show list D and ask the user which packages the measurement and the path cover. Run `go test` once on that scope: a baseline that fails is fixed or narrowed first.
5. **Check each candidate before proposing it.** For parallel candidates: no writes to package variables, no `os.Setenv` or `Chdir` (the audit marks these as blocked), no fixed ports or shared files, no global state in fakes. For subtest cuts: each case independent of the previous one.
5a. **Long tests break sharding.** A shard cannot be shorter than its longest unit. Any test longer than half the target shard wall, or any shard more than 2x the median (from vtc's plan line or a real run), sends its slowest tests to list A or B: cut them by independent case or run them in parallel; inside one machine, `vxtest -split=auto` runs a long package's tests in several processes without code changes (`tools/vxtest.md` step 9). After the cut, every test and subtest name still runs exactly once (`vtc check`, and the `go test -json` names before and after).
6. **Define the optimal path** as a table: tier (unit, integration, e2e) | when it runs (every pull request, protected branch, nightly) | tool (vxtest selection, vtc shards, plain `go test -short`) | why. Use the sizes you measured. Integration and e2e tests behind a tag or `-short` stay off the pull-request path unless the user says otherwise.
7. **Run the path locally** with `bench/bench.md`, and show where the time goes (slowest packages and tests from `events.json`).
8. **Code changes go to their own pull request:** one concern per commit (subtest cuts; `t.Parallel()`), at most two commits, tests green before and after, same test set (compare the `go test -json` test names before and after: every test and subtest still runs once). Title says "tests: ..." and links the audit; it does not mix with the install pull requests.

## Done when

- [ ] The audit output and, if given, the times are in the report.
- [ ] Every proposed `t.Parallel()` has a shared-state check noted.
- [ ] The path table exists and was run once.
- [ ] Test source changes are in a separate pull request, or "none proposed" is stated.

## Anti-patterns

| Anti-pattern | Fix |
|---|---|
| `t.Parallel()` everywhere "for speed" | only where measured and state-free |
| Splitting a test into subtests that share a mutable fixture | keep it whole or isolate the fixture |
| Moving slow tests to a tag and dropping them from CI | name where they run instead (nightly, protected branch) |
