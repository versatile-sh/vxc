# Acceptance harness

This directory checks one claim on real code: on a repository's own `.golangci.yml`, vxc reports what golangci-lint 2.15.0 reports and formats files the way the formatters that config enables do. Where vxc differs, the harness says where and gives a class for each difference.

Everything a reader needs to check a run is committed here. Third-party code is not: the repositories are cloned from GitHub at pinned commits when the harness runs.

| File | What it holds |
| --- | --- |
| [`repos.jsonl`](repos.jsonl) | The pinned repositories, one JSON object per line: commit, stars when picked, SPDX licence, config path and version, Go version of `go.mod`, the lint and format commands their CI runs (best effort, with a permalink to the CI line) and why each was picked |
| [`known-differences.jsonl`](known-differences.jsonl) | Accepted divergences, one per line. Each line has a reason and a link to the [`lint/DIVERGENCES.md`](../lint/DIVERGENCES.md) section that explains it. Today it holds only `v1-staticcheck-scope`, once for each v1 repository |
| [`schema/`](schema) | JSON Schemas (draft 2020-12) of every file the harness reads or writes: `repos`, `known-differences`, `side`, `comparison`, `summary`, and the shared `common` definitions |
| `results/<date>/` | `summary.json` (see `schema/summary.schema.json`) and `report.md` of one run over every repository |

## The three sides

Each repository runs three times, from the same commit. Each run uses its own copy-on-write copy of the clone, so none of them changes the clone:

| Side (`ACCEPT_SIDE`) | Runs |
| --- | --- |
| `golangci` (base) | `golangci-lint run -c <config> ./...` and `golangci-lint fmt -c <config>` with the repository's config. For a v1 config, `golangci-lint migrate --skip-validation` runs first, as anyone moving to golangci-lint 2.15.0 must do |
| `vxc-readthrough` | `vxlint -format json .` with the repository's `.golangci.yml` as it is (a v1 config is not converted). vxlint hands the linters it does not have to golangci-lint, the pinned one, and adds their findings to its own |
| `vxc-migrate` (alias `vxc`) | `vxc migrate -write .`, then `vxlint -config vxc.yml -delegate=false` and `vxfmt -config vxc.yml -w .`. The notes of `vxlint migrate -format json` and `vxfmt migrate -format json` are recorded too |

The vxc sides find the config by discovery at the root, so the harness refuses a `config` that is not at the root or that another config file would shadow in golangci-lint's lookup order (`.golangci.yml`, `.yaml`, `.toml`, `.json`).

Each side writes the same normalized shape (`schema/side.schema.json`):

- the findings, each with its file path relative to the repository root, line, column, golangci-lint linter name, the check inside the linter (`SA1019`, `var-naming`) and the message;
- the exit codes;
- the files the formatters change, each with the sha256 of its new content, and the hash of the whole diff;
- the exact commands, the tool versions with the sha256 of each binary, and the wall time, CPU time and peak memory of each step.

Two settings are changed on every side so the comparison sees every finding:

- golangci-lint runs with `--max-issues-per-linter=0 --max-same-issues=0`;
- in the copy the vxc sides use, the caps in the config (`issues.*` in `.golangci.yml`, `max-*` in `vxc.yml`) are set to 0.

Every such change is listed under `overrides`. When `vxc migrate` writes no caps at all, that is listed too, because golangci-lint caps at 3 and 50 by default and vxlint does not cap.

## Reading a verdict

For each repository, each vxc side is compared with `golangci` (`schema/comparison.schema.json`). The verdict is `identical` when the only differences left are `known` ones, and `different` otherwise. The harness first sets aside the findings that are equal in file, line, column, linter and message. It then sorts what is left into one class each:

| Class | Meaning |
| --- | --- |
| `known` | Matched by a line of `known-differences.jsonl` |
| `missing-linter` | vxc-migrate only: reported by golangci-lint only, by a linter that vxc migrate did not port. On vxc-readthrough, which delegates such linters, the same finding is a `missing-finding` |
| `ignored-config-key` | vxc-migrate only: from a linter that vxc migrate ported without some of its settings (status `partial`, or a `settings.<linter>` key it did not carry). Treat it as the likely cause, not as proof |
| `generated-file` | In a file with a generated-code marker before its `package` clause, the lax rule of golangci-lint |
| `exclusion-preset` | Reported by vxc only. An exclusion preset of the config that golangci-lint ran (`comments`, `std-error-handling`, `common-false-positives`, `legacy`) drops it |
| `depguard-default` | Reported by golangci-lint only, from depguard's default `Main` list, which golangci-lint applies when the config has no depguard rules |
| `position` | Same file, linter and message, at another line or column |
| `message` | Same position and linter, with another message |
| `extra-finding` | Reported by vxc only, with no cause above |
| `missing-finding` | Reported by golangci-lint only, with no cause above |
| `formatter` | A file that one side's formatters change and the other's do not, or change differently. For `vxc-readthrough`, which has no formatter step, the formatter findings of the two lint runs are compared instead |
| `exit-code` | The lint or fmt exit codes differ, or a side failed: a step that did not run, a migrate or fmt step with a non-zero exit, a lint exit above 1, a missing JSON output, or caps that could not be removed. A failed side is never `identical`, even when both sides fail the same way. The detail has the first error |

`gaps` lists what the migrate commands report they did not carry over: unsupported linters, unsupported keys, partial settings, caps not written, and formatters that move from lint to `fmt:`.

## Rerunning

You need [mise](https://mise.jdx.dev), git and network access to GitHub and the Go module proxy. mise installs the pinned Go and golangci-lint, and the harness refuses any golangci-lint other than 2.15.0.

```sh
mise run accept                                    # every repository; writes accept/results/<today>/
mise run accept -- -only prometheus/prometheus     # some of them
mise run accept:one -- prometheus/prometheus       # three sides and two comparisons, printed as one line each
ACCEPT_SIDE=golangci mise run accept:side -- prometheus/prometheus
ACCEPT_SIDE=vxc-migrate mise run accept:side -- prometheus/prometheus
mise run accept:compare -- golangci.json vxc-migrate.json
```

The cache is `ACCEPT_CACHE`, by default `vxc-accept` under the user cache directory, for example `~/.cache/vxc-accept` on Linux. It holds:

- `repos/<owner>__<name>`: the clones, shallow, at the pinned commit, reused while they are clean;
- `work/`: the copies the sides run in;
- `golangci-cache/<side>`: a golangci-lint cache for each side, so the base and the delegated run do not share one;
- `bin/<commit>`: the vxc tools, built with `-trimpath -buildvcs=false` from the current checkout;
- `out/<owner>__<name>/`: the side outputs (`<side>.json`) and the comparisons (`comparison-<side>.json`), every difference included;
- `logs/`: the stdout and stderr of every step.

`-reuse` reads a side output left by an earlier run only if that run did not fail and its commit, Go version, `env` and tool versions and hashes are the current ones. `accept:side` exits 1 when its side failed.

Timings are one run each, with whatever caches the machine already has. Read them as orders of magnitude, not as a benchmark.

## Adding repositories

Add a line to `repos.jsonl` with every field of `schema/repos.schema.json`, pinned to a full commit. Then run `mise run accept` and commit the new `results/<date>/`. A difference goes into `known-differences.jsonl` only once `lint/DIVERGENCES.md` explains it.
