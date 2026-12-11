---
section: Added
---

## en

- `vxtest cache seed-std` builds the Go standard library once and uploads its build outputs to the remote cache as one bundle of about 40 MB. A `vxtest --remote` run on a cold machine fetches the bundle while it loads the packages and installs it before the first build, so it no longer compiles the standard library. A damaged or mismatched bundle only costs cache misses: every body is checked against its hash, and the `go` command still looks each output up by its own action ID. `VXTEST_STD_BUNDLE=off` skips the fetch.

## pt-br

- `vxtest cache seed-std` compila a biblioteca padrão do Go uma vez e envia as saídas do build ao cache remoto como um único bundle de cerca de 40 MB. Uma execução `vxtest --remote` numa máquina fria baixa o bundle enquanto carrega os pacotes e o instala antes do primeiro build, e deixa de compilar a biblioteca padrão. Um bundle danificado ou incompatível só custa misses de cache: cada corpo é conferido com o seu hash, e o comando `go` ainda consulta cada saída pelo seu próprio action ID. `VXTEST_STD_BUNDLE=off` pula o download.
