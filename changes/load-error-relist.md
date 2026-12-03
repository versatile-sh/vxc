---
section: Changed
---

## en

- A rerun on a module with a package load error, typically a cgo package that fails on a missing pkg-config library, no longer parses every file of the module one after the other while rebuilding the typecheck report. The per-package scan now runs on all cores and the report stays byte-identical. On magpie the hot rerun drops from 3.4 s to 2.2 s locally. The typed graph still stops at the first load error with no analyzer findings, because golangci-lint 2.15.0 reports only the typecheck finding in that case too; the second `go list -export` stays, since it is the only source of the compiler text for packages the typed engine never loaded. Fixes a separate change.

## pt-br

- Uma nova execução num módulo com um pacote que falha ao carregar, tipicamente um pacote cgo que falha por falta de uma biblioteca do pkg-config, não analisa mais todos os arquivos do módulo um após o outro ao montar o relatório de typecheck. A varredura por pacote agora usa todos os núcleos e o relatório continua idêntico byte a byte. No magpie, a reexecução a quente cai de 3,4 s para 2,2 s localmente. O grafo tipado continua parando no primeiro erro de carga, sem achados de analisadores, porque o golangci-lint 2.15.0 também relata só o achado de typecheck nesse caso; o segundo `go list -export` continua, pois é a única fonte do texto do compilador para pacotes que o motor tipado nunca carregou. Fixes a separate change.
