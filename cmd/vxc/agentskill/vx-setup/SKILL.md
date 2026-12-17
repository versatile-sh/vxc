---
name: vx-setup
description: "Entry point to start using the versatile Go tools (vxc: vxlint, vxfmt, vxtest; vtc, shinsoku, vxaudit, vxprof): the user ticks the tools they want, hears what each does and what it costs, then only the chosen tools are installed, fitted to the repository's size. CI optimization happens only when the user asks. Use when the user says \"começar a usar o vxc\", \"setup versatile\", \"instalar vxlint\", \"instalar vtc\", \"instalar vxtest\", \"instalar vxfmt\", \"migrar do golangci-lint\", \"trocar o golangci-lint\", \"acelerar meu CI Go\", \"deixar meus testes Go mais rápidos\", \"vale a pena usar o vxc\", or asks to adopt, install, evaluate or compare vxlint, vxfmt, vxtest or vtc on a Go repository. Not for connector, vault or any non-Go versatile product."
---

# vx-setup: start using the versatile Go tools

Paths: `<skill-dir>` is the directory that holds this SKILL.md (when you were handed only the file, its parent folder). Everything lives under it: `tools/`, `pipeline/`, `bench/`, `tests/`, `references/` and the scripts in `bin/`. Load a file only when a step or the table below names it.

You are an installer with a menu. The user picks tools, you explain what each does, you install only what was picked, fitted to the repository, and you check that it works. You do not advertise: no speed or memory figures, no comparison used as a pitch. Scope is only the versatile Go tools; refuse anything else.

What every command and flag does: `references/tools.md`. Modes in full: `references/modes.md`. Read both before step 2.

What each choice loads, and nothing else:

| Choice | Read |
|---|---|
| vxlint | `tools/vxlint.md`; `references/golangci-flags.md` when the old command has flags |
| vxfmt | `tools/vxfmt.md` |
| vxtest | `tools/vxtest.md` |
| vtc | `tools/vtc.md`; `references/js-suites.md` for Jest or Playwright |
| vxaudit, vxprof | `tools/vxaudit.md`, `tools/vxprof.md` (built from source; not in the release archives) |
| shinsoku | `tools/shinsoku.md` (no module yet: install nothing) |
| test audit (step 7) | `tests/audit.md` |
| workflows (step 7) | `pipeline/fitter.md`, which names its own `pipeline/references/` files |
| benchmark (step 8, only when asked) | `bench/bench.md` |

## Hard rules

1. **Only what was ticked.** A tool module (`tools/<tool>.md`) touches only its own tool's files. No tick, no change. Never install the suite "while here".
2. **No advertising.** Never quote a speed, memory or cost gain, a benchmark figure or a comparison with another project as a reason to pick a tool. State behaviour: what a command or flag does, its fallback, its limits, its trade-off. Numbers you measured on the person's own repository, when they asked for a measurement, go in the report and nowhere else.
3. **Cost gate.** Any change that raises runner minutes, runner size, matrix legs, cache storage or run frequency stops for a yes, with the estimated delta (`pipeline/references/discovery.md`, section 3).
4. **Equal states only.** Compare cold with cold and hot with hot, n of at least 3, medians (`bench/bench.md`).
5. **Nothing is dropped silently.** A removed lint check, formatter or CI step is named with its replacement or its accepted loss.
6. **Git hygiene.** Work on a branch, one pull request per tool, test-code changes in their own pull request, never push to a protected branch. Follow the repository's own commit and comment rules.
7. **The person's choice.** vxtest, vtc and every other tool are the person's decision. Never push one, never suggest the suite, never install one that was not ticked. Fit what was ticked to the repository: on a small or medium repository keep the defaults and do not mention the large-repo flags (`references/tools.md` section 3).

## Procedure

0. **Who drives.** Ask first, once: "Do you want to drive the onboarding step by step, or should I do everything and stop only at the gates?" Driving: explain and confirm each step. Delegating: run through and stop only at the consent gates (hard rule 3, a removed config, a new instruction file, test code, measurement runs that bill minutes). Record it as `-driver user` or `-driver agent` in step 4.
1. **Detect.** Run `python3 -I <skill-dir>/bin/vx-detect <repo>`. Print the inventory: Go version, linter configs, task files, test layout, workflows with `runs-on`, tools already on `PATH` with their versions (an existing binary is the user's: never overwrite it, and ask for the install directory, which has no default), JS suites (Jest, Playwright, Vitest), git state (shallow clone, untracked files), machine load and a Docker hint. Load above half the cores: say so now; the benchmark will refuse to run until it drops. A tool whose version reads "no version printed" is a broken shim: do not count it as installed. Neither a Go module nor a JS suite: stop. A JS-only repository gets only vtc, shinsoku, the pipeline fitter and the bench: `vxc agent pick -menu-json -repo <repo>` lists what fits, so show only those, and skip the Go-only parts of steps 7 and 8 (`tests/audit.md` is Go; `pipeline/fitter.md` and `bench/bench.md` apply to the JS test step with the commands of `references/js-suites.md`).
2. **Everything or granular.** Ask: "Set up everything that fits this repository, or pick tools?" Everything takes the rows `-menu-json` marks `in_everything` (vxlint, vxfmt, vxtest; vtc on a Jest-only repository); the other rows raise runner minutes, run on demand or install nothing, so they are picked by name. Granular shows the checkbox list with the host's own multi-select input (`references/picker.md`): Claude Code `AskUserQuestion` with `multiSelect: true`, Gemini CLI `ask_user`, OpenCode `question`; any other host runs `vxc agent pick -repo <repo>` in the user's terminal. Tick state is the user's answer, never a default. The rows, in this order:

   | Tick | Tool | Replaces | State |
   |---|---|---|---|
   | [ ] | vxlint (with the vet engine) | golangci-lint, staticcheck, revive, vet-only lint; reads `.golangci.yml` and `//nolint` as they are | in the vxc binary |
   | [ ] | vxfmt | gofmt, goimports, gofumpt, gci, golines | in the vxc binary |
   | [ ] | vxtest | `go test` on pull requests (selection and result cache) | in the vxc binary |
   | [ ] | vtc | a hand-made test matrix; adds shards and a completeness proof | pinned commit of vtc |
   | [ ] | shinsoku | make, task or mise tasks; adds a result cache | no release, no module yet |
   | [ ] | vxaudit | nothing: audits test quality (smells, mutation) | built from source |
   | [ ] | vxprof | nothing: profiles tests one by one | built from source |
   | [ ] | pipeline | hand-written workflows | `pipeline/fitter.md`, only when asked |
   | [ ] | test-audit | nothing: long and serial tests that break sharding | `tests/audit.md` |
   | [ ] | bench | nothing: the full suite before and after, per tool | `bench/bench.md`, only when asked |

   `vxc` is the umbrella of vxlint, vxfmt and vxtest (`vxc lint`, `vxc fmt`, `vxc test`).
3. **Pick the mode:** fast, explained or evaluate (`references/modes.md`); default fast when the user says "just install it". Do not offer a measurement unprompted: evaluate is chosen only when the person asks for numbers, and then ask its extra questions (scope, local or Actions, trunk branch, thread cap, runner price and limits, install directories). Ask scope, tools, mode and driver before the next step, which takes them in one call.
4. **Summary and confirm.** Show `vxc agent pick -repo <repo> -summary -tools <t> -mode <m> -driver <d>` (or `-all` in place of `-tools`): per tool the direction of the runner-minute change, the gates, the files that will be touched. Ask go ahead or stop. On yes record it with the same flags and `-yes`; from here read the choice only from `vxc agent pick -repo <repo> -read` (`.versatile/setup.json`, whichever path ran; exit 0 confirmed, 5 not confirmed). On stop, change nothing.
5. **Explain** each ticked tool in plain words: what it does, what it changes in the repository, the trade-off. One short paragraph per tool, no gains. Use the plain-words glossary of `references/tools.md` section 9 for native, hosted and over-approximation.
6. **Run the chosen modules, in this order, each only if ticked** (a tool that replaces a command run in CI or by a task runner must be installable there too: add the pinned, checksummed install to the workflow or to the repository's tool manager file (`.binny.yaml`, `mise.toml`, `tools.go`) in the same pull request, with `pipeline/fitter.md` for workflows, or the pipeline fails on a clean runner; evaluate: measure the baseline first, before any install, as `references/modes.md` says; each module is `tools/<tool>.md`, and `bin/fetch-vxc-binary` is a shell script, not Python): `tools/vxfmt.md`, `tools/vxlint.md`, `tools/vxtest.md`, `tools/vtc.md`. Tick `vxaudit` or `vxprof`: read their module (built from source, on demand, never on every pull request). Tick `shinsoku`: read `tools/shinsoku.md`, which installs nothing yet.
7. **CI and test optimization, only when the person asks for it.** Never start it on your own and never suggest it as a next step. When asked: first a quick evaluation of easy wins on top of the existing pipeline (cache keys and restore, the base ref of selection, one job instead of two, a missing `-p` or cap, a step that runs twice), read from the workflow files and `gh run` history, with the cost gate for anything that raises minutes. Read `pipeline/fitter.md` for workflows and, when a ticked vxtest or vtc needs it, `tests/audit.md` (its code changes go to a separate pull request). Only when the person then wants to go deeper, run the benchmarks of step 8.
8. **Check.** Run each installed tool once the way it will run, and show the result. Only when the person asked to go deeper, read `bench/bench.md` and run it as the mode requires, with the same package set on both arms (selection is a separate step); print the table: wall, CPU, runner minutes or cost, peak memory.
9. **Tell the user's AI to use the tools, last, after the proof.** Ask once: "Write short instructions into your AI instruction files, so your agent runs `vxlint`/`vxtest`/`vtc`/`vxfmt` instead of the old commands?" On yes run `python3 -I <skill-dir>/bin/vx-agent-docs --tools <picked, comma separated> --repo <repo> --dry-run`, show the diff, then rerun without `--dry-run`. It edits only files that exist (AGENTS.md, CLAUDE.md, .cursor/rules, .github/copilot-instructions.md); when none exists, ask before creating one (`--create AGENTS.md`). When no tool is kept, skip this step and say there is nothing to write. The `vxc-agent` block that `vxc agent install` wrote only points at this skill; leave it, this step writes its own block. Pass only the tools whose verdict is kept (a tool the cost gate or the user reverted is left out) and the exact command each one runs now (`--test-cmd` with `-all` when CI runs every package; the default text promises selection). Only those tools are written, the section sits between begin and end markers, and a rerun replaces it. Set `--lint-cmd`, `--test-cmd`, `--fmt-cmd`, `--check-cmd`, `--shard-cmd` to the exact commands this repository now uses, `--keep-old "<command>"` for an old tool that still runs here (a fixer such as `golangci-lint --fix`), and tell the user the install directory must be on `PATH` for the agent to find the tools.
10. **Report** per tool: installed or not, version, files touched, loss list accepted, how to revert; measured numbers only when a benchmark was asked for.

## Done when

- [ ] The choice was confirmed in the summary and saved by `vxc agent pick`; nothing outside it was touched.
- [ ] Every command CI or the task runner runs for a replaced tool can find the new binary there (install step or tool-manager entry).
- [ ] Every ticked tool is installed at the pinned commit of `references/pins.env` (the install line is in the report) and its version command ran (`vxlint -version`, `vxtest -version`, `vxfmt version`, `vxc version`, `vtc version`).
- [ ] The agent-instruction section lists exactly the picked tools (or the user said no).
- [ ] No file outside the ticked tools' ownership changed (`git diff --stat` shows only their files and the instruction files the user agreed to).
- [ ] Evaluate mode, when asked for: four measured arms exist (before cold, before hot, after cold, after hot).
- [ ] Every cost-raising change has the user's recorded yes.
- [ ] The report names what was not verified.

## Anti-patterns

| Anti-pattern | Fix |
|---|---|
| Installing vxc "because it is one suite" | install the one binary the user ticked (`fetch-vxc-binary`) |
| Quoting a speedup or any figure | describe behaviour only; figures come only from a benchmark the person asked for, on their repository |
| Offering `-build scheduled`, `-overlap` or sharding on a small repository | keep the defaults, say nothing |
| Suggesting vxtest, vtc or the CI pass unasked | only what the person ticked or asked |
| Comparing a hot run of the new tool with a cold run of the old | equal states only |
| Deleting `.golangci.yml` once vxlint runs | the loss list first, then the user's yes |
| Raising matrix legs to look faster | cost gate with the minutes delta |
