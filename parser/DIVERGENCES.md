# vxc_parser divergences

Every difference between `vxc_parser` (through `parser/goast`) and `go/parser` with `ParseComments|SkipObjectResolution` that the conformance suite (`mise run conform`) accepts.

## lazy-bodies

`vxc_parser` parses the declarations, comments and positions of a file at once, and a function body only when a caller asks for it, so the tree it gives has bodies without statements. The suite empties go/parser's bodies too before comparing. A syntax error inside a body is therefore not an error of the file for `vxc_parser`, while `go/parser` rejects the file; `parser/internal/differ` classes this outcome as `BodyReject`.
