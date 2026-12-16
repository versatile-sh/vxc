---
section: Changed
---

## en

- `vxtest` no longer traces the processes of a test in the run that an edit of its own sources forces, when the last trace of it was expensive (a test that runs the `go` command, for example). The pass is then reused only while no file below the repository root changes in any way. After an edit elsewhere the test runs once more, and its next 8 runs are traced again, so that later edits elsewhere keep the result. Results are never kept this way with a remote cache, with more than 20,000 files, or with a symlink that leaves the repository. A program that runs `vxtest` and keeps records below the repository can name that folder with `-own-folder`; it then does not count for the tests whose last trace saw nothing of it.

## pt-br

- O `vxtest` não rastreia mais os processos de um teste na execução que uma edição dos próprios fontes dele obriga, quando o último rastreamento saiu caro (um teste que executa o comando `go`, por exemplo). O resultado só é reaproveitado enquanto nenhum arquivo abaixo da raiz do repositório mudar de forma alguma. Depois de uma edição em outro lugar o teste roda mais uma vez, e as próximas 8 execuções dele voltam a ser rastreadas, para que edições seguintes em outro lugar mantenham o resultado. Isso nunca vale com cache remoto, com mais de 20.000 arquivos ou com um symlink que sai do repositório. Um programa que executa o `vxtest` e guarda registros abaixo do repositório pode dizer qual é essa pasta com `-own-folder`; ela então não conta para os testes cujo último rastreamento não viu nada dela.
