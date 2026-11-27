---
section: Changed
---

## en

- Six more sub-analyzers of golangci-lint's `modernize` suite exist as vxc code (`lint/typed/native/modernize`, from golang.org/x/tools v0.52.0, the version golangci-lint 2.15.0 pins; BSD 3-Clause, see NOTICE): `atomictypes`, `importcomment`, `reflecttypeassert`, `slicesbackward`, `stringsseq` and `unsafefuncs`. They pass the upstream test data, suggested fixes included, and report the same findings and apply the same fixes as golangci-lint 2.15.0 on cobra, etcd, prometheus and hugo with a file that fires each. `modernize` stays unselectable as a native linter until all 26 sub-analyzers are ported, so nothing changes for users yet.

## pt-br

- Mais seis sub-analisadores da suíte `modernize` do golangci-lint existem como código do vxc (`lint/typed/native/modernize`, de golang.org/x/tools v0.52.0, a versão que o golangci-lint 2.15.0 fixa; BSD 3-Clause, veja NOTICE): `atomictypes`, `importcomment`, `reflecttypeassert`, `slicesbackward`, `stringsseq` e `unsafefuncs`. Passam nos dados de teste do upstream, correções sugeridas incluídas, e relatam os mesmos achados e aplicam as mesmas correções que o golangci-lint 2.15.0 no cobra, etcd, prometheus e hugo com um arquivo que dispara cada um. O `modernize` continua não selecionável como linter nativo até os 26 sub-analisadores serem portados, então nada muda para os usuários ainda.
