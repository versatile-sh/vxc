---
section: Fixed
---

## en

- vxtest now keys a test binary that links a cgo package from the module cache, such as `github.com/mattn/go-sqlite3`, by the module version, the C and C++ compiler commands and the header and library search environment, so its result is served from the result cache on a rerun. It used to refuse any key for a non-standard cgo package, so such a test ran every time (syncthing `lib/model`: 35 s on every rerun against 0 s). A cgo package outside the module cache, or one that links a system library other than libc (in a `#cgo` line or in `CGO_LDFLAGS`), still runs every time. Refs #198, fixes #283.

## pt-br

- O vxtest agora calcula a chave de um binário de teste que linka um pacote cgo do cache de módulos, como `github.com/mattn/go-sqlite3`, pela versão do módulo, pelos comandos dos compiladores C e C++ e pelo ambiente de busca de cabeçalhos e bibliotecas, e serve o resultado do cache de resultados em uma nova execução. Antes ele recusava qualquer chave para um pacote cgo não padrão, então esse teste rodava toda vez (`lib/model` do syncthing: 35 s a cada nova execução contra 0 s). Um pacote cgo fora do cache de módulos, ou que linka uma biblioteca de sistema além da libc (em uma linha `#cgo` ou em `CGO_LDFLAGS`), continua rodando toda vez. Refs #198, corrige #283.
