---
section: Fixed
---

## en

- vxtest no longer runs `go test` for packages without test files. It takes their load failures from its own loader, compiles them with `go build -buildmode=archive` (compile only, no link and no test run) and prints `[build failed]`, `[setup failed]` and `[no test files]` and the `-json` events itself, with the same output and exit code as before. Refs #198, fixes #286.

## pt-br

- O vxtest não executa mais `go test` para pacotes sem arquivos de teste. Ele obtém as falhas de carregamento do próprio loader, compila os pacotes com `go build -buildmode=archive` (só compila, sem link e sem executar testes) e imprime `[build failed]`, `[setup failed]`, `[no test files]` e os eventos `-json` por conta própria, com a mesma saída e o mesmo código de saída de antes. Refs #198, corrige #286.
