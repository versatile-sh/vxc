---
section: Fixed
---

## en

- vxtest replays a package's result when a source edit in a dependency leaves its test binary's code alone (a comment, a constant that folds). The result cache also keys on the binary's content, without its build IDs, as go test does, so such an edit no longer reruns every dependent package.

## pt-br

- O vxtest reaproveita o resultado de um pacote quando uma edição de código-fonte em uma dependência não muda o código do binário de teste (um comentário, uma constante que é dobrada). O cache de resultados também usa o conteúdo do binário, sem os build IDs, como o go test, e essa edição não reexecuta mais todos os pacotes dependentes.
