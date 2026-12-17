# The versatile Go tools: what each command and flag does

Read from `--help` and the flag definitions of `versatile-sh/vxc` and `versatile-sh/vtc` at the commits of `references/pins.env`. Re-read `--help` of the binary you install before you emit a flag. This file states behaviour only; it carries no benchmark figures and the skill never quotes any.

## 1. State table

| Tool | What it is | Install path (public, no token) |
|---|---|---|
| vxlint | Go linter, golangci-lint compatible; syntax rules per file, typed analyzers per package | pinned commit, section 2 |
| vxfmt | Go formatter: gofmt, gofumpt, goimports, gci and golines in one pass | same |
| vxtest | runs `go test` on the packages a change can reach, with a result cache | same |
| vxc | one binary that dispatches `vxc lint`, `vxc fmt`, `vxc test`, `vxc fix`, `vxc migrate`, `vxc agent` | same |
| vtc | test orchestrator: time-balanced shards across CI machines, a completeness check, affected-only runs | pinned commit, no GitHub release |
| vxaudit | finds bad Go tests: smells (VXA001 to VXA006) and, with `-mutate`, functions no test checks | built from source, `audit` module of vxc |
| vxprof | profiles Go tests one by one: `tests`, `probe`, `bench`, `leaks`, `pgo`, `trace`, `causal` | same |
| shinsoku | task runner with a result cache; a task with `go:` is skipped when its packages did not change | no release, no setup module here |

`versatile-sh/shinsoku` is a different program from vtc. It has no shard planner: never install it for sharding. The shard planner is the vtc repository.

## 2. Install at a pinned commit

| Way | Command | Notes |
|---|---|---|
| One binary, pinned commit (the default) | `bin/fetch-vxc-binary <binary> <dir>`: `go install <module>@<sha>` through proxy.golang.org, the sha from `references/pins.env` | Go 1.27.3 or later; prints the resolved pseudo-version. When a sibling module the commit needs is not tagged, `go install` fails and the script builds from a clone at the sha |
| Clone build | `git clone`, `git checkout <sha>`, `go build ./lint/cmd/vxlint` (or `./fmt/cmd/vxfmt`, `./test/cmd/vxtest`, `./cmd/vxc`) inside the repository's `go.work` | prints `(devel)` as its version; the revision is in `go version -m` |
| Release archive (only when a tag has assets) | `bin/fetch-vxc-binary --release <tag> <binary> <dir>` | checks the archive against the release `SHA256SUMS`; Linux and macOS, amd64 and arm64 |

`vxlint` and `vxtest` are self-contained binaries (the typed engine is linked into `vxlint`). `vxc lint` needs `vxc-typed` beside `vxc`.

vtc: `bin/fetch-vxc-binary vtc <dir>` installs `VTC_SHA` by `go install`. `vtc version` then prints `commit unknown`, so the install line or `go version -m <binary>` is the proof, and a shard refuses a plan made by another build: use one build for plan and shards. A clone build at the sha prints the commit itself.

Emit only flags that `-h` of the installed binary prints.

## 3. Fitting to the repository

Read the size from the repository before you suggest anything beyond defaults: package count (`go list ./... | wc -l`), the serial `go test` time the person already knows or CI shows, and the runner count.

| Repository | What to do |
|---|---|
| Small or medium (the full test step is a few minutes at most, no package holds up the run) | Keep every default. Do not mention `-build`, `-overlap`, `-split`, `-granularity`, `-remote`, link patching or cache tuning. Say nothing more about them. |
| Large (the test step takes many minutes, hundreds of packages, one package or one link dominates, or CI minutes are the person's stated problem) | The levers of sections 4 and 5 may be offered, one at a time, each with its effect and its risk, and only when the person wants to go deeper. |

## 4. vxtest (`vxtest -h`)

Everyday flags, every size:

| Flag | Does |
|---|---|
| `-base <ref>` | selection compares with the merge base of this ref and HEAD (default `origin/main`); pass the real trunk |
| `-since <rev>` | compare with this revision directly instead of a merge base |
| `-all` | run every package, no selection |
| `-dry-run`, `-explain` | print the selection and why each package was selected, without running `go test` |
| `-outside none\|all` | a changed file outside every package selects only the tests that read it (`none`, default) or every package (`all`) |
| `-cache <dir>` | directory of the content-addressed result cache |
| `-cpus`, `-procs`, `-memory`, `-threads`, `-cpuset`, `-nice` | CPU, parallelism and memory caps; `-memory auto` is half the available memory (host memory, not the cgroup) |
| `-no-cache` | plain `go test`, with only go test's own cache |
| `-config`, `-no-config`, `-explain-config` | which `.vxtest.yml` or `vxc.yml` `test:` section is used |
| `-format agent` | runs the tests and prints only what a coding agent needs per failure, then one JSON summary line |
| `-junit`, `-report`, `-trace`, `-otlp`, `-no-tui` | reports and traces of the run |
| `-vet on\|off\|auto`, `-vet-engine auto\|go\|vxlint` | go test's vet step and which engine runs it |
| `-ignore <glob>`, `-ignore-env <var>` | changed files that select nothing; variables a cached result does not depend on |
| `-debug` | link test binaries with debug information (built without by default) |

Packages go before `--`; what follows `--` is read as `go test` flags. A flag the result cache does not support makes vxtest warn and run plain `go test`.

Large-repo flags; keep the defaults elsewhere:

| Flag | Does | Cost or risk |
|---|---|---|
| `-build go\|native\|scheduled` | how test binaries are built: `go test -c` (default), vxtest compiling and linking itself, or native with dependencies compiled as soon as their imports exist | native and scheduled fall back to `go` for a package they cannot build; the first scheduled run reuses compiled packages from Go's build cache when `go test` left them there |
| `-overlap` | lets packages whose recorded run mostly waited run beside the `-p` ones | a package that fails beside them runs again without them; one that then passes is reported flaky; `-p`, `-procs` or `-memory 0` turn it off |
| `-split <n>\|auto` | runs the tests of a slow package in several processes of its one binary; `auto` does it only for a package that holds up the run and passed whole with the same sources, flags, files and variables | a package with a `TestMain` runs whole; shared setup is paid again by each process; `-split-report <file>` says what was split |
| `-granularity auto\|test\|package` | what selection keeps: only the tests that reach a changed declaration, or every test of a selected package (default) | trades safety for fewer tests |
| `-remote <url>` | remote cache shared by machines for go build outputs and test results (`http(s)://` or `s3://`) | needs a trusted writer |
| `-shard i/n` | one shard balanced by recorded time | never in a CI matrix; a matrix is vtc's job |

With `-build scheduled` on linux/amd64, vxtest patches the test binary of an edited package instead of linking it again; the linker it needs is built once per Go version in the background. `VXTEST_PATCH_LINK=off` turns that off, for example when a measurement must exclude that background build.

Large repositories only: `VXTEST_SHARE_LINK=auto` (off by default) makes a `-build scheduled` run with 40 or more test binaries link them with one shared process, on linux/amd64 with Go 1.27.3 or 1.27.5 and without `-race` or `-cover`. It does nothing with `-remote`, and any link it does not cover is done by Go's own linker. `VXTEST_SHARE_LINK_CHECK=1` links everything twice and compares; `VXTEST_SHARE_LINK_LOG=1` says who made each link. Offer it as one option with its setting, never as a default.

## 5. vtc (`vtc help`, `vtc help <command>`)

| Command | Does |
|---|---|
| `init` | writes `vtc.yml`, from mise or a commented starter |
| `config check` / `config schema` | validates `vtc.yml` with the loader's rules / prints its JSON Schema |
| `plan <task> --shards n` | freezes a plan of n shards by recorded time (`--times`, `--out`, `--affected`, `--base`, `--build`, `--json`) |
| `test --shard i` | runs one shard of a plan (0-based) and writes its record (`--plan`, `--out`, `--workers`, `--cover`, `--flaky n`, `--junit`, `--summary`) |
| `check <plan> <record>...` | fails when a planned unit ran in no shard or in two, or a record ran on another tree or with other flags; the exit status is the true verdict |
| `times`, `times merge` | slowest packages, tests or steps with their trend; merge joins shard timings for the next plan (`--keep-plans`, `--out`) |
| `run`, `profile`, `ls`, `verify`, `report` | run the gate locally; profile writes where time goes and what to fix first; ls lists steps; verify checks splits without running |
| `compare` | SAME or DIFF per task between two runs of one tree |
| `shadow` | runs the selection and the full check on one tree and records whether they agree |
| `go-test`, `deps warm`, `cache status`, `clean` | reuse kept test binaries, warm dependencies, list and delete `.vxc/vtc` |
| `jest`, `vitest`, `playwright` | sharding or selection of JS suites (`references/js-suites.md`) |
| `doctor`, `explain`, `history`, `runs`, `flaky`, `inputs`, `schema` | environment check and inspection |

Behaviour to know:

- `run` flags: `--affected`, `--base`, `--since`, `--all`, `--filter`, `--serial` (the reference run), `--cpus`, `--mem`, `--concurrency`, `--overlap`, `--ui`, `--json`.
- vtc runs the vxtest engine by default: shards use a `vxtest` binary found on `PATH`, and an unsplit warm `go test` step runs the engine inside vtc. `VTC_ENGINE=go` or `VTC_VXTEST=off` keeps `go test`. The engine call is `vxtest ... -build go`; check that `vxtest -h` of the installed binary lists `-build`, else the shards fall back to `go test`.
- vxtest keeps its own test binaries in a store under `GOCACHE`, limited to 4 GiB (trimmed to three quarters when over); this is separate from vtc's store below, and neither limits Go's own build cache.
- Kept test binaries (`binaries: reuse`, `vtc go-test`) live in `.vxc/vtc/testbin` of the checkout. A store unused for 7 days is deleted, and when the stores of a project pass 10 GiB (`VTC_TESTBIN_MAX_SIZE`, for example `4G` or `512M`) the least recently used are deleted until they fit. `vtc cache status` lists them, `vtc clean` deletes them.
- `binaries: link` (the default) keeps plain `go test`.
- Plans must stay under `.vtc/`; a file elsewhere in the tree changes the tree hash and every shard refuses the plan.
- Exit codes: 0 passed, 1 a step failed or a split dropped or doubled work, 2 usage or configuration error.

## 6. vxlint and vxfmt

vxlint (`vxlint -h`): reads `.golangci.yml` and `//nolint` as they are. Flags: `-config`, `-no-config`, `-explain-config`, `-rules <names>|none`, `-typed govet,staticcheck,versatile|all|none`, `-workers`/`-j`, `-format text|json|sarif|github`, `-fix` and `-diff` (apply or print suggested fixes and configured formatters), `-delegate` (default true: runs golangci-lint for linters vxlint lacks while a `.golangci.*` exists), `-new`, `-new-from-rev`, `-new-from-merge-base`, `-new-from-patch` (only findings on changed lines), `-cache-dir`, `-no-cache`, `-remote-cache` and `-remote-cache-readonly` (large-repo or shared-runner cache), `-daemon` (editor-style long-lived engine: never in CI), `-timeout`, `-max-warnings`. A `.golangci.*` with a linter vxlint lacks keeps golangci-lint running (delegation) or loses that linter; `lint-coverage` lists which.

vxfmt (`vxfmt -h`): `-check` (list files that differ, exit 1), `-l`, `-d`, `-w`, `-s` (simplify), `-enable <formatters>`, `-local <prefixes>`, `-lines start:end`, `-workers`, `-cache-dir` (`VXFMT_CACHE`), `-no-cache`, `-config`, `-no-config`; subcommands `migrate` and `lsp`. `swaggo` is a listed formatter; check `vxfmt -h` before enabling it.

## 7. vxc

`vxc lint|fmt|test|fix|migrate|agent|debug|version`. `vxc agent install` writes the vx-setup skill and a short pointer into the instruction files that exist; `vxc agent pick` records the person's choice in `.versatile/setup.json` (local, excluded from git).

## 8. Trade-offs to say aloud

| Tool | Trade-off |
|---|---|
| vxlint | Not a full replacement while a `.golangci.*` has a linter vxlint lacks; the loss list says which. Memory is not always lower. |
| vxfmt | One pass for the formatters it lists (gofmt, gofumpt, goimports, swaggo, gci, golines); check the formatter list of the old command first. |
| vxtest | Selection is safe by over-approximation on its model; subprocess tests, computed paths at init and files outside the repository are known gaps. CPU can rise while wall stays equal. |
| vtc | More CI legs raise runner minutes while wall falls; built from a pinned commit, no release; no large real project has run it in parallel yet. |

## 9. Plain words

| Word | Meaning for the user |
|---|---|
| native | vxlint reimplements the check in its own code; its findings equal the original's on the conformance cases |
| hosted | vxlint runs the original check's own code, unmodified, inside its engine |
| partial | only some checks or options of that linter are covered; the note says which |
| missing | not covered: it stops running unless you keep the old tool for it |
| over-approximation | when vxtest cannot prove a package is unaffected it runs it anyway; it may run too many tests, never knowingly too few, except in the gaps listed (processes spawned by a test, paths computed at start, files outside the repository) |
| cold / hot | cold is an empty build and tool cache; hot is the next run with nothing cleared |
| selection | running only the packages a change can reach; a different amount of work from a full run |
