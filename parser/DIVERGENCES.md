# vxc_parser divergences

Every difference between `vxc_parser` (through `parser/goast`) and `go/parser` with `ParseComments|SkipObjectResolution` that the conformance suite (`mise run conform`) accepts.

## lazy-bodies

Status: a vxc feature on top of behaviour that is otherwise identical; the conformance suite no longer shows it.

`syntax.Parser` with `Bodies: syntax.Lazy` (the default) parses the declarations, comments and positions of a file at once and a function body only when a caller asks (`ParseBody`, `ParseBodies`), so the tree it gives has bodies without statements and a syntax error inside a body is not an error of that parse. `Bodies: syntax.All` parses every body and reports go/parser's first error. The suite parses with `All` for the error and with `Lazy` for the tree, compares both with go/parser (bodies emptied on its side), and finds no difference; `parser/internal/differ` still classes the lazy parse's outcome as `BodyReject`. `vxlint` calls `CheckBodies` (the recognizer, then `ParseBody` for a body it does not prove valid) or `ParseBodies` on every file it parsed lazily, so its users never see the lazy outcome.

Comparison note: only a program that calls `Parse` in `Lazy` mode and never `ParseBodies` sees a file go/parser rejects parse clean (parser API only; the CLI tools and the conformance runs show no difference).

## semantic layer against go/types

vxc_parser converts to the go/ast tree go/parser builds, with the same errors, so it has no divergence from go/parser:
`mise run parity-parser` fails on any difference it cannot explain. The semantic layer (`parser/semantic`) resolves
identifiers the way go/parser's object resolution does, with no difference either. This file lists where that
resolution differs from go/types, which knows types and every file of the package. Each difference is inherent to
file-level resolution without types; none is a bug.

`TestUsesAndDefsAgainstGoTypes` (behind the `parity` tag) type-checks each package from export data and sorts every
identifier of its non-test files into these categories. Counts are identifiers.

| Category | std | cobra | etcd | hugo | kubernetes | prometheus |
|---|---|---|---|---|---|---|
| Same object as go/types | 517,245 | 4,688 | 4,174 | 108,799 | 821,116 | 167,538 |
| Unresolved: predeclared (universe) | 120,272 | 1,051 | 985 | 28,344 | 189,371 | 37,398 |
| Unresolved: imported package name | 43,208 | 527 | 1,047 | 16,903 | 268,596 | 25,938 |
| Unresolved: declared in another file of the package | 40,824 | 260 | 254 | 3,940 | 18,650 | 7,298 |
| Unresolved: dot-imported name | 360 | 0 | 0 | 0 | 0 | 0 |
| Selected name (field, method, qualified identifier) | 163,248 | 1,818 | 2,040 | 47,722 | 355,724 | 79,618 |
| Composite literal key that is a field | 20,225 | 56 | 123 | 3,570 | 75,249 | 8,896 |
| Composite literal key: a field to go/types, a variable in scope to the resolver | 1,276 | 1 | 9 | 610 | 2,307 | 814 |
| Method name in its declaration | 11,523 | 163 | 17 | 3,969 | 15,274 | 4,589 |
| Import name | 190 | 2 | 18 | 125 | 11,578 | 210 |
| Type switch guard | 327 | 0 | 2 | 138 | 83 | 64 |
| Receiver type parameter | 422 | 0 | 0 | 544 | 146 | 33 |
| `init` function name | 83 | 0 | 14 | 59 | 344 | 57 |

### The categories

- **Unresolved names.** A name declared outside the file (another file of the package, an import, a dot import, the
  universe) is left unresolved, as go/parser leaves it. A rule reads `IsUnresolved` to know that `time` in `time.Now`
  is the imported package and not a local variable named `time`.
- **Selected names and field keys** need the type of the operand or of the literal. The resolver does not look them
  up; go/types does.
- **Composite literal key that is a field.** go/parser resolves a key identifier in the scope where the literal is
  written (without listing it as unresolved). When a variable of that name is in scope, the key refers to that variable
  for the resolver and to the struct field for go/types. go/ast documents this limit on `ast.Object`. A rule must not
  read a key's symbol as a use of the variable.
- **Method names, `init`, imports, receiver type parameters.** go/parser declares no object for a method name, for
  `init`, for an import's name or for a receiver's type parameters; go/types declares a method, a function, a package
  name and a type parameter.
- **Type switch guard.** In `switch x := y.(type)`, go/parser declares `x` once; go/types declares one `x` per clause
  and records none for the guard. Uses of `x` in clauses point to the guard's position on both sides.

### Not compared

- Test files (`_test.go`) and files outside the build of the host platform: the test lists `GoFiles` only.
- Packages go/types cannot fully check because a dependency has no export data (`go list -export` failed to build
  it): their files are counted as skipped. The kubernetes run that first listed 694 identifiers with no go/types
  object came from such packages; the run with that filter did not finish before the machine had to be freed, and the
  kubernetes column above is from the first run with those 694 removed.
