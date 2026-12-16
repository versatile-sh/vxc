# vxfmt: only the formatter

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md` (when you were handed only this file, its grandparent folder). Every path below is relative to it; scripts are in `<skill-dir>/bin/`. This module is self-contained: load nothing else unless it names the file.

Ownership: the vxfmt binary, `.vxfmt.yml` (or the `fmt:` section of `vxc.yml`) and the format step of CI and task files. Never touch lint, tests or other tools.

Facts and sources: `references/tools.md` (rows vxfmt). The only published speed number is a 0.1.0 record on cobra; say it is not re-measured on the pinned commit. `vxfmt version` prints `0.2.0-dev` for a clone build and for the v0.4.0 release.

## Fast path

1. **Install the one binary.** First `command -v vxfmt` and `vxfmt version`: an existing binary is the user's; ask whether to keep it or install the pinned one beside it, and ask for the directory (no default). Then `<skill-dir>/bin/fetch-vxc-binary vxfmt <dir>`; it installs the commit pinned in `references/pins.env` by `go install` through the Go module proxy (a clone build at that commit when a sibling module is not tagged) and prints the resolved pseudo-version or revision, which goes into the report (it refuses to overwrite without `-f`); run `<dir>/vxfmt version` and `-h`.
2. **Inventory** the formatters that run today (Makefile, hooks, workflows, `formatters:` of a `.golangci.*`). Which of gofmt, gofumpt, goimports, gci, golines? Which flags (`-s`, local prefixes, line length)? None: stop. Read the real command, not only the golangci config: `gofmt -l -s .` in a Taskfile with no formatter in `.golangci.*` means `simplify: true`.
3. **Config:** `vxfmt migrate <repo>` prints the config it would write from the golangci-lint formatter settings; `vxfmt migrate -h` lists the flags of the installed binary. Without golangci settings, set `enable:` by hand to exactly the formatters in use, and carry every flag of the old command over (`gofmt -s` is `simplify: true` in `.vxfmt.yml`; `vxfmt migrate` writes `simplify: false` when the golangci config has no formatter). `vxfmt` uses 16 workers by default: pass `-workers <your thread cap>` on a shared machine. With no config at all vxfmt runs plain gofmt.
4. **Parity on this tree** (read-only): list files the old formatter would change, list `vxfmt -l .` (a clean tree proves little: seed a throwaway package with something only the old flags catch, for example `[][]int{[]int{1}}` for `-s`, check both list it, then delete it). Print "only old", "only new", "both". Any difference stops the swap until the user decides; `swaggo` is not covered.
5. **Wire it** on a branch: CI and hooks use `vxfmt -check .` (lists files, exit 1 on a diff), never `-w`; local use `vxfmt -w .`. Replace only the format command.
6. **First application** (`vxfmt -w .`) is a separate commit whose diff is formatting only; if it changes many files, say how many before running it and offer to skip it.

## Mode additions

| Mode | Add |
|---|---|
| explained | explain each formatter in the chain and the cache of files known to be formatted |
| evaluate | `bench/bench.md` step `fmt`: old command and `vxfmt -check .`, cold and hot, n of at least 3 |

## Notes

- `-workers` caps cores; pass it on small or shared runners.
- Cache directory: `VXFMT_CACHE` or `-cache-dir`; keep it outside the workspace in CI, restore everywhere and save from protected branches only.
- `vxfmt lsp` is an editor integration; do not set it up unasked.

## Done when

- [ ] The install line names the pinned commit, and `vxfmt version` ran (it reads `0.2.0-dev`).
- [ ] The parity list was shown and answered.
- [ ] Only the format step and format config changed.
- [ ] The first formatting application, if any, is its own commit.

## Anti-patterns

| Anti-pattern | Fix |
|---|---|
| `vxfmt -w` in CI | `-check` in CI, `-w` only on a developer machine |
| Enabling every formatter | `enable:` exactly what ran before |
