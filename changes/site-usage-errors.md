---
section: Fixed
---

## en

- The docs site generator now fails with the exit status or signal and the last 20 lines of stderr when `vxlint -h` does not exit the way a clean help run does, instead of reporting "listed 0 flags", and it reads the help from the vxlint binary it already builds rather than compiling it again with `go run`.

## pt-br

- O gerador do site de documentação agora falha com o código de saída ou o sinal e as últimas 20 linhas do stderr quando `vxlint -h` não termina como uma execução de ajuda normal, em vez de reportar "listed 0 flags", e lê a ajuda do binário vxlint que já constrói, em vez de compilá-lo de novo com `go run`.
