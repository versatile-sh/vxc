---
section: Fixed
---

## en

- `exhaustruct_v5` sees a new or removed `//exhaustruct:` comment in a second run of one process, such as the background process; it kept the comments of the first run. Closes #844.
- `mnd` reports a magic number on a line that held a constant in an earlier run of the same process. The missed finding was also saved in the cache. Closes #864.
- vxfmt adds the same import every time when two standard library packages fit a missing one and no other file of the package decides: the first in alphabetical order, so `html/template` before `text/template`. It chose at random, as goimports does. A file that wants `text/template` has to import it. Closes #845.

## pt-br

- O `exhaustruct_v5` vê um comentário `//exhaustruct:` novo ou removido na segunda execução de um mesmo processo, como o processo em segundo plano; ele guardava os comentários da primeira. Fecha #844.
- O `mnd` reporta um número mágico em uma linha que tinha uma constante em uma execução anterior do mesmo processo. O resultado incompleto também ficava salvo no cache. Fecha #864.
- O vxfmt adiciona sempre o mesmo import quando dois pacotes da biblioteca padrão servem para um que falta e nenhum outro arquivo do pacote decide: o primeiro em ordem alfabética, então `html/template` antes de `text/template`. Ele escolhia ao acaso, como o goimports faz. Um arquivo que quer `text/template` precisa importá-lo. Fecha #845.
