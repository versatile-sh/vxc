# Modes: fast, explained, evaluate

All modes install only the ticked tools. They differ in how much is asked, said and measured. Fast is the default; evaluate runs only when the person asks for numbers.

| | fast | explained | evaluate |
|---|---|---|---|
| Questions | the minimum: which tools, which branch, a yes at each gate | the same | the same, plus the CI runs to use and the cost basis |
| Defaults | safe defaults of each skill (the pinned commit of `references/pins.env`, `-delegate` kept, selection base explicit, no matrix change) | same defaults | same defaults |
| Explanation | one line per tool before it installs | a paragraph per step: what runs, why, what could go wrong, what is verified | a decision memo at the end |
| Measurement | `--version`, one smoke run of the new command | smoke run plus a single before and after wall time, labelled "n=1, not a benchmark" | the full benchmark, cold and hot, n of at least 3, before and after |
| Ends with | the install report | the install report with the explanations | a verdict per tool: keep, keep with changes, or revert, from the measured table |

## fast

1. Detect, pick tools, pick mode, summary and confirm (router steps 1 to 4).
2. For each ticked tool run its skill's "fast path": fetch the one binary, verify, run its smoke check, wire it to the one place it replaces.
3. Open one pull request per tool. Stop at any gate (cost, loss list) and ask.

## explained

Same as fast. Before each step say, in plain words: what you are about to run, which file changes, what the result means, and what would tell you it went wrong. After each step show the output you relied on.

## evaluate (thorough: compare, then decide)

Say this to the user first, in your own words, before any install:

> To know whether this pays off I need four measurements of your real pipeline: your current pipeline cold and hot, then the pipeline with the versatile tools cold and hot. Cold is an empty build and tool cache, hot is the next run with nothing cleared. I need three or more of each, and I compare medians. This is required whether or not vtc is installed, because vxlint, vxfmt and vxtest change the numbers too. Where it runs: locally, on a branch in your Actions, or both.

Extra questions evaluate asks, once, before it measures (a local-only repository with no CI skips the runner price and limit questions; a serial suite under 60 s ends in "not worth it" for vtc after the baseline, with no after arm):

| Question | Why |
|---|---|
| Which packages are in scope (`./...` or a list), and may tests that need Docker or network be left out? | a baseline that fails is not benchmarked |
| Local, Actions on a branch, or both? | local numbers carry no queue, price or cache-restore time |
| Which branch is the trunk, and is this clone shallow? | selection needs a base that differs from `HEAD` |
| May I use at most N threads, and is the machine idle? | `vx-bench` refuses to run above half the cores of load |
| Which runner type, price per minute and concurrency limit? Why does any limit exist? | cost gate and `pipeline/fitter.md` |
| Which directory for each binary, and may a binary already installed stay? | no default, no overwrite |

Procedure:

1. **Check load.** `uptime` against `nproc`: above half the cores, wait or say the result will be noisy. `vx-bench run` stops on its own above that load.
2. **Baseline first, nothing installed.** `bench/bench.md`: arm `before`, each step of the current pipeline (lint, format check, build, test) cold and hot. In CI: dispatch the existing workflow on a branch with a fresh cache key (cold), then again with the same key (hot), three times each.
3. **Install the ticked tools on a branch.** Same skills as fast.
4. **Measure arm `after`** with the same steps, runners, repetitions and cache states. In CI the workflow files on the branch must differ only by the ticked tools.
5. **Compare equal states only, on equal work,** with `vx-bench report`. Columns: wall, CPU, runner minutes or cost, peak memory. Exit 3: a cost or memory rise, run the cost gate. Exit 4: not a result (failed runs, different work, too few runs). A state marked `~` is noisy: it never fires the gate and its gain is not a result; rerun it on an idle machine.
6. **Correctness check per tool** before any speed claim:

   | Tool | Check |
   |---|---|
   | vxlint | `lint-coverage` loss list accepted; findings of both linters compared on the same tree |
   | vxfmt | `vxfmt -check` and the old formatter list the same files |
   | vxtest | pass and fail set equals `go test` on one recent range (`-all` against full `go test`) |
   | vtc | `check` passes (every unit ran once); `compare` prints SAME per step |

7. **Verdict** per tool with the numbers, the trade-offs and the revert command. "No significant change" is a valid verdict: keep the simpler pipeline.

When the user cannot run CI, say that local numbers do not include queue time, runner price or cache restore time, and label every local figure "local".
