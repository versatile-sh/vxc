# vxfmt long-line splitting: design (v1.1 prototype)

Status: `fmt/internal/lines`, the `golines` formatter of `vxfmt` (last in the chain, as in golangci-lint). Target: byte-identical output to golines (`github.com/golangci/golines` v0.16.0, the fork golangci-lint 2.15.0 embeds), with gofmt as its base formatter.

## How golines works

1. gofmt the file.
2. Mark every line longer than `max-len` (tabs count `tab-len`, default 100 and 4) with a comment line `//golines:shorten:<length>` above it; a line still long after a round is marked again only when it got shorter.
3. Parse with `dave/dst`, where that comment becomes a decoration of the outermost node starting on the next line, or the end decoration of the node it follows.
4. Walk declarations, statements and expressions; on a marked node (or one whose children are marked) set "new line before/after" decorations: call arguments and parameters one per line with a trailing comma, composite literal elements one per line, `&&`/`||` operands, case lists, chained method calls split at the dots.
5. Print, repeat from 2 until nothing is marked or 20 rounds, drop the marks, gofmt. Struct tags of the walked structs are aligned (`reformat-tags`, on by default).

Its cost is the decorated tree: `dst` decorate and restore are 37% of a golines run, and every round decorates the whole file again (scout profile on prometheus).

## The token-level design

The decisions of step 4 depend only on which node a mark lands on and on the node kinds, not on the decorated tree. The prototype keeps golines' marks and walk and replaces dst:

- **Marks**: the comment lines are kept in the source; `go/parser` with comments gives their positions, and a mark belongs to the outermost `go/ast` node whose first token starts the next line. A line that starts with no node of its own (a closing `}` inside a parameter type) marks the innermost `ast.Field` around it, which is what dst's end decoration of a field gives.
- **Decorations become insertions**: "new line before node" inserts `\n` at the node's offset unless a line already starts there; "new line after node" inserts `\n` after the following `,` or `.` token, or `,\n` before a closing `)`/`}` of a list, unless the line already ends there. Insertions are idempotent, as dst decorations are, so a mark kept across rounds does not add blank lines.
- **Print**: one byte splice of the insertions, then gofmt, which re-indents and re-aligns.

## Status of the prototype

| Check | Result |
|---|---|
| golines v0.16.0 golden tests with the default config | 22 of 22 byte-identical (3 more goldens need `shorten-comments`, not ported) |
| cobra, every file, against `golines --base-formatter=gofmt` (default config, struct tags aligned) | 36 of 36 byte-identical |
| prometheus, same | 757 of 759 (99.7%); golines skips 9 generated files |
| etcd, same | 1,087 of 1,089 (99.8%); 18 generated skipped |
| hugo, same | 899 of 902 (99.7%); 11 generated skipped |

Both checks run behind the `parity` tag: `go test -tags parity ./fmt/internal/lines`, with `VX_GOLINES` and `VX_LINES_CORPUS` for the corpus one. Struct tag alignment is a port of golines' `internal/tags` with a tag parser written from `reflect.StructTag`'s rules (golines uses `ldez/structtags`, which is GPL-3.0 and is not used).

## Before it ships

1. Port comment shortening (`shorten-comments`, off by default) and golines' generated-file skip as a file policy.
2. Close the last differences (7 files over four corpora) and run kubernetes.
3. Run it after the four formatters in `format.Pipeline` (golangci-lint's order puts golines last), add `golines` to `.vxfmt.yml` and `migrate`, extend `fmt-parity` with a golines profile.
4. Then the speed: one parse per round instead of decorate-and-restore, and only rounds with marks.
