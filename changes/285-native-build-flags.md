---
section: Changed
---

## en

- `vxtest -build native` now builds under `-tags`, `-race` and `GOFLAGS` itself. `GOFLAGS` is read as the go command reads it (quoted values); tags, race, gcflags, asmflags, ldflags, trimpath, pgo, modcacherw and buildvcs (the last two from `GOFLAGS` only) are applied, and any other flag (including `-mod` and `-modfile`), `-race` without cgo, or cover, fuzz and profile flags use `go test -c`. Race objects are cached apart from plain ones.

## pt-br

- `vxtest -build native` agora compila por conta própria com `-tags`, `-race` e `GOFLAGS`. O `GOFLAGS` é lido como o comando go lê (valores entre aspas); tags, race, gcflags, asmflags, ldflags, trimpath, pgo, modcacherw e buildvcs (os dois últimos só do `GOFLAGS`) são aplicados, e qualquer outra flag (inclusive `-mod` e `-modfile`), `-race` sem cgo, ou as flags de cover, fuzz e perfil usam o `go test -c`. Os objetos de race ficam no cache separados dos comuns.
