---
section: Fixed
---

## en

- When `max-same-issues` or `max-issues-per-linter` drops findings of `goconst`, `mnd` or `errcheck`, vxlint keeps the ones golangci-lint keeps inside each package: `goconst` counts by string, `mnd` one kind of number at a time, and `errcheck` by file name with the test files in between. It counted by file and line, test files last. With `uniq-by-line`, `mnd` also keeps the same one of two findings on a line. The number of findings and the exit code do not change. Closes #833.

## pt-br

- Quando `max-same-issues` ou `max-issues-per-linter` descarta achados do `goconst`, do `mnd` ou do `errcheck`, o vxlint mantém os mesmos que o golangci-lint mantém dentro de cada pacote: o `goconst` conta por texto, o `mnd` um tipo de número por vez, e o `errcheck` por nome de arquivo, com os arquivos de teste no meio. Ele contava por arquivo e linha, com os arquivos de teste no fim. Com `uniq-by-line`, o `mnd` também mantém o mesmo de dois achados em uma linha. A quantidade de achados e o código de saída não mudam. Fecha #833.
