---
section: Changed
---

## en

- A cached test result now depends on the value of every environment variable the test read, as under `go test`. Until now `PATH`, `HOME`, `TMPDIR`, `GOPATH` and other machine-local variables were left out, so a test that needs a tool on `PATH` was answered from the cache after the tool was gone. `-ignore-env NAME` (also `ignore-env` in the configuration file) leaves a variable out again, for a result cache shared by machines where it differs.

## pt-br

- Um resultado de teste em cache agora depende do valor de toda variável de ambiente que o teste leu, como no `go test`. Até agora `PATH`, `HOME`, `TMPDIR`, `GOPATH` e outras variáveis locais da máquina ficavam de fora, então um teste que precisa de uma ferramenta no `PATH` era respondido pelo cache depois que ela sumiu. `-ignore-env NOME` (também `ignore-env` no arquivo de configuração) deixa uma variável de fora de novo, para um cache compartilhado por máquinas em que ela é diferente.
