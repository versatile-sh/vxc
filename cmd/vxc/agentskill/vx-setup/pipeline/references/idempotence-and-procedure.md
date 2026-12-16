# Sections 9 and 10: idempotence, procedure and measurement

Part of the pipeline module. Section numbers match the hard rules and cross-references of `pipeline/fitter.md`.

## 9. Idempotence

- First line of every generated file: `# managed by pipeline-fitter; profile=<sha256 of the profile>; tools=<pins>`. Wrap each generated section in `# >>> managed:<id>` and `# <<< managed:<id>`. Edit only text inside markers; everything else (deploy, OIDC role, private modules, extra jobs) is copied byte for byte. Markers and the header are the only comments you write.
- Existing workflow without markers: show the plan as a diff and add markers only around sections you replace, after the user agrees.
- No timestamps, run ids, random ids or sorted-by-hash noise in output. Keys in a stable order.
- A hand edit inside a managed block (its body differs from what the last fit wrote): stop, show the diff, ask. Never overwrite.
- Mandatory before finishing: run the fit a second time on its own output. The diff must be empty; a non-empty diff is a bug in the fit, report it and do not hand over the files.
- Re-runs compare `detected:` with the repository and print drift before changing anything.

## 10. Procedure and measurement

1. Read inputs (section 1). Inventory workflows. Validate the profile.
2. Verify tools in a scratch directory: install the pinned versions into a temp `GOBIN`, run `--help` for every command you will emit, compare with section 2. Any difference: trust the tool, adapt, report.
3. **Measure before** from run history, per workflow: `gh run list --workflow <w> --branch <b> -L 30 --json databaseId,createdAt,startedAt,updatedAt,conclusion`. Queue = `startedAt - createdAt`, run = `updatedAt - startedAt` (per job through `gh run view <id> --json jobs`). At least 10 runs per arm, median and p90, queue reported separately because pool starvation is invisible in step time. If the current workflow is manual-only, dispatch it on the integration branch to create the baseline.
4. Compute the table environment x event x mode -> workflow, job, runner, guards. Show it first.
5. Write workflows and scripts. Follow the repository's step-naming style.
6. Validate locally: `actionlint` if present, `bash -n` and `shellcheck` on scripts, a dry run of `resolve` against fixture events (pull request into each environment, both labels, label by a non-collaborator, no merge base, shallow clone, push to prod with no PR, dispatch), `vxc test -dry-run -explain -base <base> -outside all` for a real selection, `vtc plan test --shards n --json` for a real plan. Run commands on this machine, never claim they ran in CI. No `actions/cache` under `runner-disk`, no literal shard list, no `vxc test -shard` in a matrix, no `uses: versatile-sh/vxc@...` unless pinned by tag or SHA and given `golangci-lint-version` and `cache` explicitly, every job has a timeout, every `needs:` resolves.
7. Prove equivalence you can: on one recent range run the selective selection and the full suite (`vxc test -all -no-cache`) and compare failing sets. State the sample size; one agreeing run proves nothing about future changes.
8. **Measure after**: dispatch the new workflow on the feature branch once per mode (never in the pull request path), then at least 10 runs where traffic allows. Report before to after median and p90 for run time and queue time per mode, cold and warm. For a single command, `bench compare -runs 10 -min-mem 0 -a "<old>" -b "<new>"` inside `systemd-run --user --scope -p MemoryMax=<mem>G -p CPUQuota=<cpus*100>%`, one measurement at a time per host. "No significant change" is a result: keep the simpler pipeline. Never quote README speedups; numbers come from this repository.
9. Report (also the pull request body): the table from step 4, tools and pins, the degradation rung chosen per step, what is unproven, measured before to after (or "not measured"), branch-protection actions for the owner (required check names, `gate`, `rollback-ready`, renamed checks), host prerequisites (cache roots, Go 1.27 on runners, Playwright browsers provisioned once, vtc build), how to enable each mode, how to revert.
