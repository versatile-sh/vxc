---
section: Changed
---

## en

- `vxfmt` spends fewer instructions in gofumpt: the gofumpt the binaries build is now a copy in `tools/vendor/mvdan.cc/gofumpt`, written by `tools/vendor-gofumpt.sh` with two patches. Comment groups that need no space after `//` skip the reparse that checks whether they look like code, and `GOFUMPT_SPLIT_LONG_LINES` is read once per file instead of once per syntax node. Output is unchanged: the identity gate matches every cell, and on kubernetes with all four formatters the instructions go down about 4% (`-l` and `-d`).

## pt-br

- O `vxfmt` gasta menos instruções no gofumpt: o gofumpt que os binários constroem agora é uma cópia em `tools/vendor/mvdan.cc/gofumpt`, gerada por `tools/vendor-gofumpt.sh` com dois patches. Grupos de comentário sem espaço após `//` pulam a reanálise que verifica se parecem código, e `GOFUMPT_SPLIT_LONG_LINES` é lido uma vez por arquivo, não uma vez por nó da sintaxe. A saída não muda: o gate de identidade bate em todas as células, e no kubernetes com os quatro formatadores as instruções caem cerca de 4% (`-l` e `-d`).
