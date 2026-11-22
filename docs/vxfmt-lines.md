# vxfmt long-line splitting: design

Status: shipped as `fmt/internal/lines`, the `golines` formatter of `vxfmt`, last in the chain as in golangci-lint and enabled only when `golines` is listed. Byte-identical on cobra, prometheus, etcd and hugo; 99.3% of kubernetes files, with 70 known differences (below). Target: byte-identical output to golines (`github.com/golangci/golines` v0.16.0, the fork golangci-lint 2.15.0 embeds), with gofmt as its base formatter.

## How golines works

1. gofmt the file.
2. Mark every line longer than `max-len` (tabs count `tab-len`, default 100 and 4) with a comment line `//golines:shorten:<length>` above it; a line still long after a round is marked again only when it got shorter.
3. Parse with `dave/dst`, where that comment becomes a decoration of the outermost node starting on the next line, or the end decoration of the node it follows.
4. Walk declarations, statements and expressions; on a marked node (or one whose children are marked) set "new line before/after" decorations: call arguments and parameters one per line with a trailing comma, composite literal elements one per line, `&&`/`||` operands, case lists, chained method calls split at the dots.
5. Print, repeat from 2 until nothing is marked or 20 rounds, drop the marks, gofmt. Struct tags of the walked structs are aligned (`reformat-tags`, on by default).

Its cost is the decorated tree: `dst` decorate and restore are 37% of a golines run, and every round decorates the whole file again (scout profile on prometheus).

## The token-level design

The decisions of step 4 depend only on which node a mark lands on and on the node kinds, not on the decorated tree. The port keeps golines' marks and walk and replaces dst:

- **Marks**: the comment lines are kept in the source; `go/parser` with comments gives their positions, and a mark belongs to the outermost `go/ast` node whose first token starts the next line. A line that starts with no node of its own (a closing `}` inside a parameter type) marks the innermost `ast.Field` around it, which is what dst's end decoration of a field gives.
- **Decorations become insertions**: "new line before node" inserts `\n` at the node's offset unless a line already starts there; "new line after node" inserts `\n` after the following `,` or `.` token, or `,\n` before a closing `)`/`}` of a list, unless the line already ends there. Insertions are idempotent, as dst decorations are, so a mark kept across rounds does not add blank lines.
- **Print**: one byte splice of the insertions, then gofmt, which re-indents and re-aligns.

## Parity

| Check | Result |
|---|---|
| golines v0.16.0 golden tests with the default config | 22 of 22 byte-identical (3 more goldens need `shorten-comments`, not ported) |
| cobra, every file, against `golines --base-formatter=gofmt` (default config, struct tags aligned) | 36 of 36 byte-identical |
| prometheus, same | 759 of 759; golines skips 9 generated files |
| etcd, same | 1,089 of 1,089; 18 generated skipped |
| hugo, same | 902 of 902; 11 generated skipped |
| kubernetes, same | 10,004 of 10,074 (99.3%); 3,853 generated skipped. The 70 differences fall in three classes still open: block comments (`/* */` doc comments that golines rewrites as lists), a comment line next to a closing brace, and a blank line after a call that was split |
| conformance, `vxbench conform -tools vxfmt` against golangci-lint 2.15.0 fmt with only golines enabled | 32 of 32 scenarios equal |

Both checks run behind the `parity` tag: `go test -tags parity ./fmt/internal/lines`, with `VX_GOLINES` and `VX_LINES_CORPUS` for the corpus one. `VX_GOLINES` must be built from `github.com/golangci/golines` v0.16.0: the `segmentio/golines` binary (v0.13) leaves the bodies of `else` blocks and the init statement of `if` alone, and differs on 13 prometheus files. Struct tag alignment is a port of golines' `internal/tags` with a tag parser written from `reflect.StructTag`'s rules (golines uses `ldez/structtags`, which is GPL-3.0 and is not used).

## Open work

1. Close the 70 kubernetes differences.
2. Then the speed: one parse per round instead of decorate-and-restore, and only rounds with marks.
