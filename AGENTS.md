# Agent notes

## Acceptance harness and proof adapter

`accept/` compares golangci-lint 2.15.0 with vxc on the repositories pinned in `accept/repos.jsonl`; `accept/README.md` is the full description.

- One side, one command: `ACCEPT_SIDE=<side> mise run accept:side -- <owner/name>`, with `<side>` one of `golangci` (the base), `vxc-readthrough` (vxlint reading the `.golangci.yml`) or `vxc-migrate` (`vxc migrate`, then vxlint and vxfmt; `vxc` is an alias). A proof kit runs this same string once per side.
- Output: the normalized side JSON goes to `ACCEPT_OUT`, by default `$ACCEPT_CACHE/out/<owner>__<name>/<side>.json` (`ACCEPT_CACHE` defaults to `vxc-accept` under the user cache directory). Its shape is `accept/schema/side.schema.json`. Logs of every step are under `$ACCEPT_CACHE/logs/`.
- Compare: `mise run accept:compare -- <golangci.json> <vxc.json>` prints a `accept/schema/comparison.schema.json` document. It exits 0 for `identical` and `known`, and 1 for `different`. `mise run accept:one -- <owner/name>` runs all three sides and both comparisons.
- Read a verdict: `identical` means no difference is left (a line of `accept/known-differences.jsonl` still counts as identical); `known` means every difference left is one of the accepted lines of `accept/causes.jsonl`. Otherwise read `classes`, then `differences[]`. Each difference has a `class` (missing-linter, ignored-config-key, generated-file, exclusion-preset, depguard-default, position, message, extra-finding, missing-finding, formatter, exit-code) and the finding on each side. `gaps` lists what migrate says it did not carry over.
- `config: none` in `accept/repos.jsonl`: no golangci-lint config at the root (golangci-lint `--no-config`, vxlint and vxfmt defaults); `dir`: the module directory the sides run in; `exclude`: why the run skips it. `accept/causes.jsonl` maps causes of differences to their issues for the report's ranked causes table; it never changes a verdict.
- Several repositories in parallel: one `vxaccept one -reuse <repo>` process each (each repository gets its own `TMPDIR` under the cache), then `vxaccept all -reuse -reuse-failed` assembles the summary from the outputs. `ACCEPT_VXC=<checkout>` builds the tools under test from another checkout. `ACCEPT_VXC_BIN=<dir>` with `ACCEPT_VXC_COMMIT=<sha>` uses prebuilt vxc, vxlint and vxfmt instead, with no checkout.
- The committed run is `accept/results/<date>/summary.json` with `report.md`. Do not add a line to `known-differences.jsonl` without a `lint/DIVERGENCES.md` section to link to.
