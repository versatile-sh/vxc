---
section: Fixed
---

## en

- `vxtest -build native` now vets, as `go test` does: it ran no vet at all before. It runs go test's analyzers (the default twelve, a `-vet=<list>` with go's aliases, `-vet=all` as cmd/vet's suite, `-vet=off`) in process with vxlint's typed engine, facts across packages included, in one graph alongside the compile and link, and each package runs as soon as its own vet finishes; a package with findings is not run and fails as go reports it (`# pkg` / `# [pkg]` blocks on stderr, `FAIL pkg [build failed]`, and the `-json` `build-output`, `build-fail` and `FailedBuild` form). A bad `-vet` value prints go's usage error and exits 2. Packages still built by `go test -c` keep go's own vet. Build failures no longer repeat their compiler output on stdout in text mode. Refs #1557, #1537.

## pt-br

- O `vxtest -build native` agora faz o vet, como o `go test`: antes não rodava vet nenhum. Ele roda os analisadores do go test (os doze padrão, uma `-vet=<lista>` com os apelidos do go, `-vet=all` como a suíte do cmd/vet, `-vet=off`) no próprio processo com o motor tipado do vxlint, com fatos entre pacotes, num único grafo junto com a compilação e o link, e cada pacote roda assim que o próprio vet termina; um pacote com achados não roda e falha como o go reporta (blocos `# pkg` / `# [pkg]` no stderr, `FAIL pkg [build failed]`, e a forma `-json` com `build-output`, `build-fail` e `FailedBuild`). Um valor inválido de `-vet` imprime o erro de uso do go e sai com 2. Pacotes ainda compilados pelo `go test -c` mantêm o vet do próprio go. Falhas de compilação não repetem mais a saída do compilador no stdout no modo texto. Refs #1557, #1537.
