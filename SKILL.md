---
name: vx-setup
description: "Entry point to start using the versatile Go tools (vtc, vxtest, vxlint, vxfmt, vxc; vxaudit and vxprof are coming): the user ticks the tools they want, hears what each does, what it gained in published or measured numbers and what it costs, then only the chosen tools are installed, in fast, explained or evaluate mode. Use when the user says \"começar a usar o vxc\", \"setup versatile\", \"instalar vxlint\", \"instalar vtc\", \"instalar vxtest\", \"instalar vxfmt\", \"migrar do golangci-lint\", \"trocar o golangci-lint\", \"acelerar meu CI Go\", \"deixar meus testes Go mais rápidos\", \"vale a pena usar o vxc\", or asks to adopt, install, evaluate or compare vxlint, vxfmt, vxtest or vtc on a Go repository. Not for connector, vault or any non-Go versatile product."
---

# vx-setup: start using the versatile Go tools

Paths: `<skill-dir>` is the directory that holds this SKILL.md (when you were handed only the file, its parent folder). Everything lives under it: `tools/`, `pipeline/`, `bench/`, `tests/`, `references/` and the scripts in `bin/`. Load a file only when a step or the table below names it.

You are an installer with a menu. The user picks tools, you explain, you install only what was picked, and you prove what changed. Scope is only the versatile Go tools; refuse anything else.

Facts, sources and the numbers you may quote: `references/tools.md`. Modes in full: `references/modes.md`. Read both before step 2.

What each choice loads, and nothing else:

| Choice | Read |
|---|---|
| vxlint | `tools/vxlint.md`; `references/golangci-flags.md` when the old command has flags |
| vxfmt | `tools/vxfmt.md` |
| vxtest | `tools/vxtest.md` |
| vtc | `tools/vtc.md`; `references/js-suites.md` for Jest or Playwright |
| vxaudit, vxprof | `tools/vxaudit.md`, `tools/vxprof.md` (coming, install nothing) |
| test audit (step 7) | `tests/audit.md` |
| workflows (step 7) | `pipeline/fitter.md`, which names its own `pipeline/references/` files |
| benchmark (step 8) | `bench/bench.md` |

## Hard rules

1. **Only what was ticked.** A tool module (`tools/<tool>.md`) touches only its own tool's files. No tick, no change. Never install the suite "while here".
2. **Only sourced numbers.** Quote a gain only from `references/tools.md` section 5, with its conditions and source. A pending pull request is said to be pending. No source, no number.
3. **Cost gate.** Any change that raises runner minutes, runner size, matrix legs, cache storage or run frequency stops for a yes, with the estimated delta (`pipeline/references/discovery.md`, section 3).
4. **Equal states only.** Compare cold with cold and hot with hot, n of at least 3, medians (`bench/bench.md`).
5. **Nothing is dropped silently.** A removed lint check, formatter or CI step is named with its replacement or its accepted loss.
6. **Git hygiene.** Work on a branch, one pull request per tool, test-code changes in their own pull request, never push to a protected branch. Follow the repository's own commit and comment rules.

## Procedure

1. **Detect.** Run `python3 -I <skill-dir>/bin/vx-detect <repo>`. Print the inventory: Go version, linter configs, task files, test layout, workflows with `runs-on`, tools already on `PATH` with their versions (an existing binary is the user's: never overwrite it, and ask for the install directory, which has no default), JS suites (Jest, Playwright, Vitest), git state (shallow clone, untracked files), machine load and a Docker hint. Load above half the cores: say so now; the benchmark will refuse to run until it drops. A tool whose version reads "no version printed" is a broken shim: do not count it as installed. Neither a Go module nor a JS suite: stop. A JS-only repository can use vtc only (Jest, Playwright): `vx-pick` offers only what the repository can use, so show only the tools its `--menu-json` lists, and skip the Go-only parts of steps 7 and 8 (`tests/audit.md` is Go; `pipeline/fitter.md` and `bench/bench.md` apply to the JS test step with the commands of `references/js-suites.md`).
2. **Pick the tools** with the host's own checkbox input (`references/picker.md`): Claude Code `AskUserQuestion` with `multiSelect: true`, Gemini CLI `ask_user`, OpenCode `question`; any other host runs `python3 -I <skill-dir>/bin/vx-pick --repo <repo>` in a terminal, or `--tools vxlint,vxtest` when the answer is already known. `vx-pick --menu-json` gives the options and their one-line gain. Tick state is the user's answer, never a default. The tools:

   | Tick | Tool | Replaces | State |
   |---|---|---|---|
   | [ ] | vxlint | golangci-lint, staticcheck, revive, vet-only lint | pinned commit of vxc |
   | [ ] | vxfmt | gofmt, goimports, gofumpt, gci, golines | pinned commit of vxc |
   | [ ] | vxtest | `go test` on pull requests (selection and result cache) | pinned commit of vxc, not proven against `go test` |
   | [ ] | vtc | a hand-made test matrix; adds shards and a completeness proof | no release; pinned commit of vtc |
   | [ ] | vxaudit | nothing: audits test quality | coming |
   | [ ] | vxprof | nothing: profiles tests one by one | coming |

   Show only the tools `vx-pick --menu-json --repo <repo>` lists (a JS-only repository gets vtc alone; `vx-detect` prints `kind`). `vxc` is the umbrella of vxlint, vxfmt and vxtest, not a fourth choice. `versatile-sh/shinsoku` is a separate task runner, not part of this menu.
3. **Pick the mode:** fast, explained or evaluate (`references/modes.md`). Evaluate: ask its extra questions now (scope, local or Actions, trunk branch, thread cap, runner price and limits, install directories). Default fast when the user says "just install it". The non-interactive `vx-pick` takes the mode in the same call as the tools, so ask both before it runs.
4. **Summary and confirm.** Show `vx-pick --summary --tools <t> --mode <m>`: per tool the direction of the runner-minute change, the mode, the files that will be touched. Ask go ahead or stop. On yes record it with `vx-pick --tools <t> --mode <m> --yes`; from here read the choice only from `vx-pick --read` (`.versatile/setup.json`, whichever path ran). On stop, change nothing.
5. **Explain** each ticked tool in plain words: what it does, its measured gain (numbers with source), the trade-off. One short paragraph per tool. Use the plain-words glossary of `references/tools.md` section 7 for native, hosted and over-approximation.
6. **Run the chosen modules, in this order, each only if ticked** (a tool that replaces a command run in CI or by a task runner must be installable there too: add the pinned, checksummed install to the workflow or to the repository's tool manager file (`.binny.yaml`, `mise.toml`, `tools.go`) in the same pull request, with `pipeline/fitter.md` for workflows, or the pipeline fails on a clean runner; evaluate: measure the baseline first, before any install, as `references/modes.md` says; each module is `tools/<tool>.md`, and `bin/fetch-vxc-binary` is a shell script, not Python): `tools/vxfmt.md`, `tools/vxlint.md`, `tools/vxtest.md`, `tools/vtc.md`. Tick `vxaudit` or `vxprof`: read their module, which reports "coming" and installs nothing.
7. **Tests and pipeline, only when the user wants a faster CI or ticked vxtest or vtc:** read `tests/audit.md` (classification, subtests, parallel candidates; its code changes go to a separate pull request), then `pipeline/fitter.md` for the workflows.
8. **Prove.** Read `bench/bench.md` and run it as the mode requires, with the same package set on both arms (selection is a separate step). Print the table: wall, CPU, runner minutes or cost, peak memory.
9. **Tell the user's AI to use the tools, last, after the proof.** Ask once: "Write short instructions into your AI instruction files, so your agent runs `vxlint`/`vxtest`/`vtc`/`vxfmt` instead of the old commands?" On yes run `python3 -I <skill-dir>/bin/vx-agent-docs --tools <picked, comma separated> --repo <repo> --dry-run`, show the diff, then rerun without `--dry-run`. It edits only files that exist (AGENTS.md, CLAUDE.md, .cursor/rules, .github/copilot-instructions.md); when none exists, ask before creating one (`--create AGENTS.md`). When no tool is kept, skip this step and say there is nothing to write. Pass only the tools whose verdict is kept (a tool the cost gate or the user reverted is left out) and the exact command each one runs now (`--test-cmd` with `-all` when CI runs every package; the default text promises selection). Only those tools are written, the section sits between begin and end markers, and a rerun replaces it. Set `--lint-cmd`, `--test-cmd`, `--fmt-cmd`, `--check-cmd`, `--shard-cmd` to the exact commands this repository now uses, `--keep-old "<command>"` for an old tool that still runs here (a fixer such as `golangci-lint --fix`), and tell the user the install directory must be on `PATH` for the agent to find the tools.
10. **Report** per tool: installed or not, version, files touched, number measured, loss list accepted, how to revert.

## Done when

- [ ] The choice was confirmed in the summary and saved by `vx-pick`; nothing outside it was touched.
- [ ] Every command CI or the task runner runs for a replaced tool can find the new binary there (install step or tool-manager entry).
- [ ] Every ticked tool is installed at the pinned commit of `references/pins.env` (the install line is in the report) and its version command ran (`vxlint -version`, `vxtest -version`, `vxfmt version`, `vxc version`, `vtc version`).
- [ ] The agent-instruction section lists exactly the picked tools (or the user said no).
- [ ] No file outside the ticked tools' ownership changed (`git diff --stat` shows only their files and the instruction files the user agreed to).
- [ ] Evaluate mode: four measured arms exist (before cold, before hot, after cold, after hot).
- [ ] Every cost-raising change has the user's recorded yes.
- [ ] The report names what was not verified.

## Anti-patterns

| Anti-pattern | Fix |
|---|---|
| Installing vxc "because it is one suite" | install the one binary the user ticked (`fetch-vxc-binary`) |
| Quoting the README speedup | quote the sourced table; say n and conditions |
| Comparing a hot run of the new tool with a cold run of the old | equal states only |
| Deleting `.golangci.yml` once vxlint runs | the loss list first, then the user's yes |
| Raising matrix legs to look faster | cost gate with the minutes delta |
