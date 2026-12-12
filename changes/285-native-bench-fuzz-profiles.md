---
section: Added
---

## en

- `-bench`, `-benchtime`, `-benchmem`, the profile flags (`-cpuprofile`, `-memprofile`, `-blockprofile`, `-mutexprofile`, `-trace`, `-memprofilerate`, `-blockprofilerate`, `-mutexprofilefraction`, `-outputdir`) and `-fuzz` with `-fuzztime` and `-fuzzminimizetime` run natively instead of sending the run to `go test`. The benchmark output matches `go test` except the timings. A profile flag writes its file and keeps the test binary in the current directory as `<last import path element>.test` (the `/vN` element is skipped), like `go test`. These runs are never read from or stored in the result cache. A profile flag with several packages still fails with the `go test` message, and `-fuzz` runs natively only for one package with `-build native`. Vet now also runs for coverage and fuzz builds, and a vet finding there is reported as `go test` reports it.

## pt-br

- `-bench`, `-benchtime`, `-benchmem`, as flags de perfil (`-cpuprofile`, `-memprofile`, `-blockprofile`, `-mutexprofile`, `-trace`, `-memprofilerate`, `-blockprofilerate`, `-mutexprofilefraction`, `-outputdir`) e `-fuzz` com `-fuzztime` e `-fuzzminimizetime` rodam nativamente em vez de mandar a execução para o `go test`. A saída dos benchmarks bate com a do `go test`, exceto os tempos. Uma flag de perfil grava o arquivo e deixa o binário de teste no diretório atual como `<último elemento do caminho>.test`, como o `go test`. Essas execuções nunca são lidas do cache de resultados nem gravadas nele. Uma flag de perfil com vários pacotes continua falhando com a mensagem do `go test`, e o `-fuzz` roda nativamente só para um pacote com `-build native`. O vet agora também roda nas montagens de cobertura e fuzz e reporta um achado como o `go test` reporta.
