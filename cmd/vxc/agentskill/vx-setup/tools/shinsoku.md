# shinsoku: no module yet

Paths: `<skill-dir>` is the folder that holds `vx-setup/SKILL.md` (when you were handed only this file, its grandparent folder). This module is self-contained: load nothing else unless it names the file.

State today: `versatile-sh/shinsoku` is a task runner with a result cache (a task with `go:` is skipped when its packages did not change). It has no release and this skill has no install procedure for it yet; the procedure is a step of vxc#702.

## What to do

1. Tell the user: shinsoku is listed, its setup module is not written yet; nothing is installed and no number is quoted.
2. Describe it only from its README: tasks run in parallel, a result is cached once agreed, `go:` names the packages a task depends on.
3. Never invent a flag, an install command or a gain.
4. Record it in the report ("shinsoku ticked, not installed: module pending").

## Done when

- [ ] The user was told it is not set up by this skill today.
- [ ] No file in the repository changed.
