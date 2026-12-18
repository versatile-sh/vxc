---
section: Fixed
---

## en

- `-race` in `GOFLAGS` together with coverage gives the result and the profile of `go test`. With both flags in `GOFLAGS`, `-build scheduled` and `-build native` failed every package with "coverage counter mode clash". With `-race` there and `-cover` on the command line, the run passed but its coverage profile had a broken first line and counts that were too low.

## pt-br

- `-race` no `GOFLAGS` junto com cobertura dá o resultado e o perfil do `go test`. Com as duas flags no `GOFLAGS`, `-build scheduled` e `-build native` reprovavam todos os pacotes com "coverage counter mode clash". Com `-race` ali e `-cover` na linha de comando, a rodada passava, mas a primeira linha do perfil de cobertura saía quebrada e as contagens, baixas demais.
