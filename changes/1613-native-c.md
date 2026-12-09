---
section: Changed
---

## en

- `vxtest ... -- -c [-o X]` builds the test binaries with the native build instead of spawning `go test -c`. It builds every package of the patterns, writes `<name>.test` to the working directory or under `-o` (a directory when it ends in `/` or exists, the file for one package, nothing for `/dev/null`), keeps debug information, refuses what go refuses with go's message and exit code 1, prints `[no test files]`, compile errors, setup failures and vet findings as `go test -c` does (text and `-json`), and writes no binary for a package whose vet failed, as go. Coverage, profile, benchmark, fuzz and `-outputdir` flags, a flag vxtest does not know, and a package the native build cannot handle yet still send the whole run to `go test -c`. Refs #1613, #1537.

## pt-br

- `vxtest ... -- -c [-o X]` compila os binários de teste com o build nativo em vez de chamar `go test -c`. Compila todos os pacotes dos padrões, escreve `<nome>.test` no diretório de trabalho ou sob o `-o` (um diretório quando termina em `/` ou já existe, o arquivo para um pacote, nada para `/dev/null`), mantém as informações de debug, recusa o que o go recusa com a mensagem do go e código de saída 1, mostra `[no test files]`, erros de compilação, falhas de setup e achados do vet como o `go test -c` (texto e `-json`) e não escreve o binário de um pacote cujo vet falhou, como o go. Flags de cobertura, profile, benchmark, fuzz e `-outputdir`, uma flag que o vxtest não conhece e um pacote que o build nativo ainda não sabe compilar continuam mandando a execução inteira para o `go test -c`. Refs #1613, #1537.
