---
section: Fixed
---

## en

- When `uniq-by-line`, `max-same-issues` or `max-issues-per-linter` drops findings of `goconst` or `mnd`, vxlint keeps the ones golangci-lint keeps inside each package: `goconst` counts by string and `mnd` one kind of number at a time. It counted by file and line. The number of findings and the exit code do not change. Closes #833.

## pt-br

- Quando `uniq-by-line`, `max-same-issues` ou `max-issues-per-linter` descarta achados do `goconst` ou do `mnd`, o vxlint mantém os mesmos que o golangci-lint mantém dentro de cada pacote: o `goconst` conta por texto e o `mnd` um tipo de número por vez. Ele contava por arquivo e linha. A quantidade de achados e o código de saída não mudam. Fecha #833.
