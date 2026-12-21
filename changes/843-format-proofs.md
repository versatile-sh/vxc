---
section: Changed
---

## en

- vxfmt, and the formatter check of vxlint, no longer run every formatter in full on files that are already formatted when the configuration has `rewrite-rules`, gofumpt `extra` options, golines or several formatters. The output is the same. With `GOFUMPT_SPLIT_LONG_LINES=on`, `vxfmt lsp` now splits long lines as the command does, and vxlint no longer repeats the result it cached with the variable off. Closes #843.

## pt-br

- O vxfmt, e a checagem de formatação do vxlint, não rodam mais todos os formatadores por inteiro em arquivos já formatados quando a configuração tem `rewrite-rules`, opções `extra` do gofumpt, golines ou vários formatadores. A saída é a mesma. Com `GOFUMPT_SPLIT_LONG_LINES=on`, o `vxfmt lsp` agora quebra linhas longas como o comando faz, e o vxlint não repete mais o resultado que guardou com a variável desligada. Fecha #843.
