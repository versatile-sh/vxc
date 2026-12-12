---
section: Fixed
---

## en

- vxtest no longer rewrites the git index of the repository it runs in: it reads the work tree through a private copy of the index, so a test that reads `.git/index` through a subprocess hashes the same on the next run. A result stored while another test ran beside it is also stored again once every test has finished, so a scratch directory that test kept for a moment does not leave it keyed by a tree that never comes back. helm `internal/plugin` and `pkg/registry` ran again on every rerun while `go test` served them from its cache. Refs #302.

## pt-br

- O vxtest não reescreve mais o índice do git do repositório em que roda: ele lê a árvore de trabalho por uma cópia privada do índice, então um teste que lê `.git/index` por um subprocesso calcula o mesmo hash na próxima execução. Um resultado gravado enquanto outro teste rodava ao lado também é gravado de novo quando todos os testes terminam, para que um diretório temporário mantido por instantes não deixe o resultado preso a uma árvore que nunca volta. `internal/plugin` e `pkg/registry` do helm rodavam de novo a cada execução enquanto o `go test` os servia do cache. Refs #302.
