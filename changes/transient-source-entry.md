---
section: Fixed
---

## en

- vxtest no longer holds back the result of a test whose binary was built before another test made and removed a file in a source folder of its dependencies. The folder is looked at when the binary is ready, not at the end of the run, so a file that came and went before then still keeps the result from the cache, and one that came and went after cannot have been compiled into it. On a fresh checkout such a package ran again once on the next run. Fixes #732.

## pt-br

- O vxtest não retém mais o resultado de um teste cujo binário foi compilado antes de outro teste criar e remover um arquivo em uma pasta de código das dependências dele. A pasta é olhada quando o binário fica pronto, e não no fim da execução: um arquivo que veio e foi antes disso continua impedindo o cache, e um que veio e foi depois não pode ter entrado no binário. Num checkout novo, esse pacote rodava de novo uma vez na execução seguinte. Corrige #732.
