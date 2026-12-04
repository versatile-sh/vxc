---
section: Changed
---

## en

- `modernize` now runs natively. The last two sub-analyzers, `embedlit` and `stringscut`, are ported from golang.org/x/tools v0.52.0 (the version golangci-lint 2.15.0 pins), and the `modernize` linter, with its `disable` setting, is built from all 26 sub-analyzers in `lint/typed/native/modernize` instead of the hosted x/tools v0.53.0 suite. It reports the findings golangci-lint 2.15.0 reports, which closes the `modernize-x-tools` divergence.
- Copied files that differ from upstream now start with `adapted from <module>@<version>/<file>` instead of `Code generated ... DO NOT EDIT`.

## pt-br

- O `modernize` agora roda nativamente. Os dois últimos sub-analisadores, `embedlit` e `stringscut`, foram portados de golang.org/x/tools v0.52.0 (a versão que o golangci-lint 2.15.0 fixa), e o linter `modernize`, com a configuração `disable`, é montado a partir dos 26 sub-analisadores em `lint/typed/native/modernize` em vez da suíte hospedada do x/tools v0.53.0. Ele relata os achados que o golangci-lint 2.15.0 relata, o que encerra a divergência `modernize-x-tools`.
- Arquivos copiados que diferem do upstream agora começam com `adapted from <módulo>@<versão>/<arquivo>` em vez de `Code generated ... DO NOT EDIT`.
