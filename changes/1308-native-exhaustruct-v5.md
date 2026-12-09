---
section: Changed
---

## en

- `exhaustruct_v5` runs inside vxlint on vxc's own port (`lint/typed/native/exhaustructv5`, from dev.gaijin.team/go/exhaustruct/v5 v5.2.0, MIT; see NOTICE) instead of the nested golangci-lint run, with all nine of golangci-lint's settings (`explicit-mode`, `enforce-patterns`, `ignore-patterns`, `optional-patterns`, `allow-empty`, `allow-empty-patterns`, `allow-empty-returns`, `allow-empty-declarations`, `allow-empty-blank-assignments`) and every `//exhaustruct:enforce`, `ignore` and `optional` directive, including the directive and deprecated struct tag reports. Findings match golangci-lint 2.15.0 on a recorded case per setting. An invalid or empty pattern, or a value of the wrong type, is still delegated, so golangci-lint reports its own configuration error. `-typed-off native:exhaustruct_v5` runs the upstream analyzer hosted.

## pt-br

- `exhaustruct_v5` roda dentro do vxlint, no port próprio do vxc (`lint/typed/native/exhaustructv5`, de dev.gaijin.team/go/exhaustruct/v5 v5.2.0, MIT; veja NOTICE), em vez da execução aninhada do golangci-lint, com as nove configurações do golangci-lint (`explicit-mode`, `enforce-patterns`, `ignore-patterns`, `optional-patterns`, `allow-empty`, `allow-empty-patterns`, `allow-empty-returns`, `allow-empty-declarations`, `allow-empty-blank-assignments`) e todas as diretivas `//exhaustruct:enforce`, `ignore` e `optional`, inclusive os relatos de diretivas e de tags de struct descontinuadas. Os achados são iguais aos do golangci-lint 2.15.0 em um caso gravado por configuração. Um padrão inválido ou vazio, ou um valor do tipo errado, continua delegado, para que o golangci-lint reporte o próprio erro de configuração. `-typed-off native:exhaustruct_v5` roda o analisador do upstream hospedado.
