---
section: Fixed
---

## en

- `issues.uniq-by-line` keeps the finding golangci-lint 2.15.0 emits first when two linters report the same line: the linters that report issues themselves (errcheck, gocognit, gocyclo, revive, unused and the other reporters) come before those that report diagnostics, each group by linter name, nolintlint between them. gocognit now beats cyclop, funlen and gocyclo, and gocyclo beats cyclop, as on golangci-lint. Closes a separate change.

## pt-br

- `issues.uniq-by-line` mantém o achado que o golangci-lint 2.15.0 emite primeiro quando dois linters reportam a mesma linha: os linters que reportam issues por conta própria (errcheck, gocognit, gocyclo, revive, unused e os demais) vêm antes dos que reportam diagnósticos, cada grupo por nome de linter, com o nolintlint entre os dois. O gocognit agora vence cyclop, funlen e gocyclo, e o gocyclo vence o cyclop, como no golangci-lint. Corrige a separate change.
