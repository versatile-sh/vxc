---
section: Changed
---

## en

- `funlen` runs on vxc's own port instead of the hosted analyzer (`lint/typed/native/funlen`, from github.com/ultraware/funlen, MIT; see NOTICE). The port keeps the hosted reports, messages and positions, with golangci-lint's `lines`, `statements` and `ignore-comments` settings (defaults 60 and 40, comments ignored). The differential oracle compares both on upstream's fixtures as the `funlen-lines`, `funlen-statements` and `funlen-inline` variants. On an injected function of 64 statements and 65 lines, cobra, etcd, prometheus and hugo report identically (one injected finding each, and 49, 15, 1209 and 454 findings of the corpora themselves). `-typed-off native:funlen` runs the hosted analyzer.

## pt-br

- `funlen` roda no port próprio do vxc em vez do analisador hospedado (`lint/typed/native/funlen`, de github.com/ultraware/funlen, MIT; veja NOTICE). O port mantém os relatos, mensagens e posições do hospedado, com as configurações `lines`, `statements` e `ignore-comments` do golangci-lint (padrões 60 e 40, comentários ignorados). O oráculo diferencial compara os dois nos fixtures do upstream, como as variantes `funlen-lines`, `funlen-statements` e `funlen-inline`. Numa função injetada de 64 statements e 65 linhas, cobra, etcd, prometheus e hugo reportam de forma idêntica (um achado injetado em cada, e 49, 15, 1209 e 454 achados dos próprios corpora). `-typed-off native:funlen` roda o analisador hospedado.
