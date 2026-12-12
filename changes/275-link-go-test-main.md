---
section: Changed
---

## en

- A native build links the test main that `go list -test -export` already built (and left in the build cache) instead of parsing every test file, generating a test main and compiling it again, with the same import config go links it with. A package go could not build completely, `-cover` and `-fuzz` still take the old path. With a fresh result cache and a warm build cache, paired medians of wall and CPU against the build before: small module 201 to 183 ms, mux 385 to 359 ms, `hugolib` 2023 to 1792 ms (3837 to 3654 ms of CPU). The test binary is now byte for byte what go links, so `build.Format` moves to 3. Part of #275.

## pt-br

- Um build nativo liga o main de teste que o `go list -test -export` já compilou (e deixou no cache de build) em vez de ler todos os arquivos de teste, gerar um main de teste e compilá-lo de novo, com a mesma configuração de imports com que o go o liga. Um pacote que o go não conseguiu compilar por inteiro, `-cover` e `-fuzz` seguem o caminho antigo. Com cache de resultados novo e cache de build quente, medianas pareadas de relógio e CPU contra o build anterior: módulo pequeno 201 para 183 ms, mux 385 para 359 ms, `hugolib` 2023 para 1792 ms (3837 para 3654 ms de CPU). O binário de teste passa a ser o mesmo que o go liga, então `build.Format` vai para 3. Part of #275.
