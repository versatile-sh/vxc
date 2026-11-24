# vxfmt printer: ADR for `vxc_printer`

Status: layer 1 implemented behind `-token-check` for the gofmt and gofumpt profiles (`fmt/internal/printer`, `format.GofmtClean`, `format.Checker.FumptClean`); layers 2 and 3 proposed. The "today" numbers are measurements of the go/printer pipeline on kubernetes 43cbb94ee84 ([results.md](benchmarks/results.md#vxfmt-cost-breakdown-kubernetes)); the budgets are derived from them and are not measurements. Measured layer-1 numbers: [results.md](benchmarks/results.md#vxfmt-token-check-kubernetes).

## Context

vxfmt reads, parses with `go/parser`, rewrites (`gofumpt`, `gci`, `goimports`, `golines`, `gofmt -s`), prints with `go/printer` and compares with the source. On kubernetes (13,927 files, 151.6 MB, 23.3 M tokens, `-no-cache -l`):

| Profile | Instructions | Per token | go/printer share of CPU | go/parser share of CPU |
|---|---|---|---|---|
| gofmt | 123.0 G | 5,300 | 71% | 16% |
| gofumpt | 379.2 G | 16,300 | 58% | 16% |
| all | 771.1 G | 33,100 | 59% | 23% |
| golines | 873.4 G | 37,500 | 52% | 20% |

Three facts decide the design:

1. The printer is the cost. `go/printer` is 52-71% of CPU in every profile, `go/parser` 16-23%, the gofumpt, gci and goimports rewrites 5-21% together, reading and the cache under 5%.
2. Most files are already formatted: the gofmt profile finds 4 of 13,927 unformatted. The run prints every file only to learn that the output equals the source.
3. vxc_parser is already cheaper than `go/parser` on the same files, 11.9 G instructions with every body parsed (510 per token) against 30.3 G (1,300 per token). With the `goast` converter it costs 20.9 G, so the gain is lost if the printer still needs `go/ast`. vxfmt does not use vxc_parser today.

## Decision

Build `vxc_printer`: a printer that reads the flat node store of `parser/ast` and writes gofmt-exact bytes without `go/ast`. Three layers, each behind a flag, each made default only when byte-identical to the current vxfmt on everything under Proof.

### Layer 1: prove a file formatted without printing it

- The content-hash cache exists. Extended in the same series: a file the configuration changes is remembered too, so a listing run (`-l`, `-check`) answers without any work. Without it the gofumpt rerun on kubernetes still costs 33 CPU s for 3,118 files that stay unformatted.
- A token-level check: one pass over the scanner tokens and the `Match` bracket table, comparing the whitespace between tokens with what gofmt emits. It is conservative: a construct it cannot decide (comment and key-value alignment blocks, breaks that `exprList` decides by size) answers "unknown" and the file goes to layer 2. It never answers "formatted" where the printer would change a byte; that is tested against the printer on every corpus file and by differential fuzzing.

### Layer 2: one pass on the flat store

One walk over `ast.File` emits bytes into a reused buffer.

- A port of `go/printer`'s layout (the `exprList` breaking rules, size limits for one-line bodies and literals, column alignment, comment placement) as code over `Kind`, `Tok`, `A`, `B` and `Extra`. The tabwriter becomes a cell pass that records widths per block of lines. `nodeSize` prints subtrees to measure them and is 31% of the gofumpt run in the profile; the store knows token offsets, so a subtree's size is a subtraction.
- The rewrites run in the same walk instead of as tree passes: gofmt `-s`, gofumpt's structural rules (decisions on a node's kind and neighbours), gci and goimports import regrouping (the walk meets the import block first and emits the final block), golines' breaks (the walk already measures line length, which is golines' mark; golines today formats, marks, reparses with `dst` and repeats).
- A node kind or comment layout the printer does not handle exactly is never printed approximately: the file goes to the `go/printer` pipeline. The fallback rate is a tracked number, and the printer is not default until it is under 1% of corpus files and every fallback is a bug or an entry in `fmt/DIVERGENCES.md`.

### Layer 3: what stays

Rewrites that need package facts (goimports' missing and unused imports) keep their own parse. They are 1.4-4.2 s of the 85 s of `all` and are not the target.

## Instruction budget

Per token, kubernetes mean. "Today" is measured; "Budget" is a target each layer is accepted or rejected against.

| Stage | Today | Budget | Basis |
|---|---|---|---|
| Read, walk, stat | 45 | 45 | unchanged |
| Scan and parse | 1,300 (go/parser; its scanner alone is 465) | 510 | measured: vxc_parser, all bodies, scanner included, no `go/ast` |
| Print, full path | 3,700 | 600 | emit 40, spacing and break decision 150, column alignment 150, comments 100, size from offsets 60, slack 100 |
| Token-level check, instead of parse and print | n/a | 350 | vxc_parser's scanner alone (at most 250, to be measured) plus 100 for the whitespace comparison |
| Rewrites (gofumpt, -s) | up to 360 | 60 | decisions inside the walk, no `astutil.Apply` |

Totals at budget: full path about 1,150 per token (27 G on kubernetes against 123 G for gofmt and 379 G for gofumpt today); a file the token-level check proves formatted about 400 per token (45 read plus 350); a rerun with the cache, a stat per file (115 ms CPU measured today). A 4x instruction cut on the gofmt profile needs 1,300 per token or less. If layer 1 alone reaches 400 on almost every kubernetes file, the gofmt profile gets most of the win before layer 2 exists, which is why it comes first.

## Proof

A step is accepted only with zero unexplained differences on all of:

1. Byte-identical to the current vxfmt (`-d` output hash) on `GOROOT/src` and the five corpora, per profile.
2. `mise run conform:fast` equal on every scenario and `mise run fmt-parity` against the peers.
3. Differential fuzzing of the new printer against the current one (`FuzzPipeline` already compares the single pass with the exact chain), at least a million executions before default, corpus kept.
4. `perf stat` instructions before and after on kubernetes, per profile, in results.md.

Peer-default rule: the output is the peer's output. A difference from a peer is listed in `fmt/DIVERGENCES.md` only when it is a peer bug already listed there.

## Consequences

- The instruction cut above; memory falls with the `go/ast` tree and the `token.FileSet` gone.
- A second printer to keep equal to every Go release's `go/printer`: `fmt/internal/vendor` must grow a check that fails when GOROOT's printer changes and the port has not followed.
- Open: whether the printer lives in `parser/` (it needs the store's layout) or in `fmt/`. It starts in `fmt/` behind the store's accessors and moves only if the layout leaks.

## Order of work

1. Done: measurement, the gofumpt fixed-point regression (379 G to 270 G), the cache of unformatted files for listing runs.
2. Done, behind `-token-check`: the check, gofmt profile. It is not token-level: `vxc_printer` is a port of go/printer of Go 1.27.3 to the node store (every node kind, comments, alignment through `fmt/internal/align`, a fused `text/tabwriter` and trimmer on flat cells that compares with the source as it aligns and stops at the first difference), and the check parses with vxc_parser, rejects files whose imports `ast.SortImports` would move or that a `-s` rule would rewrite, prints, and compares with the source. Measured subtree sizes are not offset subtraction (depth-dependent spacing in multi-argument calls, attached comments in the sizing print), so `nodeSize` prints the subtree as go/printer does and stops at the first newline, except where the size is exact without printing: identifiers, literals and `key: value` pairs; `exprList` measures only the elements whose size it uses. The printer is byte-identical to go/printer on every file of the five corpora and `GOROOT/src` (formatted or not), so layer 2's printer exists for the gofmt profile.
3. Next: make the port the default for the gofmt profile (print unformatted files too), then the budget work: line per token and a proof that does not print.
4. Done, behind `-token-check`: the check, gofumpt profile (`format.Checker.FumptClean`). On top of the gofmt check, one pass over the node kinds runs one predicate per mutation site of gofumpt v0.12.0's rules on the untouched tree (blank lines in blocks and field lists, err-check gaps, decl joins and separation, std imports first, comment spacing, octal literals, parentheses, `var x = v` in blocks, composite-literal newlines, signature closing); when none fires, gofumpt changes nothing. Undecidable cases (extra rules, `GOFUMPT_SPLIT_LONG_LINES`, a `//code` comment group) fall through to the go/ast pipeline. On kubernetes it proves 14,228 of the 14,313 gofumpt-clean files. Next: gci and goimports regrouping; then golines.
5. Default when byte-identical everywhere and the fallback rate is under 1%.
