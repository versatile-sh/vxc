---
section: Changed
---

## en

- `nlreturn` runs on vxc's own port instead of the hosted analyzer (`lint/typed/native/nlreturn`, from github.com/ssgreg/nlreturn v2.2.1, MIT; see NOTICE). The port reads `block-size` per analyzer and keeps golangci-lint 2.15's reading: unset is 0, which reports a return that shares its line with the block start (verified against golangci-lint 2.15.0 with `--allow-parallel-runners`). The differential oracle compares both on upstream's fixtures as the `block-size-1` and `block-size-2` variants; `-typed-off native:nlreturn` runs the hosted analyzer.

## pt-br

- `nlreturn` roda no port próprio do vxc em vez do analisador hospedado (`lint/typed/native/nlreturn`, de github.com/ssgreg/nlreturn v2.2.1, MIT; veja NOTICE). O port lê `block-size` por analisador e mantém a leitura do golangci-lint 2.15: sem valor é 0, o que reporta um return na mesma linha do início do bloco (verificado contra golangci-lint 2.15.0 com `--allow-parallel-runners`). O oráculo diferencial compara os dois nos fixtures do upstream, como as variantes `block-size-1` e `block-size-2`; `-typed-off native:nlreturn` roda o analisador hospedado.
