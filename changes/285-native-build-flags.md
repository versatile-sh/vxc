---
section: Changed
---

## en

- `vxtest -build native` now builds under `-tags`, `-race` and `GOFLAGS` itself. `GOFLAGS` is read as the go command reads it (quoted values); tags, race, gcflags, asmflags, ldflags, trimpath, pgo, mod, modfile, modcacherw and buildvcs (from `GOFLAGS` only) are applied, and any other flag, `-race` without cgo, or cover, fuzz and profile flags use `go test -c`. Race objects are cached apart from plain ones.

## pt-br

- `vxtest -build native` agora compila por conta própria com `-tags`, `-race` e `GOFLAGS`. O `GOFLAGS` é lido como o comando go lê (valores entre aspas); tags, race, gcflags, asmflags, ldflags, trimpath, pgo, mod, modfile, modcacherw e buildvcs (só do `GOFLAGS`) são aplicados, e qualquer outra flag, `-race` sem cgo, ou as flags de cover, fuzz e perfil usam o `go test -c`. Os objetos de race ficam no cache separados dos comuns.
