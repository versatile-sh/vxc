---
section: Changed
---

## en

- `wsl_v5` runs on vxc's own port instead of the hosted github.com/bombsimon/wsl/v5 module, which the lint module no longer links (`lint/typed/native/wslv5`, from wsl v5.9.0, MIT; see NOTICE). Findings, messages, positions and fixes are unchanged, every `linters.settings.wsl_v5` key of golangci-lint 2.15.0 is read, and upstream's own test suite and fix goldens run against the port. The findings of a file are reported in position order, where the upstream analyzer reported them in map order. An unknown check or preset, a wrong-typed setting or `issues.fix` still keeps wsl_v5 on golangci-lint.

## pt-br

- `wsl_v5` roda no port próprio do vxc em vez do módulo hospedado github.com/bombsimon/wsl/v5, que o módulo lint deixa de linkar (`lint/typed/native/wslv5`, do wsl v5.9.0, MIT; veja NOTICE). Achados, mensagens, posições e correções não mudam, toda chave de `linters.settings.wsl_v5` do golangci-lint 2.15.0 é lida, e a própria suíte de testes do upstream, com os goldens das correções, roda contra o port. Os achados de um arquivo saem em ordem de posição, onde o analisador do upstream os emitia em ordem de mapa. Um check ou preset desconhecido, uma configuração de tipo errado ou `issues.fix` ainda mantêm o wsl_v5 no golangci-lint.
