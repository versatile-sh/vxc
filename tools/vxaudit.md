# vxaudit: coming

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md` (when you were handed only this file, its grandparent folder). Every path below is relative to it; scripts are in `<skill-dir>/bin/`. This module is self-contained: load nothing else unless it names the file.

State today (verified 2026-12-14): no public repository, no release, no install path. The source exists only on private branches, not on a public tree and not on the private main. Nothing here can be installed or verified.

## What to do

1. Tell the user: vxaudit is coming; there is nothing to install yet and no number to quote.
2. Describe it only by its own usage text: it finds bad Go tests, smells in their code and, with a mutate option, tests that cannot catch a fault.
3. Never invent a flag, an install command or a gain.
4. Offer the available alternative inside the suite: `tests/audit.md` audits test classification, subtests and parallel candidates by static analysis.
5. Record the interest in the report ("vxaudit ticked, not installed: not public") so it can be revisited when a release exists. Revisit by checking `gh release list -R versatile-sh/vxc` and the vxc README tool table, then re-verify `--help` before writing install steps.

## Done when

- [ ] The user was told it is not installable today.
- [ ] No file in the repository changed.
