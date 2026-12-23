---
section: Fixed
---

## en

- `exhaustruct_v5` sees a new or removed `//exhaustruct:` comment in a second run of one process, such as the background process; it kept the comments of the first run. Closes #844.
- vxfmt adds the same import every time when two standard library packages fit a missing one, such as `html/template` and `text/template`: the first in alphabetical order. It chose at random, as goimports does. Closes #845.

## pt-br

- O `exhaustruct_v5` vê um comentário `//exhaustruct:` novo ou removido na segunda execução de um mesmo processo, como o processo em segundo plano; ele guardava os comentários da primeira. Fecha #844.
- O vxfmt adiciona sempre o mesmo import quando dois pacotes da biblioteca padrão servem para um que falta, como `html/template` e `text/template`: o primeiro em ordem alfabética. Ele escolhia ao acaso, como o goimports faz. Fecha #845.
