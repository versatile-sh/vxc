# vxprof: coming

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md` (when you were handed only this file, its grandparent folder). Every path below is relative to it; scripts are in `<skill-dir>/bin/`. This module is self-contained: load nothing else unless it names the file.

State today (verified 2026-12-14): no public repository, no release, no install path. The source exists only on private branches, not on a public tree and not on the private main. Nothing here can be installed or verified.

## What to do

1. Tell the user: vxprof is coming; there is nothing to install yet and no number to quote.
2. Describe it only by its own usage text: it profiles Go tests one by one, with per-test profiles, exact call probes, benchmark gating, per-test leak checks, PGO merging and an execution trace.
3. Never invent a flag, an install command or a gain.
4. Offer the available alternatives: `go test -json` times through `tests/audit.md` (slow tests and dominant tests), and `vtc profile` when vtc is installed.
5. Record the interest in the report ("vxprof ticked, not installed: not public") and re-check `gh release list -R versatile-sh/vxc` later; re-verify `--help` before writing install steps.

## Done when

- [ ] The user was told it is not installable today.
- [ ] No file in the repository changed.
