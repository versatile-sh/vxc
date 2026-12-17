# vxlint: only the linter

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md` (when you were handed only this file, its grandparent folder). Every path below is relative to it; scripts are in `<skill-dir>/bin/`. This module is self-contained: load nothing else unless it names the file.

Ownership: the vxlint binary, `.vxlint.yml` (or the `lint:` section of `vxc.yml`), and the lint step of CI and local task files. Never touch formatting, tests, other CI steps or other tools' configs.

Flags and behaviour: `references/tools.md` sections 2 and 6. Quote no figures.

## Fast path

1. **Install the one binary.** First run `command -v vxlint` and `vxlint -version`: an existing binary is the user's, so report its path and version and ask whether to keep it or install the pinned one beside it. Ask for the install directory (there is no default). Then `<skill-dir>/bin/fetch-vxc-binary vxlint <dir>`; it installs the commit pinned in `references/pins.env` by `go install` through the Go module proxy (a clone build at that commit when a sibling module is not tagged) and prints the resolved pseudo-version or revision, which goes into the report; it refuses to overwrite an existing file unless `-f`. Run `<dir>/vxlint -version` and `-h`. Call it by that path, or put `<dir>` first on `PATH` for the session: an older vxlint elsewhere on `PATH` would otherwise run instead.
   The `go vet ./...` equivalent is `vxlint -rules none -typed govet -j <cpus> .` (`-rules none` drops the house rules, `-typed govet` is the vet engine); the `golangci-lint run` equivalent is `vxlint -j <cpus> .` over the same `.golangci.yml`. For a before and after, use the pair as the two arms of `bench/bench.md` step `lint` (or a `vet` step).
2. **Inventory** every linter that runs today: `.golangci.*`, `staticcheck.conf`, `revive.toml`, `go vet` calls, and the lint lines of the Makefile, task files, hooks and workflows. None found: say "no lint step to migrate" and stop.
3. **Coverage table:** `python3 -I <skill-dir>/bin/lint-coverage --vxlint <vxlint> <repo>` (add `--with-formatters` only when vxfmt is picked: formatter settings belong to vxfmt and are hidden otherwise, never shown as a lint loss). No golangci-lint config (only `go vet` or staticcheck in CI): add `--linters govet,staticcheck` from the `legacy_lint` of `vx-detect`. It runs `vxlint migrate -format json` (prints, writes nothing) and joins each enabled linter with the coverage list. Exit 3 means a loss list exists. With `--linters` it also prints a suggested command (`-rules none -typed ...`) and adds `unused` when staticcheck is listed: the staticcheck binary reports U1000 and vxlint needs `unused` for it.
4. **Loss list.** Show every row marked LOSS plus every `partial` and `missing` row, with its note. Ask: accept, or keep that linter running? Delegation (`-delegate`, on by default while a `.golangci.*` exists) runs golangci-lint for linters vxlint lacks, so CI then still needs golangci-lint installed. Options:
   - keep delegation: nothing is lost, the golangci-lint install and its time stay;
   - `-delegate=false`: no golangci-lint run, and the delegated linters are listed as the accepted loss.
5. **Parity on this tree.** Get the old linter without installing it globally, at the version CI uses (read it from the workflow, the Makefile or the repository's tool manager file such as `.binny.yaml`, `mise.toml` or `tools.go`; `mise exec` installs into the user's mise store, so say so or use `go install` into a scratch `GOBIN`; an old linter built for an older Go can fail on a newer toolchain with `export data version ... is greater than maximum supported`: run it with `GOTOOLCHAIN=go<the go directive of go.mod>`): `mise exec golangci-lint@<version> -- golangci-lint run`, or `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v<version> run`. Run it and `vxlint` once each with the same flags and compare the findings as sets of `file:line:col` (the wording differs between the tools, the position does not). A clean tree proves little, so also seed findings in a separate throwaway package that compiles on its own, for example `internal/vxseed/seed.go` with an unused function and an ineffectual assignment; check both tools report it, then delete the package. Print "only old", "only new", "both". Differences are shown, never hidden. golangci-lint merges two findings on one line (`uniq-by-line`, on by default) and so does vxlint: when the old setup is separate tools (`go vet` plus staticcheck), run vxlint with `-uniq-by-line=false` or one of two findings on the same line looks lost (seen on a printf misuse: `go vet` 6:14 and SA5009 6:13, one finding by default, both with the flag).
6. **Wire it** on a branch: `vxlint migrate -write <repo>` (writes `.vxlint.yml`; `-vxc` writes a `vxc.yml` section instead; the original config stays). Commit or git-ignore `.vxlint.yml` before any vxtest run that uses `-outside all`, since an untracked file counts as a change. Then replace only the lint command, mapping every flag of the old command with `references/golangci-flags.md`: a flag vxlint rejects (`flag --tests of golangci-lint is not supported`) becomes a config key or a different option, and the user is told what changes in scope. No golangci config: the CI line is the suggested command of step 3 (`vxlint -rules none -typed govet,staticcheck,unused -uniq-by-line=false .`); without `-rules none` vxlint also runs its own house rules and reports findings the old setup never had (77 on a clean library). With a config: `vxlint -typed <list from config> -cache-dir "$CACHE/vxlint" -workers <cpus> .` (`-typed none` is the syntax tier only; a measured run keeps `$CACHE` under a directory `vx-bench` cleans). Keep the old config file in place.
7. **Remove the old config only after the user accepted the loss list in their own words.** Record it in the pull request. A `.golangci.*` that still has a `formatters:` section, or a `golangci-lint fmt` call, belongs to the format step: keep the file (or delete only its `linters:` part) unless `tools/vxfmt.md` is ticked too. Never break a step of a tool that was not ticked.

## Explained and evaluate additions

| Mode | Add |
|---|---|
| explained | say what each flag does, show the migrate report in full (`vxc migrate -v` if vxc is installed), explain native against hosted |
| evaluate | `bench/bench.md` step `lint`: old command and `vxlint`, cold and hot, n of at least 3; compare findings first, then time |

## Pipeline notes (for `pipeline/fitter.md`)

- Never `-daemon` in CI. Never `-new-from-merge-base` on protected branches or full runs.
- Cache `-cache-dir` per `pipeline/references/discovery.md`, section 5. Remote cache (`-remote-cache`) only from trusted runs, read-only for pull requests.
- `-format github` gives Actions annotations; `-format sarif` goes to code scanning.
- Linter missing from the coverage list and not delegated is a loss: it needs the user's yes, even if the new run is green.

## Done when

- [ ] The install line names the pinned commit, and `vxlint -version` ran (`vxlint -version` and `vxlint version` both work; a clone build prints `(devel)`).
- [ ] The coverage table and the loss list were shown and answered.
- [ ] The parity diff was shown.
- [ ] Only lint files changed (`git diff --stat`).
- [ ] Old config removed only with a recorded yes; otherwise kept.

## Anti-patterns

| Anti-pattern | Fix |
|---|---|
| Treating "no findings" as parity | compare finding sets against the old linter on the same tree |
| Removing `.golangci.yml` with `-delegate` still needed | keep golangci-lint installed or accept the listed loss |
| Assuming the old fixer is covered | `vxlint -fix` applies suggested fixes and configured formatters; read `vxlint -h` and compare with what `golangci-lint run --fix` did before dropping it |
